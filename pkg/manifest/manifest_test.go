// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseAppManifest(t *testing.T) {
	appToml := `
[metadata]
id          = "snowdreamtech.shop"
type        = "app"
name        = "UniShop E-Commerce"
version     = "1.2.0"
description = "Self-contained standalone e-commerce application"
author      = "SnowdreamTech"
license     = "Apache-2.0"
homepage    = "https://github.com/snowdreamtech/unishop"
route       = "/shop"

[engines]
unihub      = ">=1.0.0"

[database]
mode        = "isolated"
tables      = ["products", "orders", "categories"]

[network]
internet    = true
`
	m, err := Parse([]byte(appToml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	if m.Metadata.ID != "snowdreamtech.shop" {
		t.Errorf("expected id 'snowdreamtech.shop', got '%s'", m.Metadata.ID)
	}
	if m.Metadata.Type != TypeApp {
		t.Errorf("expected type 'app', got '%s'", m.Metadata.Type)
	}
	if got := DefaultRoute(m.Metadata.ID, m.Metadata.Type, m.Host.App); got != "/app/snowdreamtech.shop" {
		t.Errorf("expected route '/app/snowdreamtech.shop', got '%s'", got)
	}
	if m.Database.Mode != "isolated" {
		t.Errorf("expected database mode 'isolated', got '%s'", m.Database.Mode)
	}
	if len(m.Database.Tables) != 3 {
		t.Errorf("expected 3 tables, got %d", len(m.Database.Tables))
	}
	if !m.Network.Internet {
		t.Errorf("expected network.internet to be true")
	}
}

func TestParsePluginManifest(t *testing.T) {
	pluginToml := `
[metadata]
id          = "snowdreamtech.shop-coupon"
type        = "plugin"
name        = "UniShop Coupon System"
version     = "1.0.0"
description = "Exclusive marketing coupon plugin for UniShop"
author      = "SnowdreamTech"
license     = "MIT"
route       = "/shop/plugins/coupon"

[host]
app         = "snowdreamtech.shop"
min_version = "1.2.0"

[engines]
unihub      = ">=1.0.0"

[permissions]
required    = ["host:storage"]

[configuration]
[configuration.max_discount_rate]
type        = "number"
default     = 0.5
description = "Storewide maximum discount rate limit"
`
	m, err := Parse([]byte(pluginToml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	if m.Metadata.ID != "snowdreamtech.shop-coupon" {
		t.Errorf("expected id 'snowdreamtech.shop-coupon', got '%s'", m.Metadata.ID)
	}
	if m.Metadata.Type != TypePlugin {
		t.Errorf("expected type 'plugin', got '%s'", m.Metadata.Type)
	}
	if m.Host.App != "snowdreamtech.shop" {
		t.Errorf("expected host.app 'snowdreamtech.shop', got '%s'", m.Host.App)
	}
	if got := DefaultRoute(m.Metadata.ID, m.Metadata.Type, m.Host.App); got != "/plugins/snowdreamtech.shop-coupon" {
		t.Errorf("expected route '/plugins/snowdreamtech.shop-coupon', got '%s'", got)
	}
	if len(m.Permissions.Required) != 1 || m.Permissions.Required[0] != "host:storage" {
		t.Errorf("expected permission host:storage, got %v", m.Permissions.Required)
	}
	cfg, ok := m.Configuration["max_discount_rate"]
	if !ok {
		t.Fatalf("missing configuration item max_discount_rate")
	}
	if cfg.Type != "number" || cfg.Default != 0.5 {
		t.Errorf("unexpected configuration item content: %+v", cfg)
	}
}

func TestManifestValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		toml string
	}{
		{
			name: "missing id",
			toml: `[metadata]
type = "app"
name = "test"
version = "1.0.0"
route = "/test"`,
		},
		{
			name: "invalid id chars",
			toml: `[metadata]
id = "test app*bad"
type = "app"
name = "test"
version = "1.0.0"`,
		},
		{
			name: "app with host.app defined",
			toml: `[metadata]
id = "test"
type = "app"
name = "test"
version = "1.0.0"
route = "/test"
[host]
app = "other"`,
		},
		{
			name: "plugin without host.app",
			toml: `[metadata]
id = "test"
type = "plugin"
name = "test"
version = "1.0.0"
route = "/test"`,
		},
		{
			name: "plugin with direct database",
			toml: `[metadata]
id = "test"
type = "plugin"
name = "test"
version = "1.0.0"
route = "/test"
[host]
app = "parent"
[database]
mode = "isolated"`,
		},
		{
			name: "unknown type",
			toml: `[metadata]
id = "test"
type = "unknown"
name = "test"
version = "1.0.0"
route = "/test"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.toml))
			if err == nil {
				t.Fatalf("expected error for case %s, got nil", tt.name)
			}
		})
	}
}

func TestParseFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "manifest.toml")
	content := `
[metadata]
id = "file.app"
type = "app"
name = "File App"
version = "1.0.0"
route = "/file"
`
	if err := os.WriteFile(filePath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	m, err := ParseFile(filePath)
	if err != nil {
		t.Fatalf("unexpected error parsing file: %v", err)
	}
	if m.Metadata.ID != "file.app" {
		t.Errorf("expected id 'file.app', got '%s'", m.Metadata.ID)
	}
}

func TestParseLifecycleAndValidation(t *testing.T) {
	validToml := `
[metadata]
id = "snowdreamtech.cms"
type = "app"
name = "UniCMS"
version = "1.0.0"
route = "/cms"

[lifecycle]
mode = "service"
close_action = "hide"
autostart = true
keep_alive_ui = false
`
	m, err := Parse([]byte(validToml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if m.Lifecycle.Mode != LifecycleService {
		t.Errorf("expected lifecycle.mode 'service', got '%s'", m.Lifecycle.Mode)
	}
	if m.Lifecycle.CloseAction != CloseHide {
		t.Errorf("expected lifecycle.close_action 'hide', got '%s'", m.Lifecycle.CloseAction)
	}
	if !m.Lifecycle.Autostart {
		t.Errorf("expected lifecycle.autostart to be true")
	}

	invalidModeToml := `
[metadata]
id = "bad.mode"
type = "app"
name = "Bad Mode"
version = "1.0.0"
route = "/bad"

[lifecycle]
mode = "resident"
`
	if _, err := Parse([]byte(invalidModeToml)); err == nil {
		t.Fatalf("expected error for invalid lifecycle.mode, got nil")
	}

	invalidCloseToml := `
[metadata]
id = "bad.close"
type = "app"
name = "Bad Close"
version = "1.0.0"
route = "/bad"

[lifecycle]
mode = "foreground"
close_action = "minimize"
`
	if _, err := Parse([]byte(invalidCloseToml)); err == nil {
		t.Fatalf("expected error for invalid lifecycle.close_action, got nil")
	}
}

func TestAllBuiltinExtensionManifests(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join("..", "..", "extensions", "*", "manifest.toml"))
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	if len(matches) == 0 {
		t.Skip("skipping builtin extension manifests check outside UniHub repository")
	}
	for _, path := range matches {
		m, err := ParseFile(path)
		if err != nil {
			t.Errorf("manifest %s failed validation: %v", path, err)
			continue
		}
		if m.Metadata.Type == TypeApp {
			if m.Lifecycle.Mode == "" {
				t.Errorf("manifest %s missing lifecycle.mode", path)
			}
			if m.Lifecycle.CloseAction == "" {
				t.Errorf("manifest %s missing lifecycle.close_action", path)
			}
		}
	}
}

func TestUniPackageRuntimeManifestValidation(t *testing.T) {
	validProcess := `
spec_version = "1.0"

[metadata]
id      = "com.example.demo"
type    = "app"
name    = "Demo Service"
version = "1.2.0-beta.1"

[engines]
unihub = ">=1.0.0"

[permissions]
required = []

[runtime]
type                = "process"
platforms           = ["linux/amd64", "linux/arm64"]
main                = "bin/demo-app"
args                = ["--port", "{{PORT}}"]
health_path         = "/healthz"
startup_timeout_sec = 15
stop_timeout_sec    = 10

[configuration.mode]
type    = "select"
options = ["fast", "eco"]
default = "fast"
`
	m, err := Parse([]byte(validProcess))
	if err != nil {
		t.Fatalf("unexpected error for valid .uni process manifest: %v", err)
	}
	if m.SpecVersion != "1.0" || m.Runtime.Type != RuntimeProcess || m.Runtime.Main != "bin/demo-app" {
		t.Fatalf("unexpected parsed runtime manifest: %+v", m)
	}

	validStatic := `
spec_version = "1.0"

[metadata]
id      = "com.example.static"
type    = "app"
name    = "Static App"
version = "1.0.0"

[engines]
unihub = ">=1.0.0"

[runtime]
type = "static"
`
	if _, err := Parse([]byte(validStatic)); err != nil {
		t.Fatalf("unexpected error for valid .uni static manifest: %v", err)
	}

	invalidCases := []struct {
		name string
		toml string
	}{
		{
			name: "unsupported spec_version",
			toml: `spec_version = "2.0"
[metadata]
id = "com.example.a"
type = "app"
name = "A"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "static"`,
		},
		{
			name: "uppercase id",
			toml: `spec_version = "1.0"
[metadata]
id = "com.Example.App"
type = "app"
name = "A"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "static"`,
		},
		{
			name: "v prefix in version",
			toml: `spec_version = "1.0"
[metadata]
id = "com.example.a"
type = "app"
name = "A"
version = "v1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "static"`,
		},
		{
			name: "lolbins shell in runtime.main",
			toml: `spec_version = "1.0"
[metadata]
id = "com.example.a"
type = "app"
name = "A"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "process"
platforms = ["linux/amd64"]
main = "/bin/sh"`,
		},
		{
			name: "missing platforms for process",
			toml: `spec_version = "1.0"
[metadata]
id = "com.example.a"
type = "app"
name = "A"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "process"
main = "bin/app"`,
		},
		{
			name: "universal platform for process",
			toml: `spec_version = "1.0"
[metadata]
id = "com.example.a"
type = "app"
name = "A"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "process"
platforms = ["universal"]
main = "bin/app"`,
		},
		{
			name: "main specified for static",
			toml: `spec_version = "1.0"
[metadata]
id = "com.example.a"
type = "app"
name = "A"
version = "1.0.0"
[engines]
unihub = ">=1.0.0"
[runtime]
type = "static"
main = "bin/app"`,
		},
	}

	for _, tc := range invalidCases {
		if _, err := Parse([]byte(tc.toml)); err == nil {
			t.Errorf("case %q: expected validation error, got nil", tc.name)
		}
	}
}

func TestUniPackageExamplesAndSecurityRules(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join("..", "..", "examples", "manifests", "*.manifest.toml"))
	if err != nil {
		t.Fatalf("glob failed: %v", err)
	}
	if len(matches) != 8 {
		t.Fatalf("expected 8 manifest examples, found %d", len(matches))
	}
	for _, path := range matches {
		m, err := ParseFile(path)
		if err != nil {
			t.Errorf("example manifest %s failed validation: %v", path, err)
			continue
		}
		if !m.IsUniPackage() {
			t.Errorf("example manifest %s should be recognized as .uni package", path)
		}
	}

	// Verify localized permission reason fallback
	staticFull, err := ParseFile(filepath.Join("..", "..", "examples", "manifests", "static.full.manifest.toml"))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if got := staticFull.Permissions.ReasonFor("vfs:read", "zh-CN"); got == "" || got == staticFull.Permissions.ReasonFor("vfs:read", "en-US") {
		t.Fatalf("expected localized zh-CN reason, got %q", got)
	}
	if got := staticFull.Permissions.ReasonFor("vfs:read", "fr-FR"); got != staticFull.Permissions.ReasonFor("vfs:read", "") {
		t.Fatalf("expected fallback to default reason, got %q", got)
	}

	negativeCases := []struct {
		name string
		toml string
	}{
		{
			name: "utf8 bom rejected",
			toml: "\xef\xbb\xbfspec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[runtime]\ntype=\"static\"",
		},
		{
			name: "network section forbidden in uni v1.0",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[network]\ninternet=true\n[runtime]\ntype=\"static\"",
		},
		{
			name: "unknown required permission rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[permissions]\nrequired=[\"appdata:read_other\"]\n[runtime]\ntype=\"static\"",
		},
		{
			name: "priority above 79 rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[associations]\npriority=80\n[runtime]\ntype=\"static\"",
		},
		{
			name: "wildcard mime_types rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[associations]\nmime_types=[\"*/*\"]\n[runtime]\ntype=\"static\"",
		},
		{
			name: "reserved protocol rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[associations]\nprotocols=[\"https\"]\n[runtime]\ntype=\"static\"",
		},
		{
			name: "hardcoded secret in runtime.env rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[runtime]\ntype=\"process\"\nplatforms=[\"linux/amd64\"]\nmain=\"bin/app\"\n[runtime.env]\nJWT_SECRET=\"123456\"",
		},
		{
			name: "secret config with non-empty default rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\n[engines]\nunihub=\">=1.0.0\"\n[runtime]\ntype=\"static\"\n[configuration.api_key]\ntype=\"string\"\nsecret=true\ndefault=\"admin\"",
		},
		{
			name: "javascript homepage xss rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\nhomepage=\"javascript:alert(1)\"\n[engines]\nunihub=\">=1.0.0\"\n[runtime]\ntype=\"static\"",
		},
		{
			name: "external icon url rejected",
			toml: "spec_version = \"1.0\"\n[metadata]\nid=\"com.example.a\"\ntype=\"app\"\nname=\"A\"\nversion=\"1.0.0\"\nicon=\"https://evil.com/x.png\"\n[engines]\nunihub=\">=1.0.0\"\n[runtime]\ntype=\"static\"",
		},
	}

	for _, tc := range negativeCases {
		if _, err := Parse([]byte(tc.toml)); err == nil {
			t.Errorf("case %q: expected validation error, got nil", tc.name)
		}
	}
}
