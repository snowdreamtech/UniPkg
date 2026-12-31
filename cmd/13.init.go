// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	initType       string
	initID         string
	initName       string
	initWithBridge bool
)

var initCmd = &cobra.Command{
	Use:   "init [dir]",
	Short: "Initialize a standard .uni package project scaffold",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := "."
		if len(args) > 0 {
			dir = args[0]
		}
		if err := pkgmgr.InitScaffoldWithOptions(dir, pkgmgr.ScaffoldOptions{
			Type:       initType,
			ID:         initID,
			Name:       initName,
			WithBridge: initWithBridge,
		}); err != nil {
			return err
		}
		fmt.Printf("Initialized %s .uni project in %s\n", initType, dir)
		return nil
	},
}

func init() {
	initCmd.Flags().StringVar(&initType, "type", "static", "package type: static, process, container, or plugin")
	initCmd.Flags().StringVar(&initID, "id", "com.example.demo", "lowercase package ID")
	initCmd.Flags().StringVar(&initName, "name", "Demo App", "display name")
	initCmd.Flags().BoolVar(&initWithBridge, "with-bridge", false, "include /static/bridge.js and UniHub theme-sync boilerplate (for static/plugin)")

	rootCmd.AddCommand(initCmd)
}
