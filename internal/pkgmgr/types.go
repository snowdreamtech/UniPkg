// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"time"

	"github.com/snowdreamtech/unipkg/pkg/manifest"
)

const (
	// Archive & metadata hard limits (bytes / counts).
	MaxPackageUploadBytes int64 = 512 << 20 // 512 MiB
	MaxSingleFileBytes    int64 = 512 << 20 // 512 MiB
	MaxUncompressedBytes  int64 = 2 << 30   // 2 GiB
	MaxFileCount          int   = 20000

	MaxManifestBytes     int64 = 256 << 10 // 256 KiB
	MaxSignatureBytes    int64 = 64 << 10  // 64 KiB
	MaxPublisherBytes    int64 = 64 << 10  // 64 KiB
	MaxNotarizationBytes int64 = 64 << 10  // 64 KiB
	MaxIconSVGBytes      int64 = 256 << 10 // 256 KiB
	MaxIconPNGBytes      int64 = 1 << 20   // 1 MiB
	MaxDocBytes          int64 = 512 << 10 // 512 KiB
	MaxChecksumsBytes    int64 = 4 << 20   // 4 MiB

	DiskSafetyBufferBytes int64 = 512 << 20 // 512 MiB
)

// TrustLevel represents the cryptographic verification status of a .uni package.
type TrustLevel string

const (
	TrustOfficial  TrustLevel = "official"
	TrustNotarized TrustLevel = "notarized"
	TrustTrusted   TrustLevel = "trusted"
	TrustUntrusted TrustLevel = "untrusted"
	TrustRevoked   TrustLevel = "revoked"
	TrustInvalid   TrustLevel = "invalid"
)

// InstallAction describes what an installation would do relative to an existing installation.
type InstallAction string

const (
	ActionInstall                  InstallAction = "install"
	ActionUpgrade                  InstallAction = "upgrade"
	ActionReinstall                InstallAction = "reinstall"
	ActionBlockedDowngrade         InstallAction = "blocked_downgrade"
	ActionBlockedPublisherMismatch InstallAction = "blocked_publisher_mismatch"
	ActionBlockedMinUpgradeVersion InstallAction = "blocked_min_upgrade_version"
	ActionBlockedUntrusted         InstallAction = "blocked_untrusted"
	ActionBlockedRevoked           InstallAction = "blocked_revoked"
	ActionBlockedUnsupportedArch   InstallAction = "blocked_unsupported_arch"
	ActionBlockedMissingHost       InstallAction = "blocked_missing_host"
)

// InspectResult summarizes a .uni package's header, permissions, and trust status.
type InspectResult struct {
	SpecVersion             string               `json:"spec_version"`
	ID                      string               `json:"id"`
	Name                    string               `json:"name"`
	Version                 string               `json:"version"`
	Type                    string               `json:"type"`
	RuntimeType             string               `json:"runtime_type"`
	Platforms               []string             `json:"platforms,omitempty"`
	CompressedSize          int64                `json:"compressed_size"`
	UncompressedSize        int64                `json:"uncompressed_size"`
	FileCount               int                  `json:"file_count"`
	TrustLevel              TrustLevel           `json:"trust_level"`
	PublisherIdentity       string               `json:"publisher_identity,omitempty"`
	PublisherFingerprint    string               `json:"publisher_fingerprint,omitempty"`
	HasEmbeddedPublisherKey bool                 `json:"has_embedded_publisher_key,omitempty"`
	Permissions             manifest.Permissions `json:"permissions"`
	NewPermissions          []string             `json:"new_permissions,omitempty"`
	InstalledVersion        string               `json:"installed_version,omitempty"`
	InstalledFingerprint    string               `json:"installed_fingerprint,omitempty"`
	InstallAction           InstallAction        `json:"install_action"`
	Warnings                []string             `json:"warnings,omitempty"`
	ReadmeExcerpt           string               `json:"readme_excerpt,omitempty"`
	ChangelogExcerpt        string               `json:"changelog_excerpt,omitempty"`
	Manifest                *manifest.Manifest   `json:"manifest,omitempty"`
}

// InstallStage represents the asynchronous installation state machine stage.
type InstallStage string

const (
	StageQueued      InstallStage = "queued"
	StageDownloading InstallStage = "downloading"
	StageVerifying   InstallStage = "verifying"
	StageExtracting  InstallStage = "extracting"
	StageActivating  InstallStage = "activating"
	StageReady       InstallStage = "ready"
	StageFailed      InstallStage = "failed"
)

// InstallOptions configures optional installation overrides such as admin-confirmed key migration.
type InstallOptions struct {
	AllowPublisherMigration bool
	TrustEmbeddedPublisher  bool
}

// InstallTask tracks the live progress of an async install/upgrade job.
type InstallTask struct {
	TaskID      string       `json:"task_id"`
	ExtensionID string       `json:"extension_id,omitempty"`
	Version     string       `json:"version,omitempty"`
	Stage       InstallStage `json:"stage"`
	Progress    int          `json:"progress"` // 0..100
	Message     string       `json:"message,omitempty"`
	Error       string       `json:"error,omitempty"`
	StartedAt   time.Time    `json:"started_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}
