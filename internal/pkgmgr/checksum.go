// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// ChecksumEntry represents a parsed line from checksums.sha256.
type ChecksumEntry struct {
	Algorithm string
	Digest    string
}

var controlSignatureFiles = map[string]bool{
	"checksums.sha256": true,
	"signature.asc":    true,
	"publisher.asc":    true,
	"notarization.asc": true,
}

// ParseChecksums parses UTF-8 LF-delimited sha256sum lines (also supporting "<algo>:<hex>  <path>").
func ParseChecksums(data []byte) (map[string]ChecksumEntry, error) {
	if bytes.ContainsRune(data, '\r') {
		return nil, errors.New("checksums.sha256 must use LF line endings, not CRLF")
	}

	entries := make(map[string]ChecksumEntry)
	lines := strings.Split(string(data), "\n")
	for idx, rawLine := range lines {
		if rawLine == "" {
			continue
		}
		sepIdx := strings.Index(rawLine, "  ")
		if sepIdx <= 0 {
			return nil, fmt.Errorf("checksums.sha256 line %d: expected '<digest>  <path>' format", idx+1)
		}
		digestPart := rawLine[:sepIdx]
		relPath := rawLine[sepIdx+2:]

		if relPath == "" || strings.HasPrefix(relPath, "./") || strings.HasPrefix(relPath, "/") || strings.ContainsRune(relPath, '\\') {
			return nil, fmt.Errorf("checksums.sha256 line %d: invalid relative path %q", idx+1, relPath)
		}
		if _, dup := entries[relPath]; dup {
			return nil, fmt.Errorf("checksums.sha256 line %d: duplicate path %q", idx+1, relPath)
		}

		algo := "sha256"
		hexDigest := digestPart
		if colonIdx := strings.IndexRune(digestPart, ':'); colonIdx > 0 {
			algo = strings.ToLower(digestPart[:colonIdx])
			hexDigest = digestPart[colonIdx+1:]
		}
		if algo != "sha256" {
			return nil, fmt.Errorf("checksums.sha256 line %d: unsupported digest algorithm %q", idx+1, algo)
		}
		if len(hexDigest) != 64 {
			return nil, fmt.Errorf("checksums.sha256 line %d: invalid sha256 hex length for %q", idx+1, relPath)
		}
		entries[relPath] = ChecksumEntry{
			Algorithm: algo,
			Digest:    strings.ToLower(hexDigest),
		}
	}
	if len(entries) == 0 {
		return nil, errors.New("checksums.sha256 is empty")
	}
	return entries, nil
}

// VerifyChecksums1To1 enforces strict 1:1 correspondence between extracted regular files and checksums.sha256.
func VerifyChecksums1To1(checksumData []byte, fileDigests map[string]string) error {
	expected, err := ParseChecksums(checksumData)
	if err != nil {
		return err
	}

	// 1. Every non-signature regular file in the archive must exist in checksums.sha256 and match.
	for relPath, actualHex := range fileDigests {
		if controlSignatureFiles[relPath] {
			continue
		}
		entry, ok := expected[relPath]
		if !ok {
			return fmt.Errorf("integrity check failed: unlisted ghost file %q in archive", relPath)
		}
		if !strings.EqualFold(entry.Digest, actualHex) {
			return fmt.Errorf("integrity check failed: sha256 mismatch for %q", relPath)
		}
	}

	// 2. Every entry in checksums.sha256 must exist in the extracted archive.
	for relPath := range expected {
		if controlSignatureFiles[relPath] {
			return fmt.Errorf("checksums.sha256 must not list %q", relPath)
		}
		if _, ok := fileDigests[relPath]; !ok {
			return fmt.Errorf("integrity check failed: missing file %q listed in checksums.sha256", relPath)
		}
	}

	return nil
}
