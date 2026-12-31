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
