// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ProtonMail/gopenpgp/v2/crypto"

	"github.com/snowdreamtech/unipkg/pkg/manifest"
)

// KeyInfo summarizes an ASCII-armored PGP public or private key file.
type KeyInfo struct {
	Fingerprint string `json:"fingerprint"`
	Identity    string `json:"identity,omitempty"`
	IsPrivate   bool   `json:"is_private"`
	IsEncrypted bool   `json:"is_encrypted,omitempty"`
}

// InspectPGPKey parses an armored PGP public or private key file and returns its metadata.
func InspectPGPKey(keyPath string) (*KeyInfo, error) {
	raw, err := os.ReadFile(keyPath) // #nosec G304 -- user-provided key path
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, errors.New("empty PGP key file")
	}
	key, err := crypto.NewKeyFromArmored(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid armored PGP key: %w", err)
	}
	info := &KeyInfo{
		Fingerprint: strings.ToUpper(key.GetFingerprint()),
		Identity:    extractPrimaryUserID(key),
		IsPrivate:   key.IsPrivate(),
	}
	if key.IsPrivate() {
		if locked, lErr := key.IsLocked(); lErr == nil {
			info.IsEncrypted = locked
		}
	}
	return info, nil
}

// ValidateResult summarizes static validation of a .uni package source directory.
type ValidateResult struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Type        string   `json:"type"`
	RuntimeType string   `json:"runtime_type"`
	FileCount   int      `json:"file_count"`
	Warnings    []string `json:"warnings,omitempty"`
}

// GenerateKeypair generates an ASCII-armored PGP keypair using pure-Go gopenpgp.
// Supported algo values: "ed25519" (or "x25519") and "rsa".
func GenerateKeypair(name, email, algo string, bits int, passphrase string) (pubArmored, privArmored, fingerprint string, err error) {
	keyType := strings.ToLower(strings.TrimSpace(algo))
	switch keyType {
	case "", "rsa":
		keyType = "rsa"
		if bits <= 0 {
			bits = 2048
		}
	case "ed25519", "x25519":
		keyType = "x25519"
		bits = 0
	default:
		return "", "", "", fmt.Errorf("unsupported key algorithm %q (supported: rsa, ed25519)", algo)
	}

	key, err := crypto.GenerateKey(name, email, keyType, bits)
	if err != nil {
		return "", "", "", err
	}
	if passphrase != "" {
		key, err = key.Lock([]byte(passphrase))
		if err != nil {
			return "", "", "", err
		}
	}
	privArmored, err = key.Armor()
	if err != nil {
		return "", "", "", err
	}
	pubArmored, err = key.GetArmoredPublicKey()
	if err != nil {
		return "", "", "", err
	}
	return pubArmored, privArmored, strings.ToUpper(key.GetFingerprint()), nil
}

// signChecksums signs checksums.sha256 bytes using a key file path or inline armored private key.
func signChecksums(checksumBytes []byte, signingKeyInput, passphrase string) ([]byte, []byte, error) {
	trimmed := strings.TrimSpace(signingKeyInput)
	if trimmed == "" {
		return nil, nil, errors.New("signing key is required")
	}

	var privArmor string
	if strings.Contains(trimmed, "-----BEGIN PGP PRIVATE KEY BLOCK-----") {
		privArmor = trimmed
	} else {
		raw, err := os.ReadFile(trimmed) // #nosec G304 -- user-provided signing key path
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read signing key: %w", err)
		}
		privArmor = string(raw)
	}

	privKey, err := crypto.NewKeyFromArmored(privArmor)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid armored PGP key: %w", err)
	}
	if passphrase != "" {
		privKey, err = privKey.Unlock([]byte(passphrase))
		if err != nil {
			return nil, nil, fmt.Errorf("failed to unlock PGP key: %w", err)
		}
	}

	kr, err := crypto.NewKeyRing(privKey)
	if err != nil {
		return nil, nil, err
	}
	sig, err := kr.SignDetached(crypto.NewPlainMessage(checksumBytes))
	if err != nil {
		return nil, nil, err
	}
	sigStr, err := sig.GetArmored()
	if err != nil {
		return nil, nil, err
	}
	var pubBytes []byte
	if pubStr, err := privKey.GetArmoredPublicKey(); err == nil {
		pubBytes = []byte(pubStr)
	}
	return []byte(sigStr), pubBytes, nil
}

