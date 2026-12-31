// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"os"
	"strings"
)

// InspectPackage validates a .uni package in a temporary staging directory and returns its metadata and trust status.
func InspectPackage(uniPath string, policy TrustPolicy) (*InspectResult, error) {
	tmpStage, err := os.MkdirTemp("", "unipkg-inspect-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpStage)

	pkg, err := ExtractSafe(uniPath, tmpStage, ArchiveLimits{})
	if err != nil {
		return nil, err
	}
	if err := VerifyChecksums1To1(pkg.ChecksumsRaw, pkg.FileDigests); err != nil {
		return nil, err
	}

	trust, trustErr := VerifyPackageTrustWithNotarization(pkg.ChecksumsRaw, pkg.SignatureRaw, pkg.PublisherRaw, pkg.NotarizationRaw, policy)
	if trustErr != nil && trust == nil {
		return nil, trustErr
	}

	warnings := append([]string(nil), trust.Warnings...)
	if trustErr != nil {
		warnings = append(warnings, trustErr.Error())
	}

	result := &InspectResult{
		SpecVersion:             pkg.Manifest.SpecVersion,
		ID:                      pkg.Manifest.Metadata.ID,
		Name:                    pkg.Manifest.Metadata.Name,
		Version:                 pkg.Manifest.Metadata.Version,
		Type:                    string(pkg.Manifest.Metadata.Type),
		RuntimeType:             string(pkg.Manifest.Runtime.Type),
		Platforms:               append([]string(nil), pkg.Manifest.Runtime.Platforms...),
		CompressedSize:          pkg.CompressedSize,
		UncompressedSize:        pkg.UncompressedSize,
		FileCount:               pkg.FileCount,
		TrustLevel:              trust.TrustLevel,
		PublisherIdentity:       trust.PublisherIdentity,
		PublisherFingerprint:    trust.PublisherFingerprint,
		HasEmbeddedPublisherKey: len(pkg.PublisherRaw) > 0,
		Permissions:             pkg.Manifest.Permissions,
		InstallAction:           ActionInstall,
		Warnings:                warnings,
		ReadmeExcerpt:           strings.TrimSpace(string(pkg.ReadmeRaw)),
		ChangelogExcerpt:        strings.TrimSpace(string(pkg.ChangelogRaw)),
		Manifest:                pkg.Manifest,
	}

	switch trust.TrustLevel {
	case TrustRevoked:
		result.InstallAction = ActionBlockedRevoked
	case TrustUntrusted, TrustInvalid:
		if !policy.AllowUntrustedPackages && !policy.DeveloperMode {
			result.InstallAction = ActionBlockedUntrusted
		}
	}

	return result, nil
}
