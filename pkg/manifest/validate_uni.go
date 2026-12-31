// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package manifest

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	allowedArgsPlaceholders = map[string]bool{
		"PORT":      true,
		"DATA_DIR":  true,
		"EXT_DIR":   true,
		"EXT_ID":    true,
		"BASE_PATH": true,
	}
	allowedRandomPlaceholders = map[string]bool{
		"{{RANDOM_HEX_32}}":    true,
		"{{RANDOM_BASE64_32}}": true,
		"{{RANDOM_UUID}}":      true,
	}
	reservedEnvKeys = map[string]bool{
		"PORT":        true,
		"PATH":        true,
		"LD_PRELOAD":  true,
		"HTTP_PROXY":  true,
		"HTTPS_PROXY": true,
		"ALL_PROXY":   true,
		"NO_PROXY":    true,
	}
	reservedProtocols = map[string]bool{
		"http":       true,
		"https":      true,
		"ws":         true,
		"wss":        true,
		"file":       true,
		"javascript": true,
		"data":       true,
		"blob":       true,
		"unihub":     true,
	}
	sensitiveEnvTokens = []string{
		"SECRET",
		"PASSWORD",
		"PASSWD",
		"TOKEN",
		"API_KEY",
		"PRIVATE_KEY",
	}
)

// IsReservedEnvKey reports whether envKey is controlled by the kernel or OS loader and cannot be overridden.
func IsReservedEnvKey(envKey string) bool {
	upper := strings.ToUpper(strings.TrimSpace(envKey))
	if reservedEnvKeys[upper] {
		return true
	}
	return strings.HasPrefix(upper, "UNIHUB_") || strings.HasPrefix(upper, "DYLD_") || strings.HasPrefix(upper, "LD_")
}

// IsSensitiveEnvKey reports whether envKey appears to hold a secret/credential.
func IsSensitiveEnvKey(envKey string) bool {
	upper := strings.ToUpper(strings.TrimSpace(envKey))
	for _, tok := range sensitiveEnvTokens {
		if strings.Contains(upper, tok) {
			return true
		}
	}
	return false
}

// IsRandomPlaceholder reports whether val is one of the supported kernel-generated random placeholders.
func IsRandomPlaceholder(val string) bool {
	return allowedRandomPlaceholders[strings.TrimSpace(val)]
}

func (m *Manifest) validateRuntime(isUniPkg bool) error {
	switch m.Runtime.Type {
	case RuntimeProcess:
		if len(m.Runtime.Platforms) == 0 {
			return errors.New("runtime.platforms is required for process runtime")
		}
		for _, p := range m.Runtime.Platforms {
			if !validGOOSArchs[p] {
				return fmt.Errorf("unsupported runtime.platforms entry %q", p)
			}
		}
		if !runtimeMainRe.MatchString(m.Runtime.Main) || m.Runtime.Main == "bin/." || m.Runtime.Main == "bin/.." {
			return fmt.Errorf("runtime.main %q must match ^bin/[a-zA-Z0-9._-]+$", m.Runtime.Main)
		}
	case RuntimeStatic, RuntimeContainer:
		if strings.TrimSpace(m.Runtime.Main) != "" {
			return fmt.Errorf("runtime.main is only allowed for process runtime, got %q", m.Runtime.Type)
		}
		for _, p := range m.Runtime.Platforms {
			if p != "universal" && !validGOOSArchs[p] {
				return fmt.Errorf("unsupported runtime.platforms entry %q", p)
			}
		}
		if isUniPkg && m.Runtime.Type == RuntimeContainer {
			if m.Runtime.Port < 1 || m.Runtime.Port > 65535 {
				return fmt.Errorf("runtime.port must be between 1 and 65535 for container runtime, got %d", m.Runtime.Port)
			}
		}
	default:
		return fmt.Errorf("unknown runtime.type '%s' (expected 'process', 'static', or 'container')", m.Runtime.Type)
	}

	if m.Runtime.HealthPath != "" && !strings.HasPrefix(m.Runtime.HealthPath, "/") {
		return fmt.Errorf("runtime.health_path %q must start with '/'", m.Runtime.HealthPath)
	}
	if m.Runtime.StartupTimeoutSec < 0 || (isUniPkg && m.Runtime.StartupTimeoutSec > 300) {
		return fmt.Errorf("runtime.startup_timeout_sec must be between 1 and 300 (or 0 for default), got %d", m.Runtime.StartupTimeoutSec)
	}
	if m.Runtime.StopTimeoutSec < 0 || (isUniPkg && m.Runtime.StopTimeoutSec > 120) {
		return fmt.Errorf("runtime.stop_timeout_sec must be between 1 and 120 (or 0 for default), got %d", m.Runtime.StopTimeoutSec)
	}

	if isUniPkg {
		for _, arg := range m.Runtime.Args {
			if strings.ContainsRune(arg, '\x00') {
				return errors.New("runtime.args must not contain NUL bytes")
			}
			for _, match := range placeholderRe.FindAllStringSubmatch(arg, -1) {
				if !allowedArgsPlaceholders[match[1]] {
					return fmt.Errorf("unsupported runtime.args placeholder {{%s}}", match[1])
				}
			}
		}
		for k, v := range m.Runtime.Env {
			if IsReservedEnvKey(k) {
				return fmt.Errorf("runtime.env cannot override reserved key %q", k)
			}
			if IsSensitiveEnvKey(k) && strings.TrimSpace(v) != "" && !IsRandomPlaceholder(v) {
				return fmt.Errorf("runtime.env.%s looks sensitive and must not hardcode a static default; use {{RANDOM_HEX_32}}, {{RANDOM_BASE64_32}}, {{RANDOM_UUID}}, or leave empty", k)
			}
		}
		if m.Runtime.Resources != nil {
			if m.Runtime.Resources.MemoryMB < 0 || m.Runtime.Resources.CPUs < 0 {
				return errors.New("runtime.resources values must be non-negative")
			}
		}
	}
	return nil
}

