// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

var (
	idRegex        = regexp.MustCompile(`^[a-zA-Z0-9_\-\.]+$`)
	uniIDRegex     = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,63}$`)
	semverRegex    = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)
	specVerRegex   = regexp.MustCompile(`^(\d+)\.(\d+)(?:\.(\d+))?$`)
	runtimeMainRe  = regexp.MustCompile(`^bin/[a-zA-Z0-9._-]+$`)
	permKeyRegex   = regexp.MustCompile(`^[a-z][a-z0-9_]*:[a-z][a-z0-9_]*$`)
	placeholderRe  = regexp.MustCompile(`\{\{([A-Z0-9_]+)\}\}`)
	validGOOSArchs = map[string]bool{
		"linux/amd64":   true,
		"linux/arm64":   true,
		"linux/riscv64": true,
		"linux/386":     true,
		"linux/arm":     true,
		"darwin/amd64":  true,
		"darwin/arm64":  true,
		"windows/amd64": true,
		"windows/arm64": true,
	}
	standardCategories = map[string]bool{
		"system":    true,
		"utilities": true,
		"developer": true,
		"ai":        true,
		"media":     true,
		"games":     true,
		"business":  true,
	}
)

// ExtensionType represents whether the extension is an independent App or host-bound Plugin.
type ExtensionType string

const (
	TypeApp    ExtensionType = "app"
	TypePlugin ExtensionType = "plugin"
)

// PermissionRisk classifies the risk level of a standard .uni permission.
type PermissionRisk string

const (
	RiskNormal    PermissionRisk = "normal"
	RiskSensitive PermissionRisk = "sensitive"
	RiskDangerous PermissionRisk = "dangerous"
)

// PermissionDef describes a registered .uni sandbox permission.
type PermissionDef struct {
	Key  string
	Risk PermissionRisk
}

// StandardPermissions is the canonical v1.0 .uni permission registry.
var StandardPermissions = map[string]PermissionDef{
	"vfs:read":         {Key: "vfs:read", Risk: RiskSensitive},
	"vfs:write":        {Key: "vfs:write", Risk: RiskDangerous},
	"network:internet": {Key: "network:internet", Risk: RiskSensitive},
	"network:lan":      {Key: "network:lan", Risk: RiskDangerous},
	"network:expose":   {Key: "network:expose", Risk: RiskDangerous},
	"notify:send":      {Key: "notify:send", Risk: RiskNormal},
	"clipboard:read":   {Key: "clipboard:read", Risk: RiskSensitive},
	"clipboard:write":  {Key: "clipboard:write", Risk: RiskNormal},
	"app:launch":       {Key: "app:launch", Risk: RiskNormal},
	"system:telemetry": {Key: "system:telemetry", Risk: RiskSensitive},
	"container:manage": {Key: "container:manage", Risk: RiskDangerous},
	"cron:manage":      {Key: "cron:manage", Risk: RiskDangerous},
}

// LocalizedMetadata stores locale-specific display name and description.
type LocalizedMetadata struct {
	Name        string `toml:"name" json:"name,omitempty"`
	Description string `toml:"description" json:"description,omitempty"`
}

// Metadata contains primary identity and discovery attributes for an extension.
type Metadata struct {
	ID                string                       `toml:"id"`
	Type              ExtensionType                `toml:"type"`
	Name              string                       `toml:"name"`
	Version           string                       `toml:"version"`
	Description       string                       `toml:"description"`
	Author            string                       `toml:"author"`
	License           string                       `toml:"license"`
	Homepage          string                       `toml:"homepage"`
	Icon              string                       `toml:"icon,omitempty"`
	Category          string                       `toml:"category,omitempty"`
	Subcategory       string                       `toml:"subcategory,omitempty"`
	Keywords          []string                     `toml:"keywords,omitempty" json:"keywords,omitempty"`
	MinUpgradeVersion string                       `toml:"min_upgrade_version,omitempty" json:"min_upgrade_version,omitempty"`
	I18n              map[string]LocalizedMetadata `toml:"i18n,omitempty" json:"i18n,omitempty"`
}

// Host defines the host App binding for a Plugin extension.
type Host struct {
	App        string   `toml:"app"`
	MinVersion string   `toml:"min_version"`
	MaxVersion string   `toml:"max_version,omitempty" json:"max_version,omitempty"`
	Slots      []string `toml:"slots,omitempty" json:"slots,omitempty"`
}

// Engines defines engine compatibility requirements.
type Engines struct {
	UniHub string `toml:"unihub"`
}

// Database defines database sandbox requirements (for Apps only).
type Database struct {
	Mode   string   `toml:"mode"`
	Tables []string `toml:"tables"`
}

// Network defines coarse-grained network intent declarations (legacy v4.0 manifests only).
type Network struct {
	Internet bool `toml:"internet"`
}

// Permissions specifies granted capabilities.
type Permissions struct {
	Required []string       `toml:"required"`
	Optional []string       `toml:"optional,omitempty" json:"optional,omitempty"`
	Reasons  map[string]any `toml:"reasons,omitempty" json:"reasons,omitempty"`
}

// ReasonFor resolves a localized permission reason with <lang>-<REGION> -> <lang> -> default fallback.
func (p *Permissions) ReasonFor(perm, locale string) string {
	if len(p.Reasons) == 0 {
		return ""
	}
	if i18nRaw, ok := p.Reasons["i18n"]; ok {
		if i18nMap, ok := i18nRaw.(map[string]any); ok {
			candidates := localeCandidates(locale)
			for _, loc := range candidates {
				if locMapRaw, ok := i18nMap[loc]; ok {
					if locMap, ok := locMapRaw.(map[string]any); ok {
						if v, ok := locMap[perm].(string); ok && v != "" {
							return v
						}
					}
				}
			}
		}
	}
	if v, ok := p.Reasons[perm].(string); ok {
		return v
	}
	return ""
}

func localeCandidates(locale string) []string {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		return nil
	}
	if idx := strings.IndexAny(locale, "-_"); idx > 0 {
		return []string{locale, locale[:idx]}
	}
	return []string{locale}
}

// Associations declares which file types, MIME types, protocols, or directories an App can handle.
type Associations struct {
	MimeTypes        []string `toml:"mime_types" json:"mime_types,omitempty"`
	Extensions       []string `toml:"extensions" json:"extensions,omitempty"`
	AcceptsDirectory bool     `toml:"accepts_directory" json:"accepts_directory,omitempty"`
	Priority         int      `toml:"priority" json:"priority,omitempty"`
	Protocols        []string `toml:"protocols,omitempty" json:"protocols,omitempty"`
}

// LifecycleMode defines how an App's runtime and UI behave across Desktop, Server, and Mobile hosts.
type LifecycleMode string

const (
	LifecycleForeground LifecycleMode = "foreground"
	LifecycleBackground LifecycleMode = "background"
	LifecycleService    LifecycleMode = "service"
)

// CloseAction defines what happens when the user closes the App's UI window/view.
type CloseAction string

const (
	CloseDestroy CloseAction = "destroy"
	CloseHide    CloseAction = "hide"
	ClosePrompt  CloseAction = "prompt"
)

// Lifecycle declares an App's cross-platform lifecycle and background execution policy.
type Lifecycle struct {
	Mode           LifecycleMode `toml:"mode" json:"mode,omitempty"`
	CloseAction    CloseAction   `toml:"close_action" json:"close_action,omitempty"`
	Autostart      bool          `toml:"autostart" json:"autostart,omitempty"`
	KeepAliveUI    bool          `toml:"keep_alive_ui" json:"keep_alive_ui,omitempty"`
	SingleInstance *bool         `toml:"single_instance,omitempty" json:"single_instance,omitempty"`
}

// RuntimeType defines the execution mode of a .uni package.
type RuntimeType string

const (
	RuntimeProcess   RuntimeType = "process"
	RuntimeStatic    RuntimeType = "static"
	RuntimeContainer RuntimeType = "container"
)

// RuntimeResources defines optional resource hints for container runtimes.
type RuntimeResources struct {
	MemoryMB int     `toml:"memory_mb,omitempty" json:"memory_mb,omitempty"`
	CPUs     float64 `toml:"cpus,omitempty" json:"cpus,omitempty"`
}

// RuntimeConfig declares how an extension package is executed and health-checked.
type RuntimeConfig struct {
	Type              RuntimeType       `toml:"type" json:"type,omitempty"`
	Platforms         []string          `toml:"platforms" json:"platforms,omitempty"`
	Main              string            `toml:"main" json:"main,omitempty"`
	Args              []string          `toml:"args" json:"args,omitempty"`
	PortEnv           string            `toml:"port_env" json:"port_env,omitempty"`
	DataDirEnv        string            `toml:"data_dir_env" json:"data_dir_env,omitempty"`
	Service           string            `toml:"service,omitempty" json:"service,omitempty"`
	Port              int               `toml:"port,omitempty" json:"port,omitempty"`
	StripPrefix       bool              `toml:"strip_prefix,omitempty" json:"strip_prefix,omitempty"`
	HealthPath        string            `toml:"health_path" json:"health_path,omitempty"`
	StartupTimeoutSec int               `toml:"startup_timeout_sec" json:"startup_timeout_sec,omitempty"`
	StopTimeoutSec    int               `toml:"stop_timeout_sec" json:"stop_timeout_sec,omitempty"`
	Env               map[string]string `toml:"env,omitempty" json:"env,omitempty"`
	Resources         *RuntimeResources `toml:"resources,omitempty" json:"resources,omitempty"`
}

// LicensingMode defines commercial licensing verification modes.
type LicensingMode string

const (
	LicensingNone    LicensingMode = "none"
	LicensingOffline LicensingMode = "offline"
	LicensingHybrid  LicensingMode = "hybrid"
	LicensingOnline  LicensingMode = "online"
)

// Licensing declares optional commercial license requirements.
type Licensing struct {
	Mode      LicensingMode `toml:"mode,omitempty" json:"mode,omitempty"`
	GraceDays int           `toml:"grace_days,omitempty" json:"grace_days,omitempty"`
}

// WindowConfig declares optional WebOS desktop window size hints.
type WindowConfig struct {
	DefaultWidth  int   `toml:"default_width,omitempty" json:"default_width,omitempty"`
	DefaultHeight int   `toml:"default_height,omitempty" json:"default_height,omitempty"`
	Resizable     *bool `toml:"resizable,omitempty" json:"resizable,omitempty"`
	Maximized     bool  `toml:"maximized,omitempty" json:"maximized,omitempty"`
}

// LocalizedConfigItem stores localized label/description for a configuration field.
type LocalizedConfigItem struct {
	Label       string `toml:"label,omitempty" json:"label,omitempty"`
	Description string `toml:"description,omitempty" json:"description,omitempty"`
}

// ConfigItem defines an individual post-install configuration property.
type ConfigItem struct {
	Type            string                         `toml:"type"`
	Label           string                         `toml:"label,omitempty" json:"label,omitempty"`
	Default         interface{}                    `toml:"default"`
	Description     string                         `toml:"description"`
	Options         []interface{}                  `toml:"options,omitempty" json:"options,omitempty"`
	Secret          bool                           `toml:"secret,omitempty" json:"secret,omitempty"`
	Min             *float64                       `toml:"min,omitempty" json:"min,omitempty"`
	Max             *float64                       `toml:"max,omitempty" json:"max,omitempty"`
	Pattern         string                         `toml:"pattern,omitempty" json:"pattern,omitempty"`
	Order           int                            `toml:"order,omitempty" json:"order,omitempty"`
	Group           string                         `toml:"group,omitempty" json:"group,omitempty"`
	RestartRequired *bool                          `toml:"restart_required,omitempty" json:"restart_required,omitempty"`
	Env             string                         `toml:"env,omitempty" json:"env,omitempty"`
	I18n            map[string]LocalizedConfigItem `toml:"i18n,omitempty" json:"i18n,omitempty"`
}

// Manifest represents the complete extension manifest schema (legacy v4.0 + .uni v1.0).
type Manifest struct {
	SpecVersion   string                `toml:"spec_version" json:"spec_version,omitempty"`
	Metadata      Metadata              `toml:"metadata"`
	Host          Host                  `toml:"host"`
	Engines       Engines               `toml:"engines"`
	Database      Database              `toml:"database"`
	Network       Network               `toml:"network"`
	Permissions   Permissions           `toml:"permissions"`
	Associations  Associations          `toml:"associations"`
	Lifecycle     Lifecycle             `toml:"lifecycle"`
	Runtime       RuntimeConfig         `toml:"runtime" json:"runtime,omitempty"`
	Licensing     Licensing             `toml:"licensing,omitempty" json:"licensing,omitempty"`
	Window        *WindowConfig         `toml:"window,omitempty" json:"window,omitempty"`
	Configuration map[string]ConfigItem `toml:"configuration"`
}

// Parse decodes a TOML byte slice into a Manifest and validates it.
func Parse(data []byte) (*Manifest, error) {
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		return nil, errors.New("manifest.toml must be UTF-8 without BOM")
	}

	var m Manifest
	if err := toml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("failed to decode manifest TOML: %w", err)
	}

	if strings.TrimSpace(m.SpecVersion) != "" {
		var probe struct {
			Network map[string]any `toml:"network"`
		}
		if err := toml.Unmarshal(data, &probe); err == nil && probe.Network != nil {
			return nil, errors.New("invalid manifest: [network] section is removed in .uni v1.0; use [permissions].required instead")
		}
	}

	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("invalid manifest: %w", err)
	}

	return &m, nil
}

// ParseFile reads a TOML manifest file from disk and validates it.
func ParseFile(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest file: %w", err)
	}
	return Parse(data)
}

// IsUniPackage returns true when the manifest declares spec_version (.uni v1.0+ format).
func (m *Manifest) IsUniPackage() bool {
	return strings.TrimSpace(m.SpecVersion) != ""
}

// Validate verifies structural constraints, ID format, permissions, runtime, and App/Plugin invariants.
func (m *Manifest) Validate() error {
	isUniPkg := m.IsUniPackage()
	if isUniPkg {
		matches := specVerRegex.FindStringSubmatch(strings.TrimSpace(m.SpecVersion))
		if len(matches) == 0 || matches[1] != "1" {
			return fmt.Errorf("unsupported spec_version %q (please upgrade UniHub)", m.SpecVersion)
		}
	}

	if err := m.validateMetadata(isUniPkg); err != nil {
		return err
	}
	if err := m.validateTypeAndLifecycle(isUniPkg); err != nil {
		return err
	}
	if isUniPkg || m.Runtime.Type != "" || m.Runtime.Main != "" || len(m.Runtime.Platforms) > 0 {
		if err := m.validateRuntime(isUniPkg); err != nil {
			return err
		}
	}
	if isUniPkg {
		if err := m.validateUniExtensions(); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manifest) validateMetadata(isUniPkg bool) error {
	if strings.TrimSpace(m.Metadata.ID) == "" {
		return errors.New("metadata.id is required")
	}
	if isUniPkg {
		if !uniIDRegex.MatchString(m.Metadata.ID) {
			return fmt.Errorf("metadata.id '%s' must be lowercase (matching ^[a-z0-9][a-z0-9._-]{1,63}$)", m.Metadata.ID)
		}
	} else if !idRegex.MatchString(m.Metadata.ID) {
		return fmt.Errorf("metadata.id '%s' contains invalid characters (allowed: alphanumeric, '.', '-', '_')", m.Metadata.ID)
	}
	if strings.TrimSpace(m.Metadata.Name) == "" {
		return errors.New("metadata.name is required")
	}
	if strings.TrimSpace(m.Metadata.Version) == "" {
		return errors.New("metadata.version is required")
	}
	if isUniPkg && !semverRegex.MatchString(m.Metadata.Version) {
		return fmt.Errorf("metadata.version '%s' must be valid SemVer 2.0.0 without 'v' prefix", m.Metadata.Version)
	}
	if isUniPkg && strings.TrimSpace(m.Engines.UniHub) == "" {
		return errors.New("engines.unihub is required")
	}

	if isUniPkg {
		if m.Metadata.Category != "" && !standardCategories[m.Metadata.Category] {
			return fmt.Errorf("metadata.category %q must be one of the 7 standard categories", m.Metadata.Category)
		}
		if len(m.Metadata.Keywords) > 8 {
			return errors.New("metadata.keywords must contain at most 8 items")
		}
		for _, kw := range m.Metadata.Keywords {
			if strings.TrimSpace(kw) == "" {
				return errors.New("metadata.keywords entries must not be empty")
			}
		}
		if m.Metadata.MinUpgradeVersion != "" && !semverRegex.MatchString(m.Metadata.MinUpgradeVersion) {
			return fmt.Errorf("metadata.min_upgrade_version %q must be valid SemVer 2.0.0 without 'v' prefix", m.Metadata.MinUpgradeVersion)
		}
		if hp := strings.TrimSpace(m.Metadata.Homepage); hp != "" {
			if !strings.HasPrefix(hp, "https://") && !strings.HasPrefix(hp, "http://") {
				return fmt.Errorf("metadata.homepage %q must use https:// or http://", m.Metadata.Homepage)
			}
		}
		if ic := strings.TrimSpace(m.Metadata.Icon); ic != "" {
			lowerIcon := strings.ToLower(ic)
			if strings.HasPrefix(lowerIcon, "http://") || strings.HasPrefix(lowerIcon, "https://") ||
				strings.HasPrefix(lowerIcon, "javascript:") || strings.HasPrefix(lowerIcon, "data:") {
				return fmt.Errorf("metadata.icon %q must not be an external URL or data/javascript URI", m.Metadata.Icon)
			}
		}
		return nil
	}
	return nil
}

// DefaultRoute computes the deterministic kernel-assigned route for an extension.
func DefaultRoute(id string, extType ExtensionType, hostApp string) string {
	if strings.HasPrefix(id, "unihub.app.") {
		return "/" + strings.TrimPrefix(id, "unihub.app.")
	}
	if extType == TypePlugin && strings.TrimSpace(hostApp) != "" {
		return "/plugins/" + id
	}
	return "/app/" + id
}

func (m *Manifest) validateTypeAndLifecycle(isUniPkg bool) error {
	switch m.Metadata.Type {
	case TypeApp:
		if strings.TrimSpace(m.Host.App) != "" {
			return errors.New("app manifest must not define host.app")
		}
	case TypePlugin:
		if strings.TrimSpace(m.Host.App) == "" {
			return errors.New("plugin manifest must declare host.app")
		}
		if m.Database.Mode != "" && m.Database.Mode != "none" || len(m.Database.Tables) > 0 {
			return errors.New("plugin manifest must not declare direct database access")
		}
		if isUniPkg && m.Window != nil {
			return errors.New("plugin manifest must not declare [window]")
		}
	default:
		return fmt.Errorf("unknown metadata.type '%s' (expected 'app' or 'plugin')", m.Metadata.Type)
	}

	if m.Lifecycle.Mode != "" {
		switch m.Lifecycle.Mode {
		case LifecycleForeground, LifecycleBackground, LifecycleService:
		default:
			return fmt.Errorf("unknown lifecycle.mode '%s' (expected 'foreground', 'background', or 'service')", m.Lifecycle.Mode)
		}
	}
	if m.Lifecycle.CloseAction != "" {
		switch m.Lifecycle.CloseAction {
		case CloseDestroy, CloseHide, ClosePrompt:
		default:
			return fmt.Errorf("unknown lifecycle.close_action '%s' (expected 'destroy', 'hide', or 'prompt')", m.Lifecycle.CloseAction)
		}
	}
	if isUniPkg && m.Runtime.Type == RuntimeStatic && m.Lifecycle.Mode != "" && m.Lifecycle.Mode != LifecycleForeground {
		return fmt.Errorf("static runtime only supports lifecycle.mode 'foreground', got %q", m.Lifecycle.Mode)
	}
	return nil
}
