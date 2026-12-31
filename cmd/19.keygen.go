// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/snowdreamtech/unipkg/internal/pkgmgr"
)

var (
	keygenName       string
	keygenEmail      string
	keygenAlgo       string
	keygenBits       int
	keygenOutDir     string
	keygenPassphrase string
)

var keygenCmd = &cobra.Command{
	Use:   "keygen",
	Short: "Generate a cross-platform PGP keypair for signing .uni packages",
	RunE: func(cmd *cobra.Command, args []string) error {
		pubArmored, privArmored, fingerprint, err := pkgmgr.GenerateKeypair(
			keygenName, keygenEmail, keygenAlgo, keygenBits, keygenPassphrase,
		)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(keygenOutDir, 0o750); err != nil {
			return err
		}
		pubPath := filepath.Join(keygenOutDir, "publisher.pub.asc")
		privPath := filepath.Join(keygenOutDir, "publisher.key.asc")
		if err := os.WriteFile(pubPath, []byte(pubArmored+"\n"), 0o644); err != nil { // #nosec G306 -- public key is intentionally readable
			return err
		}
		if err := os.WriteFile(privPath, []byte(privArmored+"\n"), 0o600); err != nil {
			return err
		}
		fmt.Printf("Generated %s PGP keypair (fingerprint=%s):\n  public:  %s\n  private: %s\n",
			keygenAlgo, fingerprint, pubPath, privPath)
		return nil
	},
}

func init() {
	keygenCmd.Flags().StringVar(&keygenName, "name", "UniHub Publisher", "publisher name")
	keygenCmd.Flags().StringVar(&keygenEmail, "email", "publisher@example.com", "publisher email")
	keygenCmd.Flags().StringVar(&keygenAlgo, "algo", "ed25519", "key algorithm: ed25519 or rsa")
	keygenCmd.Flags().IntVar(&keygenBits, "bits", 2048, "RSA key size in bits (used when --algo=rsa)")
	keygenCmd.Flags().StringVar(&keygenOutDir, "out-dir", ".", "output directory for publisher.pub.asc and publisher.key.asc")
	keygenCmd.Flags().StringVar(&keygenPassphrase, "passphrase", "", "optional passphrase to lock private key")

	rootCmd.AddCommand(keygenCmd)
}
