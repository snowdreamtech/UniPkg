// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	inspectKeys   []string
	inspectTicket string
)

var inspectCmd = &cobra.Command{
	Use:   "inspect <file.uni>",
	Short: "Inspect .uni package metadata, permissions, and trust status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		policy, err := pkgmgr.LoadTrustPolicy(inspectKeys, true)
		if err != nil {
			return err
		}
		preview, err := pkgmgr.InspectPackageWithTicket(args[0], inspectTicket, policy)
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

func init() {
	inspectCmd.Flags().StringSliceVar(&inspectKeys, "trusted-key", nil, "armored PGP public key file path(s) to trust")
	inspectCmd.Flags().StringVar(&inspectTicket, "ticket", "", "detached notarization.asc ticket file path")

	rootCmd.AddCommand(inspectCmd)
}
