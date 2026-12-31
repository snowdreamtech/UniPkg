// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var validateCmd = &cobra.Command{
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

func init() {
	rootCmd.AddCommand(validateCmd)
}
