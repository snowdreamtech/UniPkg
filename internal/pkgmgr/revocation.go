// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ProtonMail/gopenpgp/v2/crypto"
)

// RevokedFeedEntry represents one revoked GPG fingerprint or package ID in a signed feed.
type RevokedFeedEntry struct {
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

// RevokedKeyMigration represents an officially endorsed publisher key rotation for a package.
type RevokedKeyMigration struct {
	PackageID      string `json:"package_id"`
	OldFingerprint string `json:"old_fingerprint"`
	NewFingerprint string `json:"new_fingerprint"`
	Reason         string `json:"reason"`
}

// RevocationFeed is the signed JSON payload distributed by UniHub security advisories.
type RevocationFeed struct {
	Version         string                `json:"version"`
	UpdatedAt       string                `json:"updated_at"`
	RevokedKeys     []RevokedFeedEntry    `json:"revoked_keys"`
	RevokedPackages []RevokedFeedEntry    `json:"revoked_packages"`
	KeyMigrations   []RevokedKeyMigration `json:"key_migrations,omitempty"`
}

// VerifyRevocationFeedSignature verifies a detached PGP signature over revocations.json against OfficialKeys.
func VerifyRevocationFeedSignature(feedRaw, sigRaw []byte, officialKeys []string) (*RevocationFeed, error) {
	if len(officialKeys) == 0 {
		return nil, fmt.Errorf("no official public keys configured to verify revocation feed")
	}
	sig, err := crypto.NewPGPSignatureFromArmored(string(sigRaw))
	if err != nil {
		return nil, fmt.Errorf("invalid revocation feed signature: %w", err)
	}
	msg := crypto.NewPlainMessage(feedRaw)
	_, _, matched, revoked := matchKeyList(officialKeys, msg, sig, time.Now().Unix(), nil)
	if !matched || revoked {
		return nil, fmt.Errorf("revocation feed signature is not trusted by official keys")
	}
	var feed RevocationFeed
	if err := json.Unmarshal(feedRaw, &feed); err != nil {
		return nil, fmt.Errorf("decode revocation feed: %w", err)
	}
	return &feed, nil
}

// FetchAndVerifyRevocationFeed downloads revocations.json and revocations.json.asc and verifies the signature.
func FetchAndVerifyRevocationFeed(ctx context.Context, client *http.Client, feedURL string, officialKeys []string) (*RevocationFeed, error) {
	trimmedURL := strings.TrimSpace(feedURL)
	if trimmedURL == "" {
		return nil, fmt.Errorf("revocation feed URL is required")
	}
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	feedRaw, err := fetchLimitedBytes(ctx, client, trimmedURL, 2<<20)
	if err != nil {
		return nil, fmt.Errorf("fetch revocation feed: %w", err)
	}
	sigRaw, err := fetchLimitedBytes(ctx, client, trimmedURL+".asc", 256<<10)
	if err != nil {
		return nil, fmt.Errorf("fetch revocation feed signature: %w", err)
	}
	return VerifyRevocationFeedSignature(feedRaw, sigRaw, officialKeys)
}

func fetchLimitedBytes(ctx context.Context, client *http.Client, targetURL string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req) // #nosec G107 -- caller provides configured official advisory URL
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}
