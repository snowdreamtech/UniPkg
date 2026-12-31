// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/cli/output"
	"github.com/snowdreamtech/unipkg/internal/env"
	"github.com/snowdreamtech/unipkg/internal/errors"
	"github.com/snowdreamtech/unipkg/internal/logger"
	"github.com/snowdreamtech/unipkg/internal/updater"
)

// RootCmd represents the base command structure.
type RootCmd struct{}

var (
	quiet       bool
	silent      bool
	verbose     bool
	jsonOutput  bool
	cdDir       string
	yes         bool
	showVersion bool
)

func getOutputFormat() output.OutputFormat {
	if jsonOutput {
		return output.FormatJSON
	}
	return output.FormatHuman
}

var rootCmd = &cobra.Command{
	Use:   "unipkg",
	Short: "Official CLI tool for scaffolding, building, signing, and verifying .uni packages for UniHub",
	Long:  `UniPkg (unipkg) is the official CLI toolchain for scaffolding, building, signing, inspecting, and verifying .uni packages for the UniHub ecosystem.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Change directory if --cd is provided
		if cdDir != "" {
			if err := os.Chdir(cdDir); err != nil {
				return errors.NewSystemError(fmt.Sprintf("failed to change directory to %s", cdDir), err)
			}
		}

		// Initialize the global logger before any command runs.
		// If --verbose is set, treat it as debug logging
		logger.Init(verbose, quiet, silent, jsonOutput)
		env.Quiet = quiet
		env.Silent = silent

		// Asynchronously check for a newer version (non-blocking).
		updater.CheckUpdateAsync(env.GitTag)
		return nil
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		// Prompt if a newer version is available (once per day, TTY only).
		updater.PromptIfAvailable(env.GitTag, cmd.Name())
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if showVersion {
			runVersion(cmd, args)
			return nil
		}
		return cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cdDir, "cd", "C", "", "change directory before running command")
	rootCmd.PersistentFlags().BoolVarP(&jsonOutput, "json", "j", false, "enable JSON output format")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "enable quiet mode (minimal output)")
	rootCmd.PersistentFlags().BoolVar(&silent, "silent", false, "suppress all task output and non-error messages")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "V", false, "enable verbose output (debug logging)")
	rootCmd.Flags().BoolVarP(&showVersion, "version", "v", false, "display version information")
	rootCmd.PersistentFlags().BoolVarP(&yes, "yes", "y", false, "answer yes to all confirmation prompts")
	rootCmd.PersistentFlags().Bool("help", false, "help for this command")

	// Set DisableFlagsInUseLine to match typical Cobra help output
	rootCmd.DisableFlagsInUseLine = true
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(errors.ExitCode(err))
	}
}
