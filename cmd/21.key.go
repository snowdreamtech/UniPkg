// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var keyCmd = &cobra.Command{
	Use:   "key",
	Short: "Inspect and manage PGP keys for .uni package signing",
}

var keyInfoCmd = &cobra.Command{
	Use:   "info <key.asc>",
	Short: "Display fingerprint, identity, and type of an armored PGP key file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := pkgmgr.InspectPGPKey(args[0])
		if err != nil {
			return err
		}
		if jsonOutput {
			out, err := json.MarshalIndent(info, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		}
		kind := "public"
		if info.IsPrivate {
			kind = "private"
		}
		fmt.Printf("Fingerprint: %s\nIdentity:    %s\nType:        %s\n", info.Fingerprint, info.Identity, kind)
		if info.IsPrivate {
			fmt.Printf("Encrypted:   %v\n", info.IsEncrypted)
		}
		return nil
	},
}

func init() {
	keyCmd.AddCommand(keyInfoCmd)
	rootCmd.AddCommand(keyCmd)
}
