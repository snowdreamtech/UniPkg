# UniPkg Roadmap

This document outlines the completed capabilities and planned future direction of **UniPkg (`unipkg`)** for the `.uni` package ecosystem.

> Items are subject to change based on UniHub ecosystem evolution. To suggest additions, open a [Discussion](https://github.com/snowdreamtech/UniPkg/discussions).

## ✅ Completed

- [x] **Manifest & Validation (`pkg/manifest`)** — parse and validate `manifest.toml` across `static`, `process`, `container`, and `plugin` runtimes
- [x] **Deterministic Packaging (`unipkg build`)** — reproducible `.uni` tar.gz archives with `.uniignore`, `SOURCE_DATE_EPOCH`, and `checksums.sha256`
- [x] **Project Scaffolding & Pre-flight (`unipkg init`, `unipkg validate`)** — standard `.uni` scaffolds (including `--with-bridge`) and non-packaging layout checks
- [x] **Cross-Platform Pure-Go Keygen & Key Info (`unipkg keygen`, `unipkg key info`)** — `ed25519` and `rsa` PGP keypair generation and key inspection without external `gpg`
- [x] **Signing, Notarization & Verification (`unipkg sign`, `unipkg notarize`, `unipkg verify`, `unipkg inspect`)** — PGP signing, official `notarization.asc` tickets (`--ticket-out` / `--ticket`), anti-traversal/symlink/SVG-XSS checks, and CI env var support (`UNIPKG_SIGN_KEY`, `UNIPKG_SIGN_PASSPHRASE`)
- [x] **CI/CD Action (`setup-unipkg`)** — GitHub Action supporting `npm`, `pip`, `release`, and `go` installation with caching

## 📅 Planned (Deferred / Future Follow-up)

### Short-term (CLI & Developer Experience)

- [ ] **Official Embedded Public Keys (`EmbeddedOfficialKeys`)** — inject SnowdreamTech official PGP public keys at build time via `.goreleaser.yaml` `ldflags` once official store keys are established
- [ ] **Package Diff (`unipkg diff <old.uni> <new.uni>`)** — compare `manifest.toml` (especially new permissions, `min_upgrade_version`), file changes, and size deltas between two `.uni` releases
- [ ] **Key Export (`unipkg key export <priv.asc>`)** — recover/export the armored public key from a private key file
- [ ] **Multi-Arch Process Build Overrides (`unipkg build --platform / --main`)** — simplify matrix CI builds for `process` packages across Linux/macOS/Windows

### Mid-term (Security & Template Ecosystem)

- [ ] **Revocation Feed CLI (`unipkg verify --revocation-feed`, `unipkg revoke-sign`)** — integrate signed `revocations.json` + `revocations.json.asc` checks into `unipkg verify` and provide tooling to sign advisory feeds
- [ ] **Starter Templates Integration (`unipkg init --template`)** — fetch full project templates from `unihub-starter-templates`

### Long-term (Self-Hosted Official Store Integration)

- [ ] **Store Index Generation (`unipkg index`)** — scan `.uni` artifacts and generate signed `repo-index.json` + `repo-index.json.asc` for the self-hosted official UniHub store
- [ ] **Store Submission (`unipkg publish`)** — authenticate and submit signed `.uni` packages to the self-hosted official store review/notarization pipeline

## 💬 Suggest a Feature

Open a [Feature Request](https://github.com/snowdreamtech/UniPkg/issues/new?template=feature_request.yml) or start a [Discussion](https://github.com/snowdreamtech/UniPkg/discussions/new?category=general).
