// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ProtonMail/gopenpgp/v2/crypto"

	"github.com/snowdreamtech/unipkg/pkg/manifest"
)

var defaultExcludedNames = map[string]bool{
	".git":         true,
	".gitignore":   true,
	".DS_Store":    true,
	"Thumbs.db":    true,
	"node_modules": true,
}

// ScaffoldOptions configures project generation for unihub pkg init.
type ScaffoldOptions struct {
	Type       string
	ID         string
	Name       string
	WithBridge bool
}

// InitScaffold creates a standard .uni project skeleton for the specified runtime/extension type.
func InitScaffold(targetDir, pkgType, id, name string) error {
	return InitScaffoldWithOptions(targetDir, ScaffoldOptions{
		Type: pkgType,
		ID:   id,
		Name: name,
	})
}

// InitScaffoldWithOptions creates a .uni project skeleton with optional UniHub Bridge integration.
func InitScaffoldWithOptions(targetDir string, opts ScaffoldOptions) error {
	pkgType := opts.Type
	id := opts.ID
	name := opts.Name
	if id == "" {
		id = "com.example.demo"
	}
	if name == "" {
		name = "Demo App"
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}

	var manifestBody string
	switch pkgType {
	case "static":
		manifestBody = fmt.Sprintf(`spec_version = "1.0"

[metadata]
id = %q
type = "app"
name = %q
version = "1.0.0"
category = "utilities"

[engines]
unihub = ">=1.0.0"

[permissions]
required = []

[lifecycle]
mode = "foreground"
close_action = "destroy"

[runtime]
type = "static"
`, id, name)
		if err := writeScaffoldWebAssets(targetDir, name, opts.WithBridge); err != nil {
			return err
		}
	case "process":
		manifestBody = fmt.Sprintf(`spec_version = "1.0"

[metadata]
id = %q
type = "app"
name = %q
version = "1.0.0"
category = "utilities"

[engines]
unihub = ">=1.0.0"

[permissions]
required = []

[lifecycle]
mode = "service"
close_action = "hide"

[runtime]
type = "process"
platforms = ["%s/%s"]
main = "bin/app"
args = ["--port", "{{PORT}}"]
health_path = "/healthz"
`, id, name, runtime.GOOS, runtime.GOARCH)
		if err := os.MkdirAll(filepath.Join(targetDir, "bin"), 0o755); err != nil {
			return err
		}
	case "container":
		manifestBody = fmt.Sprintf(`spec_version = "1.0"

[metadata]
id = %q
type = "app"
name = %q
version = "1.0.0"
category = "utilities"

[engines]
unihub = ">=1.0.0"

[permissions]
required = []

[lifecycle]
mode = "service"
close_action = "hide"

[runtime]
type = "container"
service = "web"
port = 8080
`, id, name)
		composeBody := "services:\n  web:\n    image: nginx:1.27\n"
		if err := os.WriteFile(filepath.Join(targetDir, "compose.yaml"), []byte(composeBody), 0o644); err != nil {
			return err
		}
	case "plugin":
		manifestBody = fmt.Sprintf(`spec_version = "1.0"

[metadata]
id = %q
type = "plugin"
name = %q
version = "1.0.0"

[host]
app = "unihub.app.sites"
min_version = ">=1.0.0"

[engines]
unihub = ">=1.0.0"

[runtime]
type = "static"
`, id, name)
		if err := writeScaffoldWebAssets(targetDir, name, opts.WithBridge); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported --type %q (expected static, process, container, or plugin)", pkgType)
	}

	if err := os.WriteFile(filepath.Join(targetDir, "manifest.toml"), []byte(manifestBody), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(targetDir, ".uniignore"), []byte(".git/\n.env\n.env.*\nnode_modules/\n"), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(targetDir, "README.md"), []byte("# "+name+"\n"), 0o644)
}

