# UniPkg

[![CI Pipeline](https://img.shields.io/github/actions/workflow/status/snowdreamtech/UniPkg/ci.yml?branch=main&label=CI%20Pipeline)](https://github.com/snowdreamtech/UniPkg/actions/workflows/ci.yml)
[![CD Pipeline](https://img.shields.io/github/actions/workflow/status/snowdreamtech/UniPkg/cd.yml?branch=main&label=CD%20Pipeline)](https://github.com/snowdreamtech/UniPkg/actions/workflows/cd.yml)
[![CodeQL](https://img.shields.io/github/actions/workflow/status/snowdreamtech/UniPkg/codeql.yml?branch=main&label=CodeQL&logo=github)](https://github.com/snowdreamtech/UniPkg/actions/workflows/codeql.yml)
[![Multi-OS Verified](https://img.shields.io/badge/Verified-Linux%20%7C%20macOS%20%7C%20Windows-blue)](https://github.com/snowdreamtech/UniPkg/actions/workflows/ci.yml)
[![Security Audit](https://img.shields.io/badge/Security-Zizmor%20%7C%20Trivy%20%7C%20Gitleaks-brightgreen)](https://github.com/snowdreamtech/UniPkg/actions/workflows/ci.yml)
[![SBOM Available](https://img.shields.io/badge/SBOM-Available-success)](https://github.com/snowdreamtech/UniPkg/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/license/MIT)
[![Release](https://img.shields.io/github/v/release/snowdreamtech/UniPkg?logo=github&sort=semver)](https://github.com/snowdreamtech/UniPkg/releases/latest)
[![Dependabot Enabled](https://img.shields.io/badge/Dependabot-Enabled-brightgreen?logo=dependabot)](https://github.com/snowdreamtech/UniPkg/blob/main/.github/dependabot.yml)
[![pre-commit](https://img.shields.io/badge/pre--commit-enabled-brightgreen?logo=pre-commit)](https://github.com/pre-commit/pre-commit)
[![GitHub Stars](https://img.shields.io/github/stars/snowdreamtech/UniPkg?style=social)](https://github.com/snowdreamtech/UniPkg)
[![GitHub Issues](https://img.shields.io/github/issues/snowdreamtech/UniPkg)](https://github.com/snowdreamtech/UniPkg/issues)
[![Code Size](https://img.shields.io/github/languages/code-size/snowdreamtech/UniPkg)](https://github.com/snowdreamtech/UniPkg)

[English](README.md) | [简体中文](README_zh-CN.md)

UniPkg (`unipkg`) is the official CLI toolchain for scaffolding, building, signing, inspecting, and verifying `.uni` packages for the UniHub ecosystem.

## 🌟 Features

- **Project Scaffolding (`unipkg init`)**: Generate standard `.uni` package templates for `static`, `process`, `container`, and `plugin` runtimes (with optional `--with-bridge` theme-sync boilerplate).
- **Deterministic Packaging (`unipkg build`)**: Package `.uni` archives deterministically with SHA-256 checksums (`checksums.sha256`) and optional PGP signatures (`signature.asc` / `publisher.asc`).
- **Cryptographic Verification (`unipkg verify`)**: Validate archive safety (anti-traversal, symlink/XSS checks), 1:1 checksum integrity, manifest schema, and PGP trust policies.
- **Metadata Inspection (`unipkg inspect`)**: Inspect `.uni` package metadata, declared permissions, trust level, and manifest details in JSON format.
- **Key Generation (`unipkg keygen`)**: Generate RSA-2048 PGP keypairs (`publisher.pub.asc` / `publisher.key.asc`) for signing `.uni` packages.
- **Cross-Platform Ready**: Runs seamlessly on macOS, Linux, and Windows.

## 🏗️ Architecture & Design

### Overview

UniPkg is extracted from UniHub's `.uni` packaging engine into a dedicated, standalone CLI toolchain built on the UniGo CLI foundation.

### Core Components

- **Manifest & Validation (`pkg/manifest`)**: Parses and validates `manifest.toml` against the `.uni` package specification (`static`, `process`, `container`, `plugin`).
- **Package Engine (`internal/pkgmgr`)**: Handles deterministic `.uni` tarball creation, safe extraction, 1:1 SHA-256 checksums, PGP signing/verification, and revocation checks.
- **CLI & Tooling (`cmd/`)**: Cobra-based CLI with `init`, `build`, `verify`, `inspect`, `keygen`, plus built-in `doctor`, `self-update`, `config`, and `completion` commands.

## 📖 Usage Guide

### Prerequisites

- **Runtime**: Go (>= 1.24).
- **Git**: Global git installation required.
- **UniRTM**: Required for task execution and orchestration.

### Installation

**Via NPM**:

```sh-session
npm install -g @snowdreamtech/unipkg
```

**Via PyPI**:

```sh-session
pip install snowdreamtech-unipkg
```

### Quick Start

1. **Install UniRTM**: Ensure `unirtm` is installed on your system.
2. **Initialize**: `unirtm run setup` (bootstraps core dependencies and hooks).
3. **Install**: `unirtm run install` (installs project dependencies).
4. **Verify**: `unirtm run verify` (ensures everything is green).
5. **Build**: `go build -o unipkg main.go`

### Available Commands

- `unipkg version`: Print the version number
- `unipkg doctor`: Check system health and diagnose issues
- `unipkg self-update`: Update to the latest version
- `unipkg cache`: Manage local cache
- `unipkg config`: Manage configuration
- `unipkg license`: Manage copyright license headers

## 🛠️ Operations Guide

### Pre-deployment Checklist

1. Run `unirtm run verify` to ensure all quality gates are green (runs formatters, linters, tests, and security audits).
2. Ensure `CHANGELOG.md` is updated.

### Troubleshooting

- **Problem**: `unirtm run verify` fails with test errors.
  - **Solution**: Ensure your code passes all Go unit tests. UniPkg enforces strict coverage and race condition checks.
- **Problem**: Pre-commit hooks fail.
  - **Solution**: The hooks often auto-fix issues (like formatting). Stage the modified files and commit again.

## 🔒 Security Considerations

### Security Model

- **Audit Logging**: All critical operations and security scans are executed during the `verify` task using tools like `trivy`, `gitleaks`, and `govulncheck`.
- **Dependency Management**: Powered by Dependabot to ensure all dependencies are kept up-to-date and secure.

## 🧑‍💻 Development Guide

### Local Development Setup

```bash
git clone https://github.com/snowdreamtech/UniPkg.git
cd UniPkg
unirtm run setup
unirtm run install
```

### 🚀 Proxy Usage Scenarios

The `GITHUB_PROXY` (default: `https://gh-proxy.sn0wdr1am.com/`) is optimized for specific network acceleration scenarios. Misusing it for unsupported protocols (like Git) will result in errors.

| Scenario              | Supported? | Example / Note                                         |
| :-------------------- | :--------- | :----------------------------------------------------- |
| **Release Files**     | ✅ Yes     | `.../releases/download/v1.0/tool.zip`                  |
| **Source Archives**   | ✅ Yes     | `.../archive/master.zip` or `.tar.gz`                  |
| **Direct File Links** | ✅ Yes     | `.../blob/master/filename`                             |
| **Git Clone**         | ❌ **No**  | Do **not** use for `git clone` or `insteadOf` configs. |
| **Project Folders**   | ❌ **No**  | Browsing/cloning via proxy is not supported.           |

> [!IMPORTANT]
> To prevent breaking toolchains (like `unirtm`), this template explicitly disables Git redirection via this proxy. Use it only for direct HTTP downloads in scripts.

## 📄 License

This project is licensed under the **MIT License**.
Copyright (c) 2026-present [SnowdreamTech Inc.](https://github.com/snowdreamtech)
See the [LICENSE](./LICENSE) file for the full license text.

## Star History

[![Star History Chart](https://api.star-history.com/image?repos=snowdreamtech/UniPkg&type=date&legend=top-left)](https://www.star-history.com/?repos=snowdreamtech%2FUniPkg&type=date&legend=top-left)
