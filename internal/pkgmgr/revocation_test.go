// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"testing"

	"github.com/ProtonMail/gopenpgp/v2/crypto"
)

func TestVerifyRevocationFeedSignature(t *testing.T) {
	key, err := crypto.GenerateKey("UniHub Security", "security@snowdreamtech.com", "rsa", 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	pubArmored, _ := key.GetArmoredPublicKey()
	kr, _ := crypto.NewKeyRing(key)

	feedJSON := []byte(`{"version":"1","updated_at":"2026-12-28T00:00:00Z","revoked_keys":[{"value":"AABBCCDD","reason":"leaked"}],"revoked_packages":[{"value":"com.evil.app","reason":"malware"}]}`)
	sig, err := kr.SignDetached(crypto.NewPlainMessage(feedJSON))
	if err != nil {
		t.Fatalf("sign feed: %v", err)
	}
	sigArmored, _ := sig.GetArmored()

	feed, err := VerifyRevocationFeedSignature(feedJSON, []byte(sigArmored), []string{pubArmored})
	if err != nil {
		t.Fatalf("expected valid feed signature, got %v", err)
	}
	if len(feed.RevokedKeys) != 1 || len(feed.RevokedPackages) != 1 {
		t.Fatalf("unexpected feed entries: %+v", feed)
	}

	// Tampered payload must be rejected
	tampered := []byte(`{"version":"1","revoked_keys":[],"revoked_packages":[]}`)
	if _, err := VerifyRevocationFeedSignature(tampered, []byte(sigArmored), []string{pubArmored}); err == nil {
		t.Fatal("expected tampered feed to be rejected")
	}
}