func writeScaffoldWebAssets(targetDir, name string, withBridge bool) error {
	webDir := filepath.Join(targetDir, "web")
	if err := os.MkdirAll(webDir, 0o755); err != nil {
		return err
	}
	if !withBridge {
		return os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<!doctype html><html><body><h1>"+name+"</h1></body></html>\n"), 0o644)
	}

	css := `:root {
  color-scheme: light;
  --bg-primary: var(--unihub-theme-bg, transparent);
  --bg-surface: var(--unihub-theme-surface, var(--unihub-theme-card, transparent));
  --bg-card: var(--unihub-theme-card, var(--unihub-theme-surface, transparent));
  --bg-subtle: var(--unihub-theme-surface, transparent);
  --border-color: var(--unihub-theme-border, #e2e8f0);
  --text-primary: var(--unihub-theme-text, #0f172a);
  --text-muted: var(--unihub-theme-muted, #64748b);
  --accent: var(--unihub-theme-accent, #0284c7);
  --accent-light: var(--unihub-theme-accent-light, #e0f2fe);
}

[data-theme="dark"],
.dark {
  color-scheme: dark;
  --bg-primary: var(--unihub-theme-bg, transparent);
  --bg-surface: var(--unihub-theme-surface, var(--unihub-theme-card, transparent));
  --bg-card: var(--unihub-theme-card, var(--unihub-theme-surface, transparent));
  --bg-subtle: var(--unihub-theme-surface, transparent);
  --border-color: var(--unihub-theme-border, #1f2937);
  --text-primary: var(--unihub-theme-text, #f8fafc);
  --text-muted: var(--unihub-theme-muted, #94a3b8);
  --accent: var(--unihub-theme-accent, #38bdf8);
  --accent-light: var(--unihub-theme-accent-light, rgba(56, 189, 248, 0.1));
}

* { box-sizing: border-box; }
body {
  margin: 0;
  padding: 16px;
  font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "PingFang SC", "Microsoft YaHei", sans-serif;
  background-color: var(--bg-primary);
  color: var(--text-primary);
}
::-webkit-scrollbar { width: 6px; height: 6px; }
::-webkit-scrollbar-track { background: transparent; }
::-webkit-scrollbar-thumb { background: color-mix(in srgb, var(--text-muted) 30%, transparent); border-radius: 9999px; }
.card {
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  padding: 16px;
}
.btn {
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  background: var(--bg-subtle);
  color: var(--text-primary);
  cursor: pointer;
}
.btn-primary { background: var(--accent); border-color: var(--accent); color: #fff; }
`
	if err := os.WriteFile(filepath.Join(webDir, "unihub-theme.css"), []byte(css), 0o644); err != nil {
		return err
	}

	html := fmt.Sprintf(`<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>%s</title>
    <script>
      (function () {
        var p = new URLSearchParams(window.location.search);
        var t = p.get("theme");
        if (!t) {
          try {
            t = window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
          } catch (e) {
            t = "light";
          }
        }
        document.documentElement.setAttribute("data-theme", t);
        document.documentElement.classList.toggle("dark", t === "dark");
      })();
    </script>
    <link rel="stylesheet" href="./unihub-theme.css" />
    <script src="/static/bridge.js"></script>
  </head>
  <body>
    <div class="card">
      <h2 style="margin-top:0">%s</h2>
      <p id="status" style="color:var(--text-muted)">Syncing with UniHub host...</p>
      <div style="display:flex;gap:8px;flex-wrap:wrap">
        <button class="btn btn-primary" id="btn-toast">Toast</button>
        <button class="btn" id="btn-confirm">Confirm</button>
        <button class="btn" id="btn-picker">File Picker</button>
      </div>
    </div>
    <script>
      (function () {
        var statusEl = document.getElementById("status");
        function renderState(theme, locale) {
          statusEl.textContent = "Theme: " + (theme || "light") + " | Locale: " + (locale || "en-US");
        }
        if (window.UniHubBridge) {
          window.UniHubBridge.initPlugin(function (initData) {
            renderState(initData && initData.theme, initData && initData.locale);
          });
          window.UniHubBridge.on("theme_change", function (theme) {
            renderState(theme, window.UniHubBridge.getLocale());
          });
          window.UniHubBridge.on("locale_change", function (locale) {
            renderState(window.UniHubBridge.getTheme(), locale);
          });
        }
        document.getElementById("btn-toast").onclick = function () {
          if (window.UniHubBridge) window.UniHubBridge.toast("success", "Hello from %s");
        };
        document.getElementById("btn-confirm").onclick = async function () {
          if (window.UniHubBridge) {
            var ok = await window.UniHubBridge.confirm("Proceed with action?");
            window.UniHubBridge.toast("info", "Confirmed: " + ok);
          }
        };
        document.getElementById("btn-picker").onclick = async function () {
          if (window.UniHubBridge) {
            var res = await window.UniHubBridge.openFilePicker({ multiple: false });
            if (!res.canceled && res.paths.length > 0) {
              window.UniHubBridge.toast("info", "Picked: " + res.paths[0]);
            }
          }
        };
      })();
    </script>
  </body>
</html>
`, name, name, name)
	return os.WriteFile(filepath.Join(webDir, "index.html"), []byte(html), 0o644)
}

