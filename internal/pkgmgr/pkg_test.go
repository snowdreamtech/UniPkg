// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ProtonMail/gopenpgp/v2/crypto"
)

type testTarEntry struct {
	Name     string
	Body     []byte
	Typeflag byte
	Mode     int64
	Linkname string
}

func buildTestUni(t *testing.T, path string, entries []testTarEntry) {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)

	for _, e := range entries {
		tf := e.Typeflag
		if tf == 0 {
			tf = tar.TypeReg
		}
		mode := e.Mode
		if mode == 0 {
			if tf == tar.TypeDir {
				mode = 0o755
			} else {
				mode = 0o644
			}
		}
		hdr := &tar.Header{
			Name:     e.Name,
			Mode:     mode,
			Size:     int64(len(e.Body)),
			Typeflag: tf,
			Linkname: e.Linkname,
			Format:   tar.FormatPAX,
		}
		if tf == tar.TypeDir {
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write tar header %s: %v", e.Name, err)
		}
		if tf == tar.TypeReg && len(e.Body) > 0 {
			if _, err := tw.Write(e.Body); err != nil {
				t.Fatalf("write tar body %s: %v", e.Name, err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write uni file: %v", err)
	}
}

func makeChecksums(entries []testTarEntry) []byte {
	var b strings.Builder
	for _, e := range entries {
		if e.Typeflag == tar.TypeDir || controlSignatureFiles[e.Name] {
			continue
		}
		sum := sha256.Sum256(e.Body)
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(sum[:]), e.Name)
	}
	return []byte(b.String())
}

func TestExtractSafeAndChecksums1To1(t *testing.T) {
	tmp := t.TempDir()
	uniPath := filepath.Join(tmp, "demo-1.0.0-universal.uni")
	staging := filepath.Join(tmp, "staging")

	manifestBytes := []byte(`spec_version = "1.0"
[metadata]
id = "com.example.demo"
type = "app"
name = "Demo"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "static"
`)
	payload := []testTarEntry{
		{Name: "manifest.toml", Body: manifestBytes},
		{Name: "icon.svg", Body: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"></svg>`)},
		{Name: "web", Typeflag: tar.TypeDir},
		{Name: "web/index.html", Body: []byte(`<h1>Hello</h1>`)},
		{Name: "web/empty.txt", Body: []byte{}},
	}
	checksums := makeChecksums(payload)
	allEntries := append([]testTarEntry{
		payload[0],
		{Name: "checksums.sha256", Body: checksums},
	}, payload[1:]...)

	buildTestUni(t, uniPath, allEntries)

	pkg, err := ExtractSafe(uniPath, staging, ArchiveLimits{})
	if err != nil {
		t.Fatalf("ExtractSafe failed: %v", err)
	}
	if err := VerifyChecksums1To1(pkg.ChecksumsRaw, pkg.FileDigests); err != nil {
		t.Fatalf("VerifyChecksums1To1 failed: %v", err)
	}
	if pkg.IconExt != "svg" {
		t.Fatalf("expected svg icon, got %q", pkg.IconExt)
	}
}

func TestSecurityRejections(t *testing.T) {
	tmp := t.TempDir()
	validManifest := []byte(`spec_version = "1.0"
[metadata]
id = "com.example.sec"
type = "app"
name = "Sec"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "static"
`)

	t.Run("non-gzip magic rejected", func(t *testing.T) {
		p := filepath.Join(tmp, "bad.uni")
		_ = os.WriteFile(p, []byte("PK\x03\x04notgzip"), 0o644)
		if _, err := ExtractSafe(p, filepath.Join(tmp, "s1"), ArchiveLimits{}); err == nil {
			t.Fatal("expected error for non-gzip file")
		}
	})

	t.Run("path traversal rejected", func(t *testing.T) {
		p := filepath.Join(tmp, "slip.uni")
		buildTestUni(t, p, []testTarEntry{
			{Name: "manifest.toml", Body: validManifest},
			{Name: "../evil.txt", Body: []byte("x")},
		})
		if _, err := ExtractSafe(p, filepath.Join(tmp, "s2"), ArchiveLimits{}); err == nil {
			t.Fatal("expected error for path traversal")
		}
	})

	t.Run("symlink rejected", func(t *testing.T) {
		p := filepath.Join(tmp, "symlink.uni")
		buildTestUni(t, p, []testTarEntry{
			{Name: "manifest.toml", Body: validManifest},
			{Name: "web/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"},
		})
		if _, err := ExtractSafe(p, filepath.Join(tmp, "s3"), ArchiveLimits{}); err == nil {
			t.Fatal("expected error for symlink")
		}
	})

	t.Run("svg xss rejected", func(t *testing.T) {
		p := filepath.Join(tmp, "xss.uni")
		entries := []testTarEntry{
			{Name: "manifest.toml", Body: validManifest},
			{Name: "icon.svg", Body: []byte(`<svg onload="alert(1)"><script>evil()</script></svg>`)},
			{Name: "web/index.html", Body: []byte("ok")},
		}
		buildTestUni(t, p, append([]testTarEntry{{Name: "checksums.sha256", Body: makeChecksums(entries)}}, entries...))
		if _, err := ExtractSafe(p, filepath.Join(tmp, "s4"), ArchiveLimits{}); err == nil {
			t.Fatal("expected error for SVG XSS")
		}
	})

	t.Run("ghost file rejected by 1:1 checksum", func(t *testing.T) {
		p := filepath.Join(tmp, "ghost.uni")
		listed := []testTarEntry{
			{Name: "manifest.toml", Body: validManifest},
			{Name: "web/index.html", Body: []byte("ok")},
		}
		all := append([]testTarEntry{
			{Name: "checksums.sha256", Body: makeChecksums(listed)},
			{Name: "web/ghost.js", Body: []byte("alert(1)")},
		}, listed...)
		buildTestUni(t, p, all)
		pkg, err := ExtractSafe(p, filepath.Join(tmp, "s5"), ArchiveLimits{})
		if err != nil {
			t.Fatalf("unexpected ExtractSafe error: %v", err)
		}
		if err := VerifyChecksums1To1(pkg.ChecksumsRaw, pkg.FileDigests); err == nil {
			t.Fatal("expected ghost file checksum rejection")
		}
	})
}

func TestPGPTrustVerification(t *testing.T) {
	key, err := crypto.GenerateKey("UniHub Official", "sec@snowdream.tech", "rsa", 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	pubArmor, err := key.GetArmoredPublicKey()
	if err != nil {
		t.Fatalf("armor pubkey: %v", err)
	}
	kr, err := crypto.NewKeyRing(key)
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	checksums := []byte("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  manifest.toml\n")
	sig, err := kr.SignDetached(crypto.NewPlainMessage(checksums))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	sigArmor, err := sig.GetArmored()
	if err != nil {
		t.Fatalf("armor sig: %v", err)
	}

	// Official match
	res, err := VerifyPackageTrust(checksums, []byte(sigArmor), nil, TrustPolicy{
		OfficialKeys: []string{pubArmor},
	})
	if err != nil || res.TrustLevel != TrustOfficial {
		t.Fatalf("expected TrustOfficial, got %v (err=%v)", res, err)
	}

	// Revoked key blocked
	_, err = VerifyPackageTrust(checksums, []byte(sigArmor), nil, TrustPolicy{
		OfficialKeys:           []string{pubArmor},
		RevokedKeyFingerprints: map[string]bool{strings.ToUpper(key.GetFingerprint()): true},
	})
	if err == nil {
		t.Fatal("expected error for revoked key")
	}

	// Untrusted policy gating
	policyClosed := TrustPolicy{DeveloperMode: false, AllowUntrustedPackages: false}
	if policyClosed.IsInstallAllowed(TrustUntrusted) {
		t.Fatal("untrusted should not be allowed when developer mode is off")
	}
	policyOpen := TrustPolicy{DeveloperMode: true, AllowUntrustedPackages: true}
	if !policyOpen.IsInstallAllowed(TrustUntrusted) {
		t.Fatal("untrusted should be allowed when developer mode & allow_untrusted are on")
	}
}

func TestInitScaffoldWithBridge(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bridge-app")
	if err := InitScaffoldWithOptions(dir, ScaffoldOptions{
		Type:       "static",
		ID:         "com.example.bridgedemo",
		Name:       "Bridge Demo",
		WithBridge: true,
	}); err != nil {
		t.Fatalf("InitScaffoldWithOptions failed: %v", err)
	}

	htmlBytes, err := os.ReadFile(filepath.Join(dir, "web", "index.html"))
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	html := string(htmlBytes)
	if !strings.Contains(html, "/static/bridge.js") || !strings.Contains(html, "UniHubBridge.initPlugin") || !strings.Contains(html, "theme_change") {
		t.Fatalf("expected bridge.js and theme-sync boilerplate in index.html")
	}

	cssBytes, err := os.ReadFile(filepath.Join(dir, "web", "unihub-theme.css"))
	if err != nil {
		t.Fatalf("read unihub-theme.css: %v", err)
	}
	if !strings.Contains(string(cssBytes), "--unihub-theme-bg") {
		t.Fatalf("expected --unihub-theme-bg token mapping in unihub-theme.css")
	}

	uniPath, err := BuildPackage(dir, "", "", "")
	if err != nil {
		t.Fatalf("BuildPackage failed: %v", err)
	}
	if _, err := ExtractSafe(uniPath, filepath.Join(t.TempDir(), "verify"), ArchiveLimits{}); err != nil {
		t.Fatalf("ExtractSafe failed: %v", err)
	}
}