// collectExtractedPayload reads extracted payload files (excluding control files) and resolves deterministic modTime.
func collectExtractedPayload(pkg *ExtractedPackage, tmpStage string) ([]string, []string, map[string][]byte, time.Time, error) {
	files := make([]string, 0, len(pkg.FileDigests))
	dirSet := make(map[string]bool)
	fileContents := make(map[string][]byte, len(pkg.FileDigests))
	for rel := range pkg.FileDigests {
		switch rel {
		case "manifest.toml", "checksums.sha256", "signature.asc", "publisher.asc", "notarization.asc":
			continue
		}
		files = append(files, rel)
		raw, err := os.ReadFile(filepath.Join(tmpStage, filepath.FromSlash(rel))) // #nosec G304 -- extracted safe relative path
		if err != nil {
			return nil, nil, nil, time.Time{}, err
		}
		fileContents[rel] = raw
		for d := filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel))); d != "." && d != ""; d = filepath.ToSlash(filepath.Dir(filepath.FromSlash(d))) {
			dirSet[d] = true
		}
	}
	sort.Strings(files)
	dirs := make([]string, 0, len(dirSet))
	for d := range dirSet {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	modTime := time.Unix(0, 0).UTC()
	if epochStr := os.Getenv("SOURCE_DATE_EPOCH"); epochStr != "" {
		if sec, err := strconv.ParseInt(epochStr, 10, 64); err == nil {
			modTime = time.Unix(sec, 0).UTC()
		}
	}
	return files, dirs, fileContents, modTime, nil
}