// BuildPackage deterministically packs sourceDir into outPath (.uni tar.gz), generating checksums.sha256 and optional signature.asc.
func BuildPackage(sourceDir, outPath, signingKeyPath, passphrase string) (string, error) {
	manifestPath := filepath.Join(sourceDir, "manifest.toml")
	mBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", fmt.Errorf("failed to read manifest.toml: %w", err)
	}
	m, err := manifest.Parse(mBytes)
	if err != nil {
		return "", err
	}
	if !m.IsUniPackage() {
		return "", errors.New("manifest.toml must declare spec_version")
	}

	if outPath == "" {
		archTag := "universal"
		if m.Runtime.Type == manifest.RuntimeProcess && len(m.Runtime.Platforms) > 0 {
			archTag = strings.ReplaceAll(m.Runtime.Platforms[0], "/", "-")
		}
		outPath = filepath.Join(sourceDir, fmt.Sprintf("%s-%s-%s.uni", m.Metadata.ID, m.Metadata.Version, archTag))
	}

	ignorePatterns := loadUniIgnore(filepath.Join(sourceDir, ".uniignore"))
	files, dirs, err := collectPackageEntries(sourceDir, outPath, ignorePatterns)
	if err != nil {
		return "", err
	}

	// Build checksums.sha256 in deterministic sorted order.
	var checksumBuf bytes.Buffer
	fileContents := make(map[string][]byte, len(files))
	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(sourceDir, filepath.FromSlash(rel)))
		if err != nil {
			return "", err
		}
		fileContents[rel] = raw
		sum := sha256.Sum256(raw)
		fmt.Fprintf(&checksumBuf, "%s  %s\n", hex.EncodeToString(sum[:]), rel)
	}
	checksumBytes := checksumBuf.Bytes()

	var sigBytes []byte
	var pubBytes []byte
	if signingKeyPath != "" {
		privArmor, err := os.ReadFile(signingKeyPath)
		if err != nil {
			return "", fmt.Errorf("failed to read signing key: %w", err)
		}
		privKey, err := crypto.NewKeyFromArmored(string(privArmor))
		if err != nil {
			return "", fmt.Errorf("invalid armored PGP key: %w", err)
		}
		if passphrase != "" {
			privKey, err = privKey.Unlock([]byte(passphrase))
			if err != nil {
				return "", fmt.Errorf("failed to unlock PGP key: %w", err)
			}
		}
		kr, err := crypto.NewKeyRing(privKey)
		if err != nil {
			return "", err
		}
		sig, err := kr.SignDetached(crypto.NewPlainMessage(checksumBytes))
		if err != nil {
			return "", err
		}
		sigStr, err := sig.GetArmored()
		if err != nil {
			return "", err
		}
		sigBytes = []byte(sigStr)
		pubStr, err := privKey.GetArmoredPublicKey()
		if err == nil {
			pubBytes = []byte(pubStr)
		}
	}

	modTime := time.Unix(0, 0).UTC()
	if epochStr := os.Getenv("SOURCE_DATE_EPOCH"); epochStr != "" {
		if sec, err := strconv.ParseInt(epochStr, 10, 64); err == nil {
			modTime = time.Unix(sec, 0).UTC()
		}
	}

	if err := writeDeterministicUni(outPath, mBytes, checksumBytes, sigBytes, pubBytes, dirs, files, fileContents, m.Runtime.Main, sourceDir, modTime); err != nil {
		return "", err
	}
	return outPath, nil
}

