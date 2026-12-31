// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ProtonMail/gopenpgp/v2/crypto"
)

// EmbeddedOfficialKeys and EmbeddedRevokedKeyFingerprints can be populated at build time via -ldflags "-X ...".
var (
	EmbeddedOfficialKeys           string
	EmbeddedRevokedKeyFingerprints string
)

// DefaultOfficialKeys returns built-in and environment-configured official SnowdreamTech PGP public keys.
func DefaultOfficialKeys() []string {
	var keys []string
	for _, src := range []string{EmbeddedOfficialKeys, os.Getenv("UNIHUB_PKG_OFFICIAL_KEYS")} {
		if raw := strings.TrimSpace(src); raw != "" {
			for _, part := range strings.Split(raw, "||") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					keys = append(keys, trimmed)
				}
			}
		}
	}
	return keys
}

// DefaultRevokedKeyFingerprints returns the set of revoked PGP key fingerprints (uppercase hex).
func DefaultRevokedKeyFingerprints() map[string]bool {
	revoked := map[string]bool{}
	for _, src := range []string{EmbeddedRevokedKeyFingerprints, os.Getenv("UNIHUB_PKG_REVOKED_FINGERPRINTS")} {
		if raw := strings.TrimSpace(src); raw != "" {
			for _, part := range strings.Split(raw, ",") {
				if fp := strings.ToUpper(strings.TrimSpace(part)); fp != "" {
					revoked[fp] = true
				}
			}
		}
	}
	return revoked
}

// TrustPolicy configures which GPG keys are trusted and whether developer mode allows untrusted packages.
type TrustPolicy struct {
	OfficialKeys           []string // Armored PGP public keys
	TrustedKeys            []string // Admin-imported armored PGP public keys
	RevokedKeyFingerprints map[string]bool
	DeveloperMode          bool
	AllowUntrustedPackages bool
	DeveloperModeExpiresAt time.Time
}

// TrustVerification summarizes the PGP signature verification outcome.
type TrustVerification struct {
	TrustLevel           TrustLevel
	PublisherIdentity    string
	PublisherFingerprint string
	Warnings             []string
}

// TrustedKeyInfo summarizes a parsed armored PGP public key.
type TrustedKeyInfo struct {
	Fingerprint string
	Identity    string
	ArmoredKey  string
}

// ParseArmoredPublicKey parses and validates an ASCII-armored PGP public key.
func ParseArmoredPublicKey(armored string) (*TrustedKeyInfo, error) {
	trimmed := strings.TrimSpace(armored)
	if trimmed == "" {
		return nil, fmt.Errorf("empty GPG public key")
	}
	key, err := crypto.NewKeyFromArmored(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid armored GPG public key: %w", err)
	}
	if key.IsPrivate() {
		return nil, fmt.Errorf("private keys cannot be imported as trusted publisher keys")
	}
	return &TrustedKeyInfo{
		Fingerprint: strings.ToUpper(key.GetFingerprint()),
		Identity:    extractPrimaryUserID(key),
		ArmoredKey:  trimmed,
	}, nil
}

// VerifyPackageTrust verifies signature.asc over checksums.sha256 against official/trusted keys.
func VerifyPackageTrust(checksumsRaw, signatureRaw, publisherRaw []byte, policy TrustPolicy) (*TrustVerification, error) {
	return VerifyPackageTrustWithNotarization(checksumsRaw, signatureRaw, publisherRaw, nil, policy)
}

