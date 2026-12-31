// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"strings"
	"testing"

	"github.com/ProtonMail/gopenpgp/v2/crypto"
)

func TestVerifyPackageTrustOfficialAndRevoked(t *testing.T) {
	key, err := crypto.GenerateKey("SnowdreamTech Release", "release@snowdreamtech.com", "rsa", 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	pubArmored, err := key.GetArmoredPublicKey()
	if err != nil {
		t.Fatalf("armor pub key: %v", err)
	}
	fp := strings.ToUpper(key.GetFingerprint())

	kr, err := crypto.NewKeyRing(key)
	if err != nil {
		t.Fatalf("keyring: %v", err)
	}
	checksums := []byte("deadbeef  manifest.toml\n")
	sig, err := kr.SignDetached(crypto.NewPlainMessage(checksums))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	sigArmored, err := sig.GetArmored()
	if err != nil {
		t.Fatalf("armor sig: %v", err)
	}

	// 1. Official key yields TrustOfficial
	t.Setenv("UNIHUB_PKG_OFFICIAL_KEYS", pubArmored)
	t.Setenv("UNIHUB_PKG_REVOKED_FINGERPRINTS", "")
	pol := TrustPolicy{
		OfficialKeys:           DefaultOfficialKeys(),
		RevokedKeyFingerprints: DefaultRevokedKeyFingerprints(),
	}
	res, err := VerifyPackageTrust(checksums, []byte(sigArmored), nil, pol)
	if err != nil {
		t.Fatalf("expected official verification to succeed, got %v", err)
	}
	if res.TrustLevel != TrustOfficial {
		t.Fatalf("expected TrustOfficial, got %s", res.TrustLevel)
	}

	// 2. Revoked fingerprint rejects even if present in OfficialKeys
	t.Setenv("UNIHUB_PKG_REVOKED_FINGERPRINTS", fp)
	pol.RevokedKeyFingerprints = DefaultRevokedKeyFingerprints()
	res, err = VerifyPackageTrust(checksums, []byte(sigArmored), nil, pol)
	if err == nil {
		t.Fatal("expected error for revoked official key")
	}
	if res.TrustLevel != TrustRevoked {
		t.Fatalf("expected TrustRevoked, got %s", res.TrustLevel)
	}
	if pol.IsInstallAllowed(res.TrustLevel) {
		t.Fatal("revoked package must never be allowed to install")
	}

	// 3. Build-time ldflags variables are also picked up by DefaultOfficialKeys / DefaultRevokedKeyFingerprints
	t.Setenv("UNIHUB_PKG_OFFICIAL_KEYS", "")
	t.Setenv("UNIHUB_PKG_REVOKED_FINGERPRINTS", "")
	oldOff, oldRev := EmbeddedOfficialKeys, EmbeddedRevokedKeyFingerprints
	defer func() {
		EmbeddedOfficialKeys, EmbeddedRevokedKeyFingerprints = oldOff, oldRev
	}()
	EmbeddedOfficialKeys = pubArmored
	EmbeddedRevokedKeyFingerprints = fp
	if got := DefaultOfficialKeys(); len(got) != 1 {
		t.Fatalf("expected 1 embedded official key, got %d", len(got))
	}
	if gotRev := DefaultRevokedKeyFingerprints(); !gotRev[fp] {
		t.Fatalf("expected embedded revoked fingerprint %s to be present", fp)
	}
}