func writeDeterministicUni(outPath string, manifestBytes, checksumsBytes, sigBytes, pubBytes []byte, dirs, files []string, fileContents map[string][]byte, runtimeMain, sourceDir string, modTime time.Time) error {
	outFile, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	gzw := gzip.NewWriter(outFile)
	gzw.Header.ModTime = modTime
	tw := tar.NewWriter(gzw)

	writeMem := func(name string, data []byte, mode int64) error {
		hdr := &tar.Header{
			Name:     name,
			Mode:     mode,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
			ModTime:  modTime,
			Format:   tar.FormatPAX,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if len(data) > 0 {
			_, err := tw.Write(data)
			return err
		}
		return nil
	}

	// Metadata-first ordering: [1] manifest.toml, [2] checksums.sha256, [3] signature.asc, [4] publisher.asc
	if err := writeMem("manifest.toml", manifestBytes, 0o644); err != nil {
		return err
	}
	if err := writeMem("checksums.sha256", checksumsBytes, 0o644); err != nil {
		return err
	}
	if len(sigBytes) > 0 {
		if err := writeMem("signature.asc", sigBytes, 0o644); err != nil {
			return err
		}
	}
	if len(pubBytes) > 0 {
		if err := writeMem("publisher.asc", pubBytes, 0o644); err != nil {
			return err
		}
	}

	// [5] Icons & [6] Docs first, then [7] Payload directories & files
	priorityTop := []string{"icon.svg", "icon.png", "LICENSE", "README.md", "CHANGELOG.md"}
	written := map[string]bool{"manifest.toml": true}
	for _, p := range priorityTop {
		if data, ok := fileContents[p]; ok {
			if err := writeMem(p, data, 0o644); err != nil {
				return err
			}
			written[p] = true
		}
	}

	for _, d := range dirs {
		if err := tw.WriteHeader(&tar.Header{
			Name:     d,
			Mode:     0o755,
			Typeflag: tar.TypeDir,
			ModTime:  modTime,
			Format:   tar.FormatPAX,
		}); err != nil {
			return err
		}
	}

	for _, rel := range files {
		if written[rel] {
			continue
		}
		mode := int64(0o644)
		if strings.HasPrefix(rel, "bin/") {
			if rel == runtimeMain {
				mode = 0o755
			} else if st, err := os.Stat(filepath.Join(sourceDir, filepath.FromSlash(rel))); err == nil && (st.Mode()&0o111 != 0) {
				mode = 0o755
			}
		}
		if err := writeMem(rel, fileContents[rel], mode); err != nil {
			return err
		}
	}

	if err := tw.Close(); err != nil {
		return err
	}
	return gzw.Close()
}

func loadUniIgnore(path string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var patterns []string
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		patterns = append(patterns, strings.TrimSuffix(trimmed, "/"))
	}
	return patterns
}

func isIgnoredPath(rel string, name string, ignorePatterns []string) bool {
	if defaultExcludedNames[name] || strings.HasPrefix(name, ".env") || strings.HasSuffix(name, ".swp") || strings.HasSuffix(name, ".uni") || name == ".uniignore" {
		return true
	}
	for _, pat := range ignorePatterns {
		if strings.HasPrefix(pat, "/") {
			anchored := strings.TrimPrefix(pat, "/")
			if anchored == rel {
				return true
			}
			continue
		}
		if pat == name || pat == rel {
			return true
		}
		if matched, _ := filepath.Match(pat, name); matched {
			return true
		}
	}
	return false
}

func collectPackageEntries(sourceDir, outPath string, ignorePatterns []string) (files []string, dirs []string, err error) {
	absOut, _ := filepath.Abs(outPath)
	err = filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == sourceDir {
			return nil
		}
		absPath, _ := filepath.Abs(path)
		if absPath == absOut {
			return nil
		}
		rel, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		name := d.Name()
		if isIgnoredPath(relSlash, name, ignorePatterns) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if controlSignatureFiles[relSlash] {
			return nil
		}
		if d.IsDir() {
			if err := ValidateArchivePath(relSlash, true); err != nil {
				return err
			}
			dirs = append(dirs, relSlash)
			return nil
		}
		if err := ValidateArchivePath(relSlash, false); err != nil {
			return err
		}
		files = append(files, relSlash)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(dirs)
	sort.Strings(files)
	return files, dirs, nil
}
