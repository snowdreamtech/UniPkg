// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	pkgInitType         string
	pkgInitID           string
	pkgInitName         string
	pkgInitWithBridge   bool
	pkgBuildOut         string
	pkgSignKey          string
	pkgSignPass         string
	pkgSignOut          string
	pkgVerifyUntrusted  bool
	pkgVerifyKeys       []string
	pkgKeygenName       string
	pkgKeygenEmail      string
	pkgKeygenAlgo       string
	pkgKeygenBits       int
	pkgKeygenOutDir     string
	pkgKeygenPassphrase string
)

func resolveSigningCredentials(flagKey, flagPass string) (string, string) {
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

var pkgInitCmd = &cobra.Command{
	Use:   "init [dir]",
	Short: "Initialize a standard .uni package project scaffold",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		if err := pkgmgr.InitScaffoldWithOptions(dir, pkgmgr.ScaffoldOptions{
			Type:       pkgInitType,
			ID:         pkgInitID,
			Name:       pkgInitName,
			WithBridge: pkgInitWithBridge,
		}); err != nil {
			return err
		}
		fmt.Printf("Initialized %s .uni project in %s\n", pkgInitType, dir)
		return nil
	},
}

var pkgValidateCmd = &cobra.Command{
	Use:   "validate [dir]",
	Short: "Validate manifest.toml and package layout without building a .uni archive",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		res, err := pkgmgr.ValidateProject(dir)
		if err != nil {
			return err
		}
		if jsonOutput {
			out, err := json.MarshalIndent(res, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		}
		fmt.Printf("Validated .uni project: %s@%s (type=%s, runtime=%s, files=%d)\n",
			res.ID, res.Version, res.Type, res.RuntimeType, res.FileCount)
		for _, w := range res.Warnings {
			fmt.Printf("  warning: %s\n", w)
		}
		return nil
	},
}

var pkgBuildCmd = &cobra.Command{
	Use:   "build [dir]",
	Short: "Build a deterministic .uni archive with checksums and optional PGP signature",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		signKey, signPass := resolveSigningCredentials(pkgSignKey, pkgSignPass)
		outPath, err := pkgmgr.BuildPackage(dir, pkgBuildOut, signKey, signPass)
		if err != nil {
			return err
		}
		fmt.Printf("Built .uni package: %s\n", outPath)
		return nil
	},
}

var pkgSignCmd = &cobra.Command{
	Use:   "sign <file.uni>",
	Short: "Sign or re-sign an existing .uni archive using a PGP private key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		signKey, signPass := resolveSigningCredentials(pkgSignKey, pkgSignPass)
		outPath, err := pkgmgr.SignPackage(args[0], pkgSignOut, signKey, signPass)
		if err != nil {
			return err
		}
		fmt.Printf("Signed .uni package: %s\n", outPath)
		return nil
	},
}

var pkgVerifyCmd = &cobra.Command{
	Use:   "verify <file.uni>",
	Short: "Verify .uni archive integrity, manifest, checksums, and optional signature",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tmpDir, err := os.MkdirTemp("", "unipkg-verify-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmpDir)

		pkg, err := pkgmgr.ExtractSafe(args[0], tmpDir, pkgmgr.ArchiveLimits{})
		if err != nil {
			return err
		}
		if err := pkgmgr.VerifyChecksums1To1(pkg.ChecksumsRaw, pkg.FileDigests); err != nil {
			return err
		}
		policy, err := loadTrustPolicy(pkgVerifyKeys, pkgVerifyUntrusted)
		if err != nil {
			return err
		}
		trust, err := pkgmgr.VerifyPackageTrust(pkg.ChecksumsRaw, pkg.SignatureRaw, pkg.PublisherRaw, policy)
		if err != nil {
			return err
		}
		fmt.Printf("Verified .uni package: %s@%s (runtime=%s, files=%d, trust=%s)\n",
			pkg.Manifest.Metadata.ID, pkg.Manifest.Metadata.Version, pkg.Manifest.Runtime.Type, pkg.FileCount, trust.TrustLevel)
		return nil
	},
}

var pkgInspectCmd = &cobra.Command{
	Use:   "inspect <file.uni>",
	Short: "Inspect .uni package metadata, permissions, and trust status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		policy, err := loadTrustPolicy(pkgVerifyKeys, true)
		if err != nil {
			return err
		}
		preview, err := pkgmgr.InspectPackage(args[0], policy)
		if err != nil {
			return err
		}
		out, err := json.MarshalIndent(preview, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(out))
		return nil
	},
}

