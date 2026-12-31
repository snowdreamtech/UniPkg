// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateKeypairEd25519AndRSA(t *testing.T) {
	pubEd, privEd, fpEd, err := GenerateKeypair("Ed Publisher", "ed@example.com", "ed25519", 0, "secret123")
	if err != nil {
		t.Fatalf("GenerateKeypair ed25519 failed: %v", err)
	}
	if !strings.Contains(pubEd, "BEGIN PGP PUBLIC KEY BLOCK") || !strings.Contains(privEd, "BEGIN PGP PRIVATE KEY BLOCK") {
		t.Fatalf("expected armored PGP keys for ed25519")
	}
	if len(fpEd) != 40 {
		t.Fatalf("expected 40-char fingerprint, got %q", fpEd)
	}

	pubRSA, privRSA, fpRSA, err := GenerateKeypair("RSA Publisher", "rsa@example.com", "rsa", 2048, "")
	if err != nil {
		t.Fatalf("GenerateKeypair rsa failed: %v", err)
	}
	if !strings.Contains(pubRSA, "BEGIN PGP PUBLIC KEY BLOCK") || !strings.Contains(privRSA, "BEGIN PGP PRIVATE KEY BLOCK") {
		t.Fatalf("expected armored PGP keys for rsa")
	}
	if len(fpRSA) != 40 {
		t.Fatalf("expected 40-char fingerprint, got %q", fpRSA)
	}

	if _, _, _, err := GenerateKeypair("Bad", "bad@example.com", "ecdsa", 0, ""); err == nil {
		t.Fatalf("expected error for unsupported algorithm")
	}
}