func (m *Manifest) validateUniExtensions() error {
	// Database validation
	switch m.Database.Mode {
	case "", "none", "isolated":
	default:
		return fmt.Errorf("database.mode %q must be 'none' or 'isolated'", m.Database.Mode)
	}
	if len(m.Database.Tables) > 0 {
		return errors.New("database.tables is deprecated and not allowed in .uni v1.0")
	}

	// Permissions validation
	for _, perm := range m.Permissions.Required {
		if !permKeyRegex.MatchString(perm) {
			return fmt.Errorf("permissions.required entry %q must match <domain>:<action>", perm)
		}
		if _, ok := StandardPermissions[perm]; !ok {
			return fmt.Errorf("unsupported permission %q in permissions.required (please upgrade UniHub)", perm)
		}
	}
	for _, perm := range m.Permissions.Optional {
		if !permKeyRegex.MatchString(perm) {
			return fmt.Errorf("permissions.optional entry %q must match <domain>:<action>", perm)
		}
	}

	// Associations validation
	if err := m.validateUniAssociations(); err != nil {
		return err
	}

	// Licensing validation
	switch m.Licensing.Mode {
	case "", LicensingNone, LicensingOffline, LicensingHybrid, LicensingOnline:
	default:
		return fmt.Errorf("unknown licensing.mode %q", m.Licensing.Mode)
	}
	if m.Licensing.GraceDays < 0 {
		return errors.New("licensing.grace_days must be non-negative")
	}

	// Configuration validation
	return m.validateUniConfiguration()
}

func (m *Manifest) validateUniAssociations() error {
	if m.Associations.Priority < 0 || m.Associations.Priority > 79 {
		return fmt.Errorf("associations.priority for .uni packages must be in [0, 79], got %d", m.Associations.Priority)
	}
	for _, mt := range m.Associations.MimeTypes {
		trimmed := strings.TrimSpace(mt)
		if trimmed == "" || trimmed == "*/*" || !strings.Contains(trimmed, "/") {
			return fmt.Errorf("invalid associations.mime_types entry %q", mt)
		}
	}
	for _, ext := range m.Associations.Extensions {
		if strings.TrimSpace(ext) == "" || strings.ContainsAny(ext, "/\\ \t\r\n") || strings.Contains(ext, "..") {
			return fmt.Errorf("invalid associations.extensions entry %q", ext)
		}
	}
	for _, proto := range m.Associations.Protocols {
		lower := strings.ToLower(strings.TrimSpace(proto))
		if lower == "" || reservedProtocols[lower] || strings.ContainsAny(lower, ":/\\ ") {
			return fmt.Errorf("invalid or reserved associations.protocols entry %q", proto)
		}
	}
	return nil
}

func (m *Manifest) validateUniConfiguration() error {
	for k, item := range m.Configuration {
		if item.Env != "" && IsReservedEnvKey(item.Env) {
			return fmt.Errorf("configuration.%s.env cannot override reserved key %q", k, item.Env)
		}
		if item.Pattern != "" {
			if _, err := regexp.Compile(item.Pattern); err != nil {
				return fmt.Errorf("configuration.%s.pattern is invalid regex: %w", k, err)
			}
		}
		if item.Secret && item.Default != nil {
			if s, ok := item.Default.(string); !ok || s != "" {
				return fmt.Errorf("configuration.%s has secret=true and must not define a non-empty default", k)
			}
		}
		switch item.Type {
		case "string":
			if item.Default != nil {
				if _, ok := item.Default.(string); !ok {
					return fmt.Errorf("configuration.%s default must be a string", k)
				}
			}
		case "number":
			if item.Default != nil {
				num, ok := toFloat64(item.Default)
				if !ok {
					return fmt.Errorf("configuration.%s default must be a number", k)
				}
				if item.Min != nil && num < *item.Min {
					return fmt.Errorf("configuration.%s default %v is below min %v", k, num, *item.Min)
				}
				if item.Max != nil && num > *item.Max {
					return fmt.Errorf("configuration.%s default %v exceeds max %v", k, num, *item.Max)
				}
			}
		case "boolean":
			if item.Default != nil {
				if _, ok := item.Default.(bool); !ok {
					return fmt.Errorf("configuration.%s default must be a boolean", k)
				}
			}
		case "select":
			if len(item.Options) == 0 {
				return fmt.Errorf("configuration.%s with type='select' requires non-empty options", k)
			}
			if item.Default != nil {
				defStr, ok := item.Default.(string)
				if !ok || !containsSelectOption(item.Options, defStr) {
					return fmt.Errorf("configuration.%s default %v must match one of options", k, item.Default)
				}
			}
		default:
			return fmt.Errorf("configuration.%s has unsupported type %q (expected string, number, boolean, or select)", k, item.Type)
		}
	}
	return nil
}

func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	default:
		return 0, false
	}
}

func containsSelectOption(options []interface{}, target string) bool {
	for _, opt := range options {
		switch v := opt.(type) {
		case string:
			if v == target {
				return true
			}
		case map[string]interface{}:
			if val, ok := v["value"].(string); ok && val == target {
				return true
			}
		}
	}
	return false
}