// SignPackage signs (or re-signs) an existing .uni package archive deterministically.
// If outPath is empty, uniPath is replaced atomically.
func SignPackage(uniPath, outPath, signingKeyInput, passphrase string) (string, error) {
	tmpStage, err := os.MkdirTemp("", "unipkg-sign-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpStage)

	pkg, err := ExtractSafe(uniPath, tmpStage, ArchiveLimits{})
	if err != nil {
		return "", err
	}
	if err := VerifyChecksums1To1(pkg.ChecksumsRaw, pkg.FileDigests); err != nil {
		return "", err
	}

	sigBytes, pubBytes, err := signChecksums(pkg.ChecksumsRaw, signingKeyInput, passphrase)
	if err != nil {
		return "", err
	}

	files, dirs, fileContents, modTime, err := collectExtractedPayload(pkg, tmpStage)
	if err != nil {
		return "", err
	}

	targetPath := outPath
	if targetPath == "" {
		targetPath = uniPath
	}
	tmpOut := targetPath + ".tmp"
	if err := writeDeterministicUni(tmpOut, pkg.ManifestRaw, pkg.ChecksumsRaw, sigBytes, pubBytes, nil, dirs, files, fileContents, pkg.Manifest.Runtime.Main, tmpStage, modTime); err != nil {
		_ = os.Remove(tmpOut)
		return "", err
	}
	if err := os.Rename(tmpOut, targetPath); err != nil {
		_ = os.Remove(tmpOut)
		return "", err
	}
	return targetPath, nil
}

// NotarizePackage adds an official notarization.asc signature over checksums.sha256
// while preserving the original developer signature.asc and publisher.asc.
// If ticketOutPath is non-empty, only the detached notarization ticket is written.
func NotarizePackage(uniPath, outPath, ticketOutPath, signingKeyInput, passphrase string) (string, error) {
	tmpStage, err := os.MkdirTemp("", "unipkg-notarize-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpStage)

	pkg, err := ExtractSafe(uniPath, tmpStage, ArchiveLimits{})
	if err != nil {
		return "", err
	}
	if err := VerifyChecksums1To1(pkg.ChecksumsRaw, pkg.FileDigests); err != nil {
		return "", err
	}

	// If developer signature and publisher key are present, ensure they are self-consistent before notarizing.
	if len(pkg.SignatureRaw) > 0 && len(pkg.PublisherRaw) > 0 {
		tv, err := VerifyPackageTrust(pkg.ChecksumsRaw, pkg.SignatureRaw, pkg.PublisherRaw, TrustPolicy{})
		if err != nil || tv.TrustLevel == TrustInvalid || tv.TrustLevel == TrustRevoked {
			if err != nil {
				return "", fmt.Errorf("developer signature validation failed before notarization: %w", err)
			}
			return "", fmt.Errorf("developer signature invalid (%s)", tv.TrustLevel)
		}
	}

	notarizationBytes, _, err := signChecksums(pkg.ChecksumsRaw, signingKeyInput, passphrase)
	if err != nil {
		return "", err
	}

	if ticketOutPath != "" {
		if err := os.WriteFile(ticketOutPath, notarizationBytes, 0o644); err != nil { // #nosec G306 -- detached public signature ticket
			return "", err
		}
		return ticketOutPath, nil
	}

	files, dirs, fileContents, modTime, err := collectExtractedPayload(pkg, tmpStage)
	if err != nil {
		return "", err
	}

	targetPath := outPath
	if targetPath == "" {
		targetPath = uniPath
	}
	tmpOut := targetPath + ".tmp"
	if err := writeDeterministicUni(tmpOut, pkg.ManifestRaw, pkg.ChecksumsRaw, pkg.SignatureRaw, pkg.PublisherRaw, notarizationBytes, dirs, files, fileContents, pkg.Manifest.Runtime.Main, tmpStage, modTime); err != nil {
		_ = os.Remove(tmpOut)
		return "", err
	}
	if err := os.Rename(tmpOut, targetPath); err != nil {
		_ = os.Remove(tmpOut)
		return "", err
	}
	return targetPath, nil
}

// ValidateProject validates manifest.toml and directory layout in sourceDir without building a .uni archive.
func ValidateProject(sourceDir string) (*ValidateResult, error) {
	manifestPath := filepath.Join(sourceDir, "manifest.toml")
	mBytes, err := os.ReadFile(manifestPath) // #nosec G304 -- user-provided project directory
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest.toml: %w", err)
	}
	m, err := manifest.Parse(mBytes)
	if err != nil {
		return nil, err
	}
	if !m.IsUniPackage() {
		return nil, errors.New("manifest.toml must declare spec_version")
	}

	ignorePatterns := loadUniIgnore(filepath.Join(sourceDir, ".uniignore"))
	files, _, err := collectPackageEntries(sourceDir, "", ignorePatterns)
	if err != nil {
		return nil, err
	}

	fileSet := make(map[string]bool, len(files))
	for _, f := range files {
		fileSet[f] = true
	}

	var warnings []string
	switch m.Runtime.Type {
	case manifest.RuntimeStatic:
		if !fileSet["web/index.html"] {
			warnings = append(warnings, "web/index.html not found in project")
		}
	case manifest.RuntimeContainer:
		hasCompose := false
		for _, cf := range ComposeFilenames {
			if fileSet[cf] {
				hasCompose = true
				break
			}
		}
		if !hasCompose {
			return nil, errors.New("container runtime requires compose.yaml (or docker-compose.yaml)")
		}
	}

	return &ValidateResult{
		ID:          m.Metadata.ID,
		Name:        m.Metadata.Name,
		Version:     m.Metadata.Version,
		Type:        string(m.Metadata.Type),
		RuntimeType: string(m.Runtime.Type),
		FileCount:   len(files),
		Warnings:    warnings,
	}, nil
}

// ResolveSigningCredentials resolves signing key and passphrase from flags with env fallbacks.
func ResolveSigningCredentials(flagKey, flagPass string) (string, string) {
	key := flagKey
	if key == "" {
		key = os.Getenv("UNIPKG_SIGN_KEY")
	}
	pass := flagPass
	if pass == "" {
		pass = os.Getenv("UNIPKG_SIGN_PASSPHRASE")
	}
	return key, pass
}

// LoadTrustPolicy builds a TrustPolicy from user-supplied public key files and built-in defaults.
func LoadTrustPolicy(keyPaths []string, allowUntrusted bool) (TrustPolicy, error) {
	var trustedKeys []string
	for _, kp := range keyPaths {
		raw, err := os.ReadFile(kp) // #nosec G304 -- user-provided public key path
		if err != nil {
			return TrustPolicy{}, fmt.Errorf("read trusted key %s: %w", kp, err)
		}
		trustedKeys = append(trustedKeys, string(raw))
	}
	return TrustPolicy{
		OfficialKeys:           DefaultOfficialKeys(),
		TrustedKeys:            trustedKeys,
		RevokedKeyFingerprints: DefaultRevokedKeyFingerprints(),
		DeveloperMode:          allowUntrusted,
		AllowUntrustedPackages: allowUntrusted,
	}, nil
}
