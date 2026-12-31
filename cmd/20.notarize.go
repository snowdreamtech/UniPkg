// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	notarizeOut       string
	notarizeTicketOut string
	notarizeKeyFlag   string
	notarizePassFlag  string
)

var notarizeCmd = &cobra.Command{
	Use:   "notarize <file.uni>",
	Short: "Notarize a .uni package with an official/notary signature (preserving developer signature)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		signKey, signPass := pkgmgr.ResolveSigningCredentials(notarizeKeyFlag, notarizePassFlag)
		outPath, err := pkgmgr.NotarizePackage(args[0], notarizeOut, notarizeTicketOut, signKey, signPass)
		if err != nil {
			return err
		}
		if notarizeTicketOut != "" {
			fmt.Printf("Exported notarization ticket: %s\n", outPath)
			return nil
		}
		fmt.Printf("Notarized .uni package: %s\n", outPath)
		return nil
	},
}

func init() {
	notarizeCmd.Flags().StringVarP(&notarizeOut, "out", "o", "", "output .uni file path (defaults to overwriting input)")
	notarizeCmd.Flags().StringVar(&notarizeTicketOut, "ticket-out", "", "write detached notarization.asc ticket only without modifying .uni")
	notarizeCmd.Flags().StringVar(&notarizeKeyFlag, "sign-key", "", "armored PGP private key file path or inline key (or UNIPKG_SIGN_KEY)")
	notarizeCmd.Flags().StringVar(&notarizePassFlag, "passphrase", "", "PGP private key passphrase (or UNIPKG_SIGN_PASSPHRASE)")

	rootCmd.AddCommand(notarizeCmd)
}
