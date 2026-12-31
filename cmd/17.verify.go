// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	verifyUntrusted bool
	verifyKeys      []string
)

var verifyCmd = &cobra.Command{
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
		policy, err := pkgmgr.LoadTrustPolicy(verifyKeys, verifyUntrusted)
		if err != nil {
			return err
		}
		trust, err := pkgmgr.VerifyPackageTrustWithNotarization(pkg.ChecksumsRaw, pkg.SignatureRaw, pkg.PublisherRaw, pkg.NotarizationRaw, policy)
		if err != nil {
			return err
		}
		fmt.Printf("Verified .uni package: %s@%s (runtime=%s, files=%d, trust=%s)\n",
			pkg.Manifest.Metadata.ID, pkg.Manifest.Metadata.Version, pkg.Manifest.Runtime.Type, pkg.FileCount, trust.TrustLevel)
		return nil
	},
}

func init() {
	verifyCmd.Flags().BoolVar(&verifyUntrusted, "allow-untrusted", false, "allow unsigned or untrusted .uni packages")
	verifyCmd.Flags().StringSliceVar(&verifyKeys, "trusted-key", nil, "armored PGP public key file path(s) to trust")

	rootCmd.AddCommand(verifyCmd)
}
