{
  "name": "@snowdreamtech/unipkg",
  "version": "{{VERSION}}",
  "description": "UniPkg - Universal Runtime Manager: enterprise-grade foundational toolchain for multi-AI IDE collaboration",
  "license": "MIT",
  "homepage": "https://github.com/snowdreamtech/unipkg",
  "repository": {
    "type": "git",
    "url": "git+https://github.com/snowdreamtech/unipkg.git"
  },
  "bugs": {
    "url": "https://github.com/snowdreamtech/unipkg/issues"
  },
  "keywords": [
    "unipkg",
    "runtime",
    "manager",
    "toolchain",
    "ai",
    "ide"
  ],
  "bin": {
    "unipkg": "install.js"
  },
  "scripts": {
    "postinstall": "node install.js"
  },
  "files": [
    "install.js",
    "LICENSE",
    "README.md",
    "README_zh-CN.md"
  ],
  "optionalDependencies": {
    "@snowdreamtech/unipkg-darwin-arm64": "{{VERSION}}",
    "@snowdreamtech/unipkg-darwin-x64": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-x64": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-arm64": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-ia32": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-arm": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-loong64": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-ppc64le": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-riscv64": "{{VERSION}}",
    "@snowdreamtech/unipkg-linux-s390x": "{{VERSION}}",
    "@snowdreamtech/unipkg-windows-x64": "{{VERSION}}",
    "@snowdreamtech/unipkg-windows-arm64": "{{VERSION}}",
    "@snowdreamtech/unipkg-windows-ia32": "{{VERSION}}"
  },
  "engines": {
    "node": ">=18"
  }
}
