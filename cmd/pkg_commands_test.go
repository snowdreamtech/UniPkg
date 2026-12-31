// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPkgCLIWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	projDir := filepath.Join(tmpDir, "myapp")
	keysDir := filepath.Join(tmpDir, "keys")
	uniPath := filepath.Join(tmpDir, "myapp.uni")

	// 1. init
	rootCmd.SetArgs([]string{"init", projDir, "--type", "static", "--id", "com.example.clicmd", "--name", "CLI Test"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	// 2. validate (human + json)
	rootCmd.SetArgs([]string{"validate", projDir})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("validate failed: %v", err)
	}
	jsonOutput = true
	rootCmd.SetArgs([]string{"validate", projDir})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("validate --json failed: %v", err)
	}
	jsonOutput = false

	// 3. keygen (ed25519 with passphrase)
	rootCmd.SetArgs([]string{"keygen", "--algo", "ed25519", "--name", "CLI Pub", "--email", "cli@example.com", "--out-dir", keysDir, "--passphrase", "clipass"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("keygen failed: %v", err)
	}
	pubPath := filepath.Join(keysDir, "publisher.pub.asc")
	privPath := filepath.Join(keysDir, "publisher.key.asc")
	if _, err := os.Stat(pubPath); err != nil {
		t.Fatalf("expected public key at %s: %v", pubPath, err)
	}
	if _, err := os.Stat(privPath); err != nil {
		t.Fatalf("expected private key at %s: %v", privPath, err)
	}

	// 4. build (unsigned)
	rootCmd.SetArgs([]string{"build", projDir, "-o", uniPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("build failed: %v", err)
	}

	// 5. sign via UNIPKG_SIGN_KEY & UNIPKG_SIGN_PASSPHRASE env vars
	t.Setenv("UNIPKG_SIGN_KEY", privPath)
	t.Setenv("UNIPKG_SIGN_PASSPHRASE", "clipass")
	rootCmd.SetArgs([]string{"sign", uniPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("sign failed: %v", err)
	}

	// 6. verify with trusted public key
	rootCmd.SetArgs([]string{"verify", uniPath, "--trusted-key", pubPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("verify failed: %v", err)
	}

	// 7. inspect
	rootCmd.SetArgs([]string{"inspect", uniPath, "--trusted-key", pubPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("inspect failed: %v", err)
	}

	// 8. notarize with official key and verify via UNIHUB_PKG_OFFICIAL_KEYS
	notaryDir := filepath.Join(tmpDir, "notary")
	rootCmd.SetArgs([]string{"keygen", "--algo", "ed25519", "--name", "Official Notary", "--email", "notary@snowdreamtech.com", "--out-dir", notaryDir, "--passphrase", ""})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("notary keygen failed: %v", err)
	}
	notaryPubPath := filepath.Join(notaryDir, "publisher.pub.asc")
	notaryPrivPath := filepath.Join(notaryDir, "publisher.key.asc")
	notaryPubRaw, err := os.ReadFile(notaryPubPath)
	if err != nil {
		t.Fatalf("read notary pub failed: %v", err)
	}

	t.Setenv("UNIPKG_SIGN_KEY", notaryPrivPath)
	t.Setenv("UNIPKG_SIGN_PASSPHRASE", "")
	rootCmd.SetArgs([]string{"notarize", uniPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("notarize failed: %v", err)
	}

	ticketPath := filepath.Join(tmpDir, "notarization.asc")
	rootCmd.SetArgs([]string{"notarize", uniPath, "--ticket-out", ticketPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("notarize --ticket-out failed: %v", err)
	}
	if _, err := os.Stat(ticketPath); err != nil {
		t.Fatalf("expected ticket at %s: %v", ticketPath, err)
	}

	t.Setenv("UNIHUB_PKG_OFFICIAL_KEYS", string(notaryPubRaw))
	verifyKeys = nil
	rootCmd.SetArgs([]string{"verify", uniPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("verify notarized failed: %v", err)
	}

	// 9. verify & inspect with detached --ticket on a freshly signed (un-notarized) archive
	rootCmd.SetArgs([]string{"build", projDir, "-o", uniPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("rebuild failed: %v", err)
	}
	t.Setenv("UNIPKG_SIGN_KEY", privPath)
	t.Setenv("UNIPKG_SIGN_PASSPHRASE", "clipass")
	rootCmd.SetArgs([]string{"sign", uniPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("resign failed: %v", err)
	}
	rootCmd.SetArgs([]string{"verify", uniPath, "--ticket", ticketPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("verify --ticket failed: %v", err)
	}
	verifyTicket = ""
	rootCmd.SetArgs([]string{"inspect", uniPath, "--ticket", ticketPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("inspect --ticket failed: %v", err)
	}
	inspectTicket = ""

	// 10. key info (public + encrypted private)
	rootCmd.SetArgs([]string{"key", "info", pubPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("key info public failed: %v", err)
	}
	jsonOutput = true
	rootCmd.SetArgs([]string{"key", "info", privPath})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("key info private --json failed: %v", err)
	}
	jsonOutput = false
}