var pkgKeygenCmd = &cobra.Command{
	Use:   "keygen",
	Short: "Generate a cross-platform PGP keypair for signing .uni packages",
	RunE: func(cmd *cobra.Command, args []string) error {
		pubArmored, privArmored, fingerprint, err := pkgmgr.GenerateKeypair(
			pkgKeygenName, pkgKeygenEmail, pkgKeygenAlgo, pkgKeygenBits, pkgKeygenPassphrase,
		)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(pkgKeygenOutDir, 0o750); err != nil {
			return err
		}
		pubPath := filepath.Join(pkgKeygenOutDir, "publisher.pub.asc")
		privPath := filepath.Join(pkgKeygenOutDir, "publisher.key.asc")
		if err := os.WriteFile(pubPath, []byte(pubArmored+"\n"), 0o644); err != nil { // #nosec G306 -- public key is intentionally readable
			return err
		}
		if err := os.WriteFile(privPath, []byte(privArmored+"\n"), 0o600); err != nil {
			return err
		}
		fmt.Printf("Generated %s PGP keypair (fingerprint=%s):\n  public:  %s\n  private: %s\n",
			pkgKeygenAlgo, fingerprint, pubPath, privPath)
		return nil
	},
}

func loadTrustPolicy(keyPaths []string, allowUntrusted bool) (pkgmgr.TrustPolicy, error) {
	var trustedKeys []string
	for _, kp := range keyPaths {
		raw, err := os.ReadFile(kp) // #nosec G304 -- user-provided public key path
		if err != nil {
			return pkgmgr.TrustPolicy{}, fmt.Errorf("read trusted key %s: %w", kp, err)
		}
		trustedKeys = append(trustedKeys, string(raw))
	}
	return pkgmgr.TrustPolicy{
		OfficialKeys:           pkgmgr.DefaultOfficialKeys(),
		TrustedKeys:            trustedKeys,
		RevokedKeyFingerprints: pkgmgr.DefaultRevokedKeyFingerprints(),
		DeveloperMode:          allowUntrusted,
		AllowUntrustedPackages: allowUntrusted,
	}, nil
}

func init() {
	pkgInitCmd.Flags().StringVar(&pkgInitType, "type", "static", "package type: static, process, container, or plugin")
	pkgInitCmd.Flags().StringVar(&pkgInitID, "id", "com.example.demo", "lowercase package ID")
	pkgInitCmd.Flags().StringVar(&pkgInitName, "name", "Demo App", "display name")
	pkgInitCmd.Flags().BoolVar(&pkgInitWithBridge, "with-bridge", false, "include /static/bridge.js and UniHub theme-sync boilerplate (for static/plugin)")

	pkgBuildCmd.Flags().StringVarP(&pkgBuildOut, "out", "o", "", "output .uni file path")
	pkgBuildCmd.Flags().StringVar(&pkgSignKey, "sign-key", "", "armored PGP private key file path or inline key (or UNIPKG_SIGN_KEY)")
	pkgBuildCmd.Flags().StringVar(&pkgSignPass, "passphrase", "", "PGP private key passphrase (or UNIPKG_SIGN_PASSPHRASE)")

	pkgSignCmd.Flags().StringVarP(&pkgSignOut, "out", "o", "", "output .uni file path (defaults to overwriting input)")
	pkgSignCmd.Flags().StringVar(&pkgSignKey, "sign-key", "", "armored PGP private key file path or inline key (or UNIPKG_SIGN_KEY)")
	pkgSignCmd.Flags().StringVar(&pkgSignPass, "passphrase", "", "PGP private key passphrase (or UNIPKG_SIGN_PASSPHRASE)")

	pkgVerifyCmd.Flags().BoolVar(&pkgVerifyUntrusted, "allow-untrusted", false, "allow unsigned or untrusted .uni packages")
	pkgVerifyCmd.Flags().StringSliceVar(&pkgVerifyKeys, "trusted-key", nil, "armored PGP public key file path(s) to trust")

	pkgInspectCmd.Flags().StringSliceVar(&pkgVerifyKeys, "trusted-key", nil, "armored PGP public key file path(s) to trust")

	pkgKeygenCmd.Flags().StringVar(&pkgKeygenName, "name", "UniHub Publisher", "publisher name")
	pkgKeygenCmd.Flags().StringVar(&pkgKeygenEmail, "email", "publisher@example.com", "publisher email")
	pkgKeygenCmd.Flags().StringVar(&pkgKeygenAlgo, "algo", "ed25519", "key algorithm: ed25519 or rsa")
	pkgKeygenCmd.Flags().IntVar(&pkgKeygenBits, "bits", 2048, "RSA key size in bits (used when --algo=rsa)")
	pkgKeygenCmd.Flags().StringVar(&pkgKeygenOutDir, "out-dir", ".", "output directory for publisher.pub.asc and publisher.key.asc")
	pkgKeygenCmd.Flags().StringVar(&pkgKeygenPassphrase, "passphrase", "", "optional passphrase to lock private key")

	rootCmd.AddCommand(pkgInitCmd, pkgValidateCmd, pkgBuildCmd, pkgSignCmd, pkgVerifyCmd, pkgInspectCmd, pkgKeygenCmd)
}