func TestValidateAndSignPackage(t *testing.T) {
	tmpDir := t.TempDir()
	projDir := filepath.Join(tmpDir, "demo")
	if err := InitScaffoldWithOptions(projDir, ScaffoldOptions{
		Type: "static",
		ID:   "com.example.sign",
		Name: "Sign Test",
	}); err != nil {
		t.Fatalf("InitScaffoldWithOptions failed: %v", err)
	}

	valRes, err := ValidateProject(projDir)
	if err != nil {
		t.Fatalf("ValidateProject failed: %v", err)
	}
	if valRes.ID != "com.example.sign" || valRes.RuntimeType != "static" || valRes.FileCount == 0 {
		t.Fatalf("unexpected ValidateResult: %+v", valRes)
	}

	// Build unsigned package first.
	unsignedPath := filepath.Join(tmpDir, "unsigned.uni")
	if _, err := BuildPackage(projDir, unsignedPath, "", ""); err != nil {
		t.Fatalf("BuildPackage failed: %v", err)
	}

	// Generate Ed25519 keypair and sign in-place using inline armored private key.
	pubArmored, privArmored, _, err := GenerateKeypair("CI Signer", "ci@example.com", "ed25519", 0, "pass123")
	if err != nil {
		t.Fatalf("GenerateKeypair failed: %v", err)
	}
	if _, err := SignPackage(unsignedPath, "", privArmored, "pass123"); err != nil {
		t.Fatalf("SignPackage failed: %v", err)
	}

	// Inspect and verify trust with generated public key.
	ins, err := InspectPackage(unsignedPath, TrustPolicy{
		TrustedKeys: []string{pubArmored},
	})
	if err != nil {
		t.Fatalf("InspectPackage failed: %v", err)
	}
	if ins.TrustLevel != TrustTrusted {
		t.Fatalf("expected TrustTrusted, got %s (warnings=%v)", ins.TrustLevel, ins.Warnings)
	}

	// Verify ValidateProject fails when manifest.toml is missing.
	if _, err := ValidateProject(filepath.Join(tmpDir, "missing")); err == nil {
		t.Fatalf("expected error for missing manifest.toml")
	}
	// Verify ValidateProject fails for container runtime without compose file.
	containerDir := filepath.Join(tmpDir, "bad-container")
	if err := os.MkdirAll(containerDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifestTOML := "spec_version = \"1.0\"\n[metadata]\nid = \"com.example.badc\"\ntype = \"app\"\nname = \"Bad\"\nversion = \"1.0.0\"\n[engines]\nunihub = \">=1.0.0\"\n[runtime]\ntype = \"container\"\n"
	if err := os.WriteFile(filepath.Join(containerDir, "manifest.toml"), []byte(manifestTOML), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateProject(containerDir); err == nil {
		t.Fatalf("expected error for container runtime without compose file")
	}
}

func TestNotarizePackageAndTrustNotarized(t *testing.T) {
	tmpDir := t.TempDir()
	projDir := filepath.Join(tmpDir, "demo")
	if err := InitScaffoldWithOptions(projDir, ScaffoldOptions{
		Type: "static",
		ID:   "com.example.notarize",
		Name: "Notarize Test",
	}); err != nil {
		t.Fatalf("InitScaffoldWithOptions failed: %v", err)
	}

	devPub, devPriv, devFP, err := GenerateKeypair("Third Party Dev", "dev@example.com", "ed25519", 0, "")
	if err != nil {
		t.Fatalf("GenerateKeypair dev failed: %v", err)
	}
	officialPub, officialPriv, _, err := GenerateKeypair("SnowdreamTech Official", "official@snowdreamtech.com", "ed25519", 0, "")
	if err != nil {
		t.Fatalf("GenerateKeypair official failed: %v", err)
	}

	// Build and sign with developer key.
	uniPath := filepath.Join(tmpDir, "app.uni")
	if _, err := BuildPackage(projDir, uniPath, "", ""); err != nil {
		t.Fatalf("BuildPackage failed: %v", err)
	}
	if _, err := SignPackage(uniPath, "", devPriv, ""); err != nil {
		t.Fatalf("SignPackage failed: %v", err)
	}

	// Notarize with official key (preserving developer signature).
	if _, err := NotarizePackage(uniPath, "", "", officialPriv, ""); err != nil {
		t.Fatalf("NotarizePackage failed: %v", err)
	}

	// Export detached ticket only.
	ticketPath := filepath.Join(tmpDir, "notarization.asc")
	if _, err := NotarizePackage(uniPath, "", ticketPath, officialPriv, ""); err != nil {
		t.Fatalf("NotarizePackage ticket-only failed: %v", err)
	}
	ticketRaw, err := os.ReadFile(ticketPath)
	if err != nil || !strings.Contains(string(ticketRaw), "BEGIN PGP SIGNATURE") {
		t.Fatalf("expected armored notarization.asc ticket, got err=%v", err)
	}

	// Verify with OfficialKeys only -> TrustNotarized, preserving developer identity & fingerprint.
	ins, err := InspectPackage(uniPath, TrustPolicy{
		OfficialKeys: []string{officialPub},
	})
	if err != nil {
		t.Fatalf("InspectPackage failed: %v", err)
	}
	if ins.TrustLevel != TrustNotarized {
		t.Fatalf("expected TrustNotarized, got %s (warnings=%v)", ins.TrustLevel, ins.Warnings)
	}
	if ins.PublisherFingerprint != devFP {
		t.Fatalf("expected preserved developer fingerprint %s, got %s", devFP, ins.PublisherFingerprint)
	}
	if !strings.Contains(ins.PublisherIdentity, "Third Party Dev") {
		t.Fatalf("expected preserved developer identity, got %q", ins.PublisherIdentity)
	}
	if !(TrustPolicy{}).IsInstallAllowed(TrustNotarized) {
		t.Fatalf("expected TrustNotarized to be install-allowed")
	}

	// If developer key is revoked, notarized package must be rejected as TrustRevoked.
	revokedIns, err := InspectPackage(uniPath, TrustPolicy{
		OfficialKeys:           []string{officialPub},
		RevokedKeyFingerprints: map[string]bool{devFP: true},
	})
	if err != nil {
		t.Fatalf("InspectPackage revoked check failed: %v", err)
	}
	if revokedIns.TrustLevel != TrustRevoked {
		t.Fatalf("expected TrustRevoked when developer key is revoked, got %s", revokedIns.TrustLevel)
	}
	_ = devPub
}