// VerifyPackageTrustWithNotarization verifies signature.asc and optional notarization.asc over checksums.sha256.
func VerifyPackageTrustWithNotarization(checksumsRaw, signatureRaw, publisherRaw, notarizationRaw []byte, policy TrustPolicy) (*TrustVerification, error) {
	res := &TrustVerification{
		TrustLevel: TrustUntrusted,
	}

	msg := crypto.NewPlainMessage(checksumsRaw)
	now := time.Now().Unix()

	var sig *crypto.PGPSignature
	if len(signatureRaw) > 0 {
		var err error
		sig, err = crypto.NewPGPSignatureFromArmored(string(signatureRaw))
		if err != nil {
			res.TrustLevel = TrustInvalid
			return res, fmt.Errorf("invalid signature.asc format: %w", err)
		}

		// 1. Check against built-in official keys.
		if fp, id, matched, revoked := matchKeyList(policy.OfficialKeys, msg, sig, now, policy.RevokedKeyFingerprints); revoked {
			res.TrustLevel = TrustRevoked
			res.PublisherFingerprint = fp
			res.PublisherIdentity = id
			return res, fmt.Errorf("package signed by revoked official key %s", fp)
		} else if matched {
			res.TrustLevel = TrustOfficial
			res.PublisherFingerprint = fp
			res.PublisherIdentity = id
			return res, nil
		}

		// 2. Check against admin-trusted keys.
		if fp, id, matched, revoked := matchKeyList(policy.TrustedKeys, msg, sig, now, policy.RevokedKeyFingerprints); revoked {
			res.TrustLevel = TrustRevoked
			res.PublisherFingerprint = fp
			res.PublisherIdentity = id
			return res, fmt.Errorf("package signed by revoked trusted key %s", fp)
		} else if matched {
			res.TrustLevel = TrustTrusted
			res.PublisherFingerprint = fp
			res.PublisherIdentity = id
			return res, nil
		}
	}

	// 3. Check optional notarization.asc against official keys (preserving developer identity if present).
	if len(notarizationRaw) > 0 {
		notarSig, err := crypto.NewPGPSignatureFromArmored(string(notarizationRaw))
		if err != nil {
			res.TrustLevel = TrustInvalid
			return res, fmt.Errorf("invalid notarization.asc format: %w", err)
		}
		if nfp, nid, matched, revoked := matchKeyList(policy.OfficialKeys, msg, notarSig, now, policy.RevokedKeyFingerprints); revoked {
			res.TrustLevel = TrustRevoked
			res.PublisherFingerprint = nfp
			res.PublisherIdentity = nid
			return res, fmt.Errorf("package notarized by revoked official key %s", nfp)
		} else if matched {
			if len(publisherRaw) > 0 {
				pubKey, err := crypto.NewKeyFromArmored(string(publisherRaw))
				if err != nil {
					res.TrustLevel = TrustInvalid
					return res, fmt.Errorf("invalid publisher.asc key: %w", err)
				}
				fp := strings.ToUpper(pubKey.GetFingerprint())
				if policy.RevokedKeyFingerprints[fp] {
					res.TrustLevel = TrustRevoked
					res.PublisherFingerprint = fp
					res.PublisherIdentity = extractPrimaryUserID(pubKey)
					return res, fmt.Errorf("publisher key %s is revoked", fp)
				}
				if sig != nil {
					kr, err := crypto.NewKeyRing(pubKey)
					if err != nil || kr.VerifyDetached(msg, sig, now) != nil {
						res.TrustLevel = TrustInvalid
						return res, fmt.Errorf("signature.asc does not match publisher.asc")
					}
				}
				res.PublisherFingerprint = fp
				res.PublisherIdentity = extractPrimaryUserID(pubKey)
			} else {
				res.PublisherFingerprint = nfp
				res.PublisherIdentity = nid
			}
			res.TrustLevel = TrustNotarized
			return res, nil
		}
	}

	if sig == nil {
		return res, nil
	}

	// 4. Optional publisher.asc (never auto-trusted; only verifies self-consistency & displays identity).
	if len(publisherRaw) > 0 {
		pubKey, err := crypto.NewKeyFromArmored(string(publisherRaw))
		if err != nil {
			res.TrustLevel = TrustInvalid
			return res, fmt.Errorf("invalid publisher.asc key: %w", err)
		}
		fp := strings.ToUpper(pubKey.GetFingerprint())
		if policy.RevokedKeyFingerprints[fp] {
			res.TrustLevel = TrustRevoked
			res.PublisherFingerprint = fp
			return res, fmt.Errorf("publisher key %s is revoked", fp)
		}
		kr, err := crypto.NewKeyRing(pubKey)
		if err == nil {
			if err := kr.VerifyDetached(msg, sig, now); err == nil {
				res.PublisherFingerprint = fp
				res.PublisherIdentity = extractPrimaryUserID(pubKey)
				res.Warnings = append(res.Warnings, "signed by an untrusted publisher key")
				return res, nil
			}
		}
		res.TrustLevel = TrustInvalid
		return res, fmt.Errorf("signature.asc does not match publisher.asc")
	}

	res.Warnings = append(res.Warnings, "signature.asc could not be verified against any trusted key")
	return res, nil
}

// IsInstallAllowed checks whether TrustLevel is permitted under current TrustPolicy.
func (p TrustPolicy) IsInstallAllowed(level TrustLevel) bool {
	switch level {
	case TrustOfficial, TrustNotarized, TrustTrusted:
		return true
	case TrustUntrusted:
		if !p.DeveloperMode || !p.AllowUntrustedPackages {
			return false
		}
		if !p.DeveloperModeExpiresAt.IsZero() && time.Now().After(p.DeveloperModeExpiresAt) {
			return false
		}
		return true
	default:
		return false
	}
}

func matchKeyList(armoredKeys []string, msg *crypto.PlainMessage, sig *crypto.PGPSignature, verifyTime int64, revoked map[string]bool) (fp, identity string, matched, isRevoked bool) {
	for _, armored := range armoredKeys {
		key, err := crypto.NewKeyFromArmored(armored)
		if err != nil {
			continue
		}
		keyFP := strings.ToUpper(key.GetFingerprint())
		kr, err := crypto.NewKeyRing(key)
		if err != nil {
			continue
		}
		if err := kr.VerifyDetached(msg, sig, verifyTime); err == nil {
			if revoked[keyFP] {
				return keyFP, extractPrimaryUserID(key), false, true
			}
			return keyFP, extractPrimaryUserID(key), true, false
		}
	}
	return "", "", false, false
}

func extractPrimaryUserID(key *crypto.Key) string {
	entity := key.GetEntity()
	if entity == nil {
		return ""
	}
	for id := range entity.Identities {
		return id
	}
	return ""
}
