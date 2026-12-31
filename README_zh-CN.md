# UniPkg

[![CI 流水线](https://img.shields.io/github/actions/workflow/status/snowdreamtech/UniPkg/ci.yml?branch=main&label=CI%20Pipeline)](https://github.com/snowdreamtech/UniPkg/actions/workflows/ci.yml)
[![CD 自动化发布](https://img.shields.io/github/actions/workflow/status/snowdreamtech/UniPkg/cd.yml?branch=main&label=CD%20Pipeline)](https://github.com/snowdreamtech/UniPkg/actions/workflows/cd.yml)
[![CodeQL 审计](https://img.shields.io/github/actions/workflow/status/snowdreamtech/UniPkg/codeql.yml?branch=main&label=CodeQL&logo=github)](https://github.com/snowdreamtech/UniPkg/actions/workflows/codeql.yml)
[![跨平台验证](https://img.shields.io/badge/Verified-Linux%20%7C%20macOS%20%7C%20Windows-blue)](https://github.com/snowdreamtech/UniPkg/actions/workflows/ci.yml)
[![安全审计](https://img.shields.io/badge/Security-Zizmor%20%7C%20Trivy%20%7C%20Gitleaks-brightgreen)](https://github.com/snowdreamtech/UniPkg/actions/workflows/ci.yml)
[![SBOM 背书](https://img.shields.io/badge/SBOM-Available-success)](https://github.com/snowdreamtech/UniPkg/releases/latest)
[![许可证: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/license/MIT)
[![最新发布](https://img.shields.io/github/v/release/snowdreamtech/UniPkg?logo=github&sort=semver)](https://github.com/snowdreamtech/UniPkg/releases/latest)
[![Dependabot 已启用](https://img.shields.io/badge/Dependabot-Enabled-brightgreen?logo=dependabot)](https://github.com/snowdreamtech/UniPkg/blob/main/.github/dependabot.yml)
[![pre-commit 已启用](https://img.shields.io/badge/pre--commit-enabled-brightgreen?logo=pre-commit)](https://github.com/pre-commit/pre-commit)
[![GitHub Stars](https://img.shields.io/github/stars/snowdreamtech/UniPkg?style=social)](https://github.com/snowdreamtech/UniPkg)
[![GitHub Issues](https://img.shields.io/github/issues/snowdreamtech/UniPkg)](https://github.com/snowdreamtech/UniPkg/issues)
[![代码规模](https://img.shields.io/github/languages/code-size/snowdreamtech/UniPkg)](https://github.com/snowdreamtech/UniPkg)

[English](README.md) | [简体中文](README_zh-CN.md)

UniPkg (`unipkg`) 是面向 UniHub 生态的官方 `.uni` 扩展包 CLI 工具链，专注于项目脚手架生成、确定性打包、PGP 签名、元数据检视与完整性校验。

## 🌟 特性

- **项目脚手架（`unipkg init`）**：一键生成符合规范的 `static`、`process`、`container` 和 `plugin` 类型 `.uni` 扩展包模板（支持 `--with-bridge` 主题同步样板）。
- **确定性打包（`unipkg build`）**：生成确定性 `.uni` 压缩包，自动生成 `checksums.sha256` 校验清单，并支持使用 PGP 私钥签名（`signature.asc` / `publisher.asc`）。
- **安全与信任校验（`unipkg verify`）**：校验压缩包安全性（路径穿越、符号链接、SVG XSS 等拦截）、1:1 校验和一致性、`manifest.toml` 规范与 PGP 信任链。
- **元数据检视（`unipkg inspect`）**：以 JSON 格式输出 `.uni` 包的元数据、权限声明、信任状态与清单详情。
- **密钥生成（`unipkg keygen`）**：快速生成用于 `.uni` 包签名的 RSA-2048 PGP 密钥对（`publisher.pub.asc` / `publisher.key.asc`）。
- **跨平台就绪**：在 macOS、Linux 和 Windows 上均可无缝运行。

## 🏗️ 架构与设计

### 概览

UniPkg 从 UniHub 的 `.uni` 打包引擎拆分而来，基于 UniGo CLI 基础框架构建，专注于 `.uni` 生态包的开发、构建与发布流程。

### 核心组件

- **清单解析与校验（`pkg/manifest`）**：解析并校验符合 `.uni` 包规范的 `manifest.toml`（支持 `static`、`process`、`container`、`plugin`）。
- **打包与验证引擎（`internal/pkgmgr`）**：负责确定性 `.uni` 归档构建、安全解压、1:1 SHA-256 校验、PGP 签名与信任吊销校验。
- **CLI 与配套工具（`cmd/`）**：基于 Cobra 提供 `init`、`build`、`verify`、`inspect`、`keygen` 命令，并保留 `doctor`、`self-update`、`config`、`completion` 等实用命令。

## 📖 使用指南

### 前置条件

- **运行时**: Go (>= 1.24)。
- **Git**: 需要全局安装 git。
- **UniRTM**: 必须安装以执行任务编排。

### 安装

**通过 NPM 安装**:

```sh-session
npm install -g @snowdreamtech/unipkg
```

**通过 PyPI 安装**:

```sh-session
pip install snowdreamtech-unipkg
```

### 快速开始

1. **安装 UniRTM**：请确保系统已安装 `unirtm`。
2. **初始化**：`unirtm run setup`（引导安装核心工具与钩子）。
3. **安装依赖**：`unirtm run install`（安装项目依赖）。
4. **验证**：`unirtm run verify`（确保所有代码检查通过）。
5. **构建**：`go build -o unipkg main.go`

### 可用命令

**`.uni` 打包与签名命令：**

- `unipkg init [dir]`: 初始化标准 `.uni` 扩展包项目脚手架（`--type`、`--id`、`--name`、`--with-bridge`）
- `unipkg validate [dir]`: 仅校验 `manifest.toml` 与项目目录结构，不生成 `.uni` 归档（支持 `--json`）
- `unipkg build [dir]`: 确定性构建 `.uni` 压缩包，生成 `checksums.sha256` 并支持可选 PGP 签名（`-o`、`--sign-key`、`--passphrase`）
- `unipkg sign <file.uni>`: 对已有 `.uni` 包进行独立签名或重签（`-o`、`--sign-key`、`--passphrase`）
- `unipkg notarize <file.uni>`: 使用官方/公证私钥对 `.uni` 包补签 `notarization.asc` 公证票据，同时保留原作者 `signature.asc`（`-o`、`--ticket-out`、`--sign-key`、`--passphrase`）
- `unipkg verify <file.uni>`: 校验 `.uni` 包安全性、清单规范、1:1 校验和与 PGP 签名（`--trusted-key`、`--ticket`、`--allow-untrusted`）
- `unipkg inspect <file.uni>`: 以 JSON 格式检视 `.uni` 包元数据、权限声明与信任状态（`--trusted-key`、`--ticket`）
- `unipkg keygen`: 跨平台生成 PGP 密钥对（`--algo ed25519|rsa`、`--bits`、`--name`、`--email`、`--out-dir`、`--passphrase`）
- `unipkg key info <key.asc>`: 查看 Armored PGP 公钥或私钥的指纹、身份与加密状态（支持 `--json`）

**打包与签名示例（适配 CI/CD 环境变量）：**

```bash
# 1. 初始化脚手架并校验规范
unipkg init ./my-app --type static --id com.example.myapp --name "My App"
unipkg validate ./my-app

# 2. 跨平台生成 Ed25519 PGP 密钥对（纯 Go，无需系统安装 gpg）
unipkg keygen --algo ed25519 --name "Publisher" --email "pub@example.com" --out-dir ./keys

# 3. 打包并签名（也可直接通过 UNIPKG_SIGN_KEY / UNIPKG_SIGN_PASSPHRASE 环境变量传入）
unipkg build ./my-app -o ./my-app.uni
UNIPKG_SIGN_KEY=./keys/publisher.key.asc unipkg sign ./my-app.uni

# 4. 校验与检视
unipkg verify ./my-app.uni --trusted-key ./keys/publisher.pub.asc
unipkg inspect ./my-app.uni --trusted-key ./keys/publisher.pub.asc
```

**基础工具命令：**

- `unipkg version`: 打印版本号
- `unipkg doctor`: 检查系统健康状况并诊断问题
- `unipkg self-update`: 更新到最新版本
- `unipkg cache`: 管理本地缓存
- `unipkg config`: 管理配置
- `unipkg completion`: 生成或安装 Shell 自动补全脚本

## 🛠️ 运维指南

### 部署前检查清单

1. 运行 `unirtm run verify` 确保所有质量门禁均为绿色（执行格式化、Lint、测试及安全审计）。
2. 确保 `CHANGELOG.md` 已更新。

### 故障排除

- **问题**: `unirtm run verify` 报测试失败。
  - **解决方案**: 确保代码通过所有 Go 单元测试。UniPkg 会执行严格的代码覆盖率和竞态条件 (race) 检查。
- **问题**: Pre-commit 钩子报错。
  - **解决方案**: 许多钩子（如代码格式化）会自动修复问题。将修改后的文件重新 `git add` 并再次提交即可。

## 🔒 安全注意事项

### 安全模型

- **审计日志**: 所有的关键操作与安全扫描，均在使用 `unirtm run verify` 时，由 `trivy`、`gitleaks` 和 `govulncheck` 等工具自动执行。
- **依赖管理**: 由 Dependabot 支持，以确保所有项目依赖项始终保持最新且安全的状态。

## 🧑‍💻 开发者指南

### 本地开发设置

```bash
git clone https://github.com/snowdreamtech/UniPkg.git
cd UniPkg
unirtm run setup
unirtm run install
```

### 🚀 代理使用场景

`GITHUB_PROXY` (默认: `https://gh-proxy.sn0wdr1am.com/`) 针对特定的网络加速场景进行了优化。在不支持的协议（如 Git）上误用它会导致错误。

| 场景                   | 是否支持      | 示例 / 说明                                    |
| :--------------------- | :------------ | :--------------------------------------------- |
| **Release 文件**       | ✅ 支持       | `.../releases/download/v1.0/tool.zip`          |
| **源码归档 (Archive)** | ✅ 支持       | `.../archive/master.zip` 或 `.tar.gz`          |
| **文件直接链接**       | ✅ 支持       | `.../blob/master/filename`                     |
| **Git Clone**          | ❌ **不支持** | **请勿**用于 `git clone` 或 `insteadOf` 配置。 |
| **项目文件夹**         | ❌ **不支持** | 不支持通过代理进行项目文件夹的浏览或克隆。     |

> [!IMPORTANT]
> 为了防止破坏工具链（如 `unirtm`），本模板显式禁用了通过此代理进行的 Git 重定向。请仅在脚本中进行直接 HTTP 下载时使用它。

## 📄 许可证

本项目采用 **MIT 许可证** 授权。
版权所有 (c) 2026-现在 [SnowdreamTech Inc.](https://github.com/snowdreamtech)
详见 [LICENSE](./LICENSE) 文件。

## Star History

[![Star History Chart](https://api.star-history.com/image?repos=snowdreamtech/UniPkg&type=date&legend=top-left)](https://www.star-history.com/?repos=snowdreamtech%2FUniPkg&type=date&legend=top-left)
