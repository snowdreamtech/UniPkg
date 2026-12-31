// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	buildOut      string
	buildSignKey  string
	buildSignPass string
)

var buildCmd = &cobra.Command{
	Use:   "build [dir]",
	Short: "Build a deterministic .uni archive with checksums and optional PGP signature",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		signKey, signPass := pkgmgr.ResolveSigningCredentials(buildSignKey, buildSignPass)
		outPath, err := pkgmgr.BuildPackage(dir, buildOut, signKey, signPass)
		if err != nil {
			return err
		}
		fmt.Printf("Built .uni package: %s\n", outPath)
		return nil
	},
}

func init() {
	buildCmd.Flags().StringVarP(&buildOut, "out", "o", "", "output .uni file path")
	buildCmd.Flags().StringVar(&buildSignKey, "sign-key", "", "armored PGP private key file path or inline key (or UNIPKG_SIGN_KEY)")
	buildCmd.Flags().StringVar(&buildSignPass, "passphrase", "", "PGP private key passphrase (or UNIPKG_SIGN_PASSPHRASE)")

	rootCmd.AddCommand(buildCmd)
}
