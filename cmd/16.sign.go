// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	signOut      string
	signKeyFlag  string
	signPassFlag string
)

var signCmd = &cobra.Command{
	Use:   "sign <file.uni>",
	Short: "Sign or re-sign an existing .uni archive using a PGP private key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		signKey, signPass := pkgmgr.ResolveSigningCredentials(signKeyFlag, signPassFlag)
		outPath, err := pkgmgr.SignPackage(args[0], signOut, signKey, signPass)
		if err != nil {
			return err
		}
		fmt.Printf("Signed .uni package: %s\n", outPath)
		return nil
	},
}

func init() {
	signCmd.Flags().StringVarP(&signOut, "out", "o", "", "output .uni file path (defaults to overwriting input)")
	signCmd.Flags().StringVar(&signKeyFlag, "sign-key", "", "armored PGP private key file path or inline key (or UNIPKG_SIGN_KEY)")
	signCmd.Flags().StringVar(&signPassFlag, "passphrase", "", "PGP private key passphrase (or UNIPKG_SIGN_PASSPHRASE)")

	rootCmd.AddCommand(signCmd)
}
