# Changelog

## [0.5.0](https://github.com/snowdreamtech/UniPkg/compare/v0.4.0...v0.5.0) (2027-01-01)


### 🚀 Features

* align with template dev and retain python and golang toolchains ([8236880](https://github.com/snowdreamtech/UniPkg/commit/82368805fb662ab53864f787121e6e3b56dddcd6))
* align with template dev and retain unigo configs ([f2702f3](https://github.com/snowdreamtech/UniPkg/commit/f2702f38d105ae550b932c9d11750ace65c15b7e))
* initial release of snowdreamtech project template powered by unirtm ([24e923b](https://github.com/snowdreamtech/UniPkg/commit/24e923b5e147ea84e68241c21d75ab6ef2940f1a))
* initialize UniPkg from UniGo template and port .uni packaging engine ([2b1041f](https://github.com/snowdreamtech/UniPkg/commit/2b1041f8e1cf9bd467200c706f898aa96f94d022))
* **pkg:** add --ticket verification and key info subcommand ([95b365e](https://github.com/snowdreamtech/UniPkg/commit/95b365e86f8d1d513454861bc8382a85f8753c80))
* **pkg:** add ed25519 keygen, sign, validate commands and env signing support ([3ed9580](https://github.com/snowdreamtech/UniPkg/commit/3ed9580351c62aa168f6f2e185b79d3dfe30e251))
* **pkg:** add notarization.asc support and unipkg notarize command ([a71c6d0](https://github.com/snowdreamtech/UniPkg/commit/a71c6d0db3e6a2e66e2995237d4b80de25810194))
* **toolchain:** isolate heavy CI tools into .unirtm.ci.toml overlay ([f88d680](https://github.com/snowdreamtech/UniPkg/commit/f88d680a0dd9873312c76ae07e441352ef91e08e))


### 🐛 Bug Fixes

* **deps:** bump github.com/klauspost/compress to 1.20.2 to fix GO-2026-6865 ([f6bf8bf](https://github.com/snowdreamtech/UniPkg/commit/f6bf8bf0f6d75c6c4e87a7699e3120c510ea5c0f))
* **deps:** upgrade golang.org/x/net to v0.64.0 ([9657c78](https://github.com/snowdreamtech/UniPkg/commit/9657c78981b6028f055a86d4723b450792983d2e))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([21d82d1](https://github.com/snowdreamtech/UniPkg/commit/21d82d1bac8dde819ef1ba95b80747207bd1fb5f))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([076cb8c](https://github.com/snowdreamtech/UniPkg/commit/076cb8c8686969f93567963b89238c3c13d4fa97))
* **docker:** keep Go pkg/ directory in docker build context ([2331f2f](https://github.com/snowdreamtech/UniPkg/commit/2331f2fa8adcc4df67782bc01705e128737c69f9))
* **lint:** migrate golangci-lint config to v2 format and resolve lint issues ([f911d4a](https://github.com/snowdreamtech/UniPkg/commit/f911d4aaf782f1fe87f8d595ff06f4ca3974fafe))
* **npm:** anchor /unipkg in .gitignore and track npm/unipkg package ([bb4fd40](https://github.com/snowdreamtech/UniPkg/commit/bb4fd40dc7fbc56562feaaacf2520469198ff86a))
* **npm:** auto-detect workflow environment and skip existing trust ([6a676c5](https://github.com/snowdreamtech/UniPkg/commit/6a676c547155fd5703a28c275d407e9a81569772))
* **npm:** avoid interactive hang in bootstrap and update package description ([3bd304c](https://github.com/snowdreamtech/UniPkg/commit/3bd304c25dd5bdf47bd4d775b150486cec7feb9d))
* **npm:** pass --allow-publish to npm trust github ([b8695c3](https://github.com/snowdreamtech/UniPkg/commit/b8695c3181574565f80af9392a398672902b4d27))
* **security:** bump golang.org/x/net to v0.62.0 and ignore unused crypto openpgp in osv-scanner ([0b8e325](https://github.com/snowdreamtech/UniPkg/commit/0b8e325b39723217d1a5317d3ff0ae29da57fd17))
* **toolchain:** align Go to 1.27.3, bump golangci-lint to v2.15.0 and exclude template links in lychee ([1b8d0b5](https://github.com/snowdreamtech/UniPkg/commit/1b8d0b58ca6e2c4a6e33c904ea6a654a630f111d))
* **toolchain:** align Go toolchain to 1.27.1 and harden typecheck exclusion ([2ad1aa5](https://github.com/snowdreamtech/UniPkg/commit/2ad1aa55d90e4ba1786c9fedf7ffd2261635d81b))


### 🛠 Refactoring

* **cmd:** split pkg subcommands into individual cmd files ([e5116ca](https://github.com/snowdreamtech/UniPkg/commit/e5116caa99313fc25aecb22f7f768b0eb7bd9393))


### 📖 Documentation

* **pkg:** document new unipkg commands and add CLI workflow tests ([4293593](https://github.com/snowdreamtech/UniPkg/commit/4293593fa2cf3b5f31a31d1543f6b1a1ea32aff5))
* **unirtm:** fix dead link in unirtm-configuration.md ([4739b04](https://github.com/snowdreamtech/UniPkg/commit/4739b04a552029f057ef2e0699f044f23d7d2fe1))
* update README with Zero-Footprint MCP architecture and UniRTM workflow ([814ad43](https://github.com/snowdreamtech/UniPkg/commit/814ad438d08f5cb48f4f0a255ca533721f2bb5a8))
* update ROADMAP.md with UniPkg status and future plans ([b4f6365](https://github.com/snowdreamtech/UniPkg/commit/b4f6365d97353d88aa05e3a7c8a782376c845be8))


### ♻️ Miscellaneous Chores

* **deps:** bump dompurify in /docs in the all-dependencies group ([45aeda5](https://github.com/snowdreamtech/UniPkg/commit/45aeda5442d82ce78a029fca4e1aafec83d90b23))
* **deps:** bump postcss in /docs in the all-dependencies group ([bbefbce](https://github.com/snowdreamtech/UniPkg/commit/bbefbcea5cd8adcc50f43efc140eda5e5f3a39ab))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([7f6e0ea](https://github.com/snowdreamtech/UniPkg/commit/7f6e0ea14d29f4ba21aa0dba9b2922ff30190334))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([b1536d5](https://github.com/snowdreamtech/UniPkg/commit/b1536d558b54f000fb99749c1e0dbece9deb889a))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([140f19f](https://github.com/snowdreamtech/UniPkg/commit/140f19f2b0600b6b37a98be6bdd557bf0f20166d))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([9c82837](https://github.com/snowdreamtech/UniPkg/commit/9c828372252d26877fc361fd2e93332e28c4bfc4))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([f09c8a6](https://github.com/snowdreamtech/UniPkg/commit/f09c8a61d800fa282c57d30ec28697e3f2ee9d9f))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([6b41b07](https://github.com/snowdreamtech/UniPkg/commit/6b41b078b24a0495f36f57d307722852f692d0c6))
* **deps:** bump vite in /docs in the all-dependencies group ([d82e459](https://github.com/snowdreamtech/UniPkg/commit/d82e4593038f11a664275e1a8a15462d2242098e))
* **deps:** pin dompurify to exact version ([c32cde7](https://github.com/snowdreamtech/UniPkg/commit/c32cde7fafcdf22fb600a0799ef7088f52c1e240))
* **deps:** remove commitlint tools and obsolete configs ([1aa1467](https://github.com/snowdreamtech/UniPkg/commit/1aa14677ad6db61d83c2f5eb6c782a51d036d07c))
* **deps:** sync dependabot config and unirtm toolchain ([4d66de0](https://github.com/snowdreamtech/UniPkg/commit/4d66de0a4f75526afa364d3c7c7142edc2138f25))
* **deps:** sync dependabot config and unirtm toolchain ([644c594](https://github.com/snowdreamtech/UniPkg/commit/644c5944633bbe92bf9d99e761af676e7aa83908))
* **deps:** sync dependabot config and unirtm toolchain ([00437ac](https://github.com/snowdreamtech/UniPkg/commit/00437aca3e6af8e8a043d3d8103e908f554156f2))
* **deps:** sync dependabot config and unirtm toolchain ([b670ccb](https://github.com/snowdreamtech/UniPkg/commit/b670ccbd078a7f858c817905799cb43c1dd8eebd))
* **deps:** sync dependabot config and unirtm toolchain ([e124d2e](https://github.com/snowdreamtech/UniPkg/commit/e124d2eae5b0451d21787b4dfdc9bd7729e239e0))
* **deps:** sync dependabot config and unirtm toolchain ([57785fc](https://github.com/snowdreamtech/UniPkg/commit/57785fc161176b9bea6562e1e7a1ddfc1824552b))
* **deps:** sync dependabot config and unirtm toolchain ([3685ed4](https://github.com/snowdreamtech/UniPkg/commit/3685ed4b8b1b703e6de3843f8d68beab20460b3b))
* **deps:** upgrade Go to 1.27.4 fixing net/http GO-2026-6859 vulnerability ([6ebc6bc](https://github.com/snowdreamtech/UniPkg/commit/6ebc6bc29c976feb53dac62edd789ce026bda031))
* merge upstream/dev into dev ([df50f7b](https://github.com/snowdreamtech/UniPkg/commit/df50f7b1bd53f622bde9ae2a0fff126f44b51774))
* **merge:** merge upstream/dev into dev ([9a11f2b](https://github.com/snowdreamtech/UniPkg/commit/9a11f2b88448c0957cbd8e8ebaedd2d762048d6d))
* release main ([c581c96](https://github.com/snowdreamtech/UniPkg/commit/c581c96bdb56570da94104667b701bd975058036))
* release main ([a12ca6e](https://github.com/snowdreamtech/UniPkg/commit/a12ca6e0ec1bb581c59bb5b1852662446affa578))
* release main ([cc977c8](https://github.com/snowdreamtech/UniPkg/commit/cc977c89a4c93a5ba3e38517312bcdad5ed52723))
* release main ([616bda9](https://github.com/snowdreamtech/UniPkg/commit/616bda918a8c2430b09156b9b9d2070d0f8ef5f8))
* release main ([01ad6a3](https://github.com/snowdreamtech/UniPkg/commit/01ad6a3152672be9f924d6112a2026828a2da650))
* release main ([81f9c17](https://github.com/snowdreamtech/UniPkg/commit/81f9c17f4eef489dadeefa0253ceb5e42d33bf42))
* release main ([e2927ee](https://github.com/snowdreamtech/UniPkg/commit/e2927ee6b0186af23b32c5e683a9b3a6f1518b85))
* release main ([0e42fd3](https://github.com/snowdreamtech/UniPkg/commit/0e42fd3ba7596e9b9e2b47621d2cc8aee582b67d))
* release main ([80422b3](https://github.com/snowdreamtech/UniPkg/commit/80422b3a7cc9968cab27a4d902ae9409083848a9))
* release main ([72bdaa7](https://github.com/snowdreamtech/UniPkg/commit/72bdaa77106e77ca67751f682df13af72b9c30df))
* remove template docs and cleanup configurations ([5684232](https://github.com/snowdreamtech/UniPkg/commit/5684232d35c267771140efaa1993f268ddac85fb))
* reset initial version to 0.1.0 for UniPkg ([e12f45f](https://github.com/snowdreamtech/UniPkg/commit/e12f45f60cb0145f42853f8507446d9923a95bff))
* **toolchain:** clean up obsolete runtime environment variables and documentation references ([b3b6f1b](https://github.com/snowdreamtech/UniPkg/commit/b3b6f1be9b820fa4f522cf86af71b721b3412803))
* **toolchain:** remove unused golang runtime, linters, and migrate shfmt to github ([10188a0](https://github.com/snowdreamtech/UniPkg/commit/10188a077477e79de264a16617f23c69107d0273))
* **toolchain:** remove unused python runtime, tools, and configuration ([a4b63d4](https://github.com/snowdreamtech/UniPkg/commit/a4b63d4103a59360856a2586bce2bbe52515db2f))
* **toolchain:** specify alias shfmt for github:mvdan/sh in config ([aef9f07](https://github.com/snowdreamtech/UniPkg/commit/aef9f074abaced3cc51063f4352df19aa6d03220))
* **toolchain:** upgrade go to 1.27.5 ([334a7b4](https://github.com/snowdreamtech/UniPkg/commit/334a7b42d2b13dfac493c3dcf3580dce4c930321))

## [0.4.0](https://github.com/snowdreamtech/UniPkg/compare/v0.3.0...v0.4.0) (2027-01-01)


### 🚀 Features

* align with template dev and retain python and golang toolchains ([8236880](https://github.com/snowdreamtech/UniPkg/commit/82368805fb662ab53864f787121e6e3b56dddcd6))
* align with template dev and retain unigo configs ([f2702f3](https://github.com/snowdreamtech/UniPkg/commit/f2702f38d105ae550b932c9d11750ace65c15b7e))
* initial release of snowdreamtech project template powered by unirtm ([24e923b](https://github.com/snowdreamtech/UniPkg/commit/24e923b5e147ea84e68241c21d75ab6ef2940f1a))
* initialize UniPkg from UniGo template and port .uni packaging engine ([2b1041f](https://github.com/snowdreamtech/UniPkg/commit/2b1041f8e1cf9bd467200c706f898aa96f94d022))
* **pkg:** add --ticket verification and key info subcommand ([95b365e](https://github.com/snowdreamtech/UniPkg/commit/95b365e86f8d1d513454861bc8382a85f8753c80))
* **pkg:** add ed25519 keygen, sign, validate commands and env signing support ([3ed9580](https://github.com/snowdreamtech/UniPkg/commit/3ed9580351c62aa168f6f2e185b79d3dfe30e251))
* **pkg:** add notarization.asc support and unipkg notarize command ([a71c6d0](https://github.com/snowdreamtech/UniPkg/commit/a71c6d0db3e6a2e66e2995237d4b80de25810194))
* **toolchain:** isolate heavy CI tools into .unirtm.ci.toml overlay ([f88d680](https://github.com/snowdreamtech/UniPkg/commit/f88d680a0dd9873312c76ae07e441352ef91e08e))


### 🐛 Bug Fixes

* **deps:** bump github.com/klauspost/compress to 1.20.2 to fix GO-2026-6865 ([f6bf8bf](https://github.com/snowdreamtech/UniPkg/commit/f6bf8bf0f6d75c6c4e87a7699e3120c510ea5c0f))
* **deps:** upgrade golang.org/x/net to v0.64.0 ([9657c78](https://github.com/snowdreamtech/UniPkg/commit/9657c78981b6028f055a86d4723b450792983d2e))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([21d82d1](https://github.com/snowdreamtech/UniPkg/commit/21d82d1bac8dde819ef1ba95b80747207bd1fb5f))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([076cb8c](https://github.com/snowdreamtech/UniPkg/commit/076cb8c8686969f93567963b89238c3c13d4fa97))
* **docker:** keep Go pkg/ directory in docker build context ([2331f2f](https://github.com/snowdreamtech/UniPkg/commit/2331f2fa8adcc4df67782bc01705e128737c69f9))
* **lint:** migrate golangci-lint config to v2 format and resolve lint issues ([f911d4a](https://github.com/snowdreamtech/UniPkg/commit/f911d4aaf782f1fe87f8d595ff06f4ca3974fafe))
* **npm:** anchor /unipkg in .gitignore and track npm/unipkg package ([bb4fd40](https://github.com/snowdreamtech/UniPkg/commit/bb4fd40dc7fbc56562feaaacf2520469198ff86a))
* **security:** bump golang.org/x/net to v0.62.0 and ignore unused crypto openpgp in osv-scanner ([0b8e325](https://github.com/snowdreamtech/UniPkg/commit/0b8e325b39723217d1a5317d3ff0ae29da57fd17))
* **toolchain:** align Go to 1.27.3, bump golangci-lint to v2.15.0 and exclude template links in lychee ([1b8d0b5](https://github.com/snowdreamtech/UniPkg/commit/1b8d0b58ca6e2c4a6e33c904ea6a654a630f111d))
* **toolchain:** align Go toolchain to 1.27.1 and harden typecheck exclusion ([2ad1aa5](https://github.com/snowdreamtech/UniPkg/commit/2ad1aa55d90e4ba1786c9fedf7ffd2261635d81b))


### 🛠 Refactoring

* **cmd:** split pkg subcommands into individual cmd files ([e5116ca](https://github.com/snowdreamtech/UniPkg/commit/e5116caa99313fc25aecb22f7f768b0eb7bd9393))


### 📖 Documentation

* **pkg:** document new unipkg commands and add CLI workflow tests ([4293593](https://github.com/snowdreamtech/UniPkg/commit/4293593fa2cf3b5f31a31d1543f6b1a1ea32aff5))
* **unirtm:** fix dead link in unirtm-configuration.md ([4739b04](https://github.com/snowdreamtech/UniPkg/commit/4739b04a552029f057ef2e0699f044f23d7d2fe1))
* update README with Zero-Footprint MCP architecture and UniRTM workflow ([814ad43](https://github.com/snowdreamtech/UniPkg/commit/814ad438d08f5cb48f4f0a255ca533721f2bb5a8))
* update ROADMAP.md with UniPkg status and future plans ([b4f6365](https://github.com/snowdreamtech/UniPkg/commit/b4f6365d97353d88aa05e3a7c8a782376c845be8))


### ♻️ Miscellaneous Chores

* **deps:** bump dompurify in /docs in the all-dependencies group ([45aeda5](https://github.com/snowdreamtech/UniPkg/commit/45aeda5442d82ce78a029fca4e1aafec83d90b23))
* **deps:** bump postcss in /docs in the all-dependencies group ([bbefbce](https://github.com/snowdreamtech/UniPkg/commit/bbefbcea5cd8adcc50f43efc140eda5e5f3a39ab))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([7f6e0ea](https://github.com/snowdreamtech/UniPkg/commit/7f6e0ea14d29f4ba21aa0dba9b2922ff30190334))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([b1536d5](https://github.com/snowdreamtech/UniPkg/commit/b1536d558b54f000fb99749c1e0dbece9deb889a))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([140f19f](https://github.com/snowdreamtech/UniPkg/commit/140f19f2b0600b6b37a98be6bdd557bf0f20166d))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([9c82837](https://github.com/snowdreamtech/UniPkg/commit/9c828372252d26877fc361fd2e93332e28c4bfc4))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([f09c8a6](https://github.com/snowdreamtech/UniPkg/commit/f09c8a61d800fa282c57d30ec28697e3f2ee9d9f))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([6b41b07](https://github.com/snowdreamtech/UniPkg/commit/6b41b078b24a0495f36f57d307722852f692d0c6))
* **deps:** bump vite in /docs in the all-dependencies group ([d82e459](https://github.com/snowdreamtech/UniPkg/commit/d82e4593038f11a664275e1a8a15462d2242098e))
* **deps:** pin dompurify to exact version ([c32cde7](https://github.com/snowdreamtech/UniPkg/commit/c32cde7fafcdf22fb600a0799ef7088f52c1e240))
* **deps:** remove commitlint tools and obsolete configs ([1aa1467](https://github.com/snowdreamtech/UniPkg/commit/1aa14677ad6db61d83c2f5eb6c782a51d036d07c))
* **deps:** sync dependabot config and unirtm toolchain ([4d66de0](https://github.com/snowdreamtech/UniPkg/commit/4d66de0a4f75526afa364d3c7c7142edc2138f25))
* **deps:** sync dependabot config and unirtm toolchain ([644c594](https://github.com/snowdreamtech/UniPkg/commit/644c5944633bbe92bf9d99e761af676e7aa83908))
* **deps:** sync dependabot config and unirtm toolchain ([00437ac](https://github.com/snowdreamtech/UniPkg/commit/00437aca3e6af8e8a043d3d8103e908f554156f2))
* **deps:** sync dependabot config and unirtm toolchain ([b670ccb](https://github.com/snowdreamtech/UniPkg/commit/b670ccbd078a7f858c817905799cb43c1dd8eebd))
* **deps:** sync dependabot config and unirtm toolchain ([e124d2e](https://github.com/snowdreamtech/UniPkg/commit/e124d2eae5b0451d21787b4dfdc9bd7729e239e0))
* **deps:** sync dependabot config and unirtm toolchain ([57785fc](https://github.com/snowdreamtech/UniPkg/commit/57785fc161176b9bea6562e1e7a1ddfc1824552b))
* **deps:** sync dependabot config and unirtm toolchain ([3685ed4](https://github.com/snowdreamtech/UniPkg/commit/3685ed4b8b1b703e6de3843f8d68beab20460b3b))
* **deps:** upgrade Go to 1.27.4 fixing net/http GO-2026-6859 vulnerability ([6ebc6bc](https://github.com/snowdreamtech/UniPkg/commit/6ebc6bc29c976feb53dac62edd789ce026bda031))
* merge upstream/dev into dev ([df50f7b](https://github.com/snowdreamtech/UniPkg/commit/df50f7b1bd53f622bde9ae2a0fff126f44b51774))
* **merge:** merge upstream/dev into dev ([9a11f2b](https://github.com/snowdreamtech/UniPkg/commit/9a11f2b88448c0957cbd8e8ebaedd2d762048d6d))
* release main ([a12ca6e](https://github.com/snowdreamtech/UniPkg/commit/a12ca6e0ec1bb581c59bb5b1852662446affa578))
* release main ([cc977c8](https://github.com/snowdreamtech/UniPkg/commit/cc977c89a4c93a5ba3e38517312bcdad5ed52723))
* release main ([616bda9](https://github.com/snowdreamtech/UniPkg/commit/616bda918a8c2430b09156b9b9d2070d0f8ef5f8))
* release main ([01ad6a3](https://github.com/snowdreamtech/UniPkg/commit/01ad6a3152672be9f924d6112a2026828a2da650))
* release main ([81f9c17](https://github.com/snowdreamtech/UniPkg/commit/81f9c17f4eef489dadeefa0253ceb5e42d33bf42))
* release main ([e2927ee](https://github.com/snowdreamtech/UniPkg/commit/e2927ee6b0186af23b32c5e683a9b3a6f1518b85))
* release main ([0e42fd3](https://github.com/snowdreamtech/UniPkg/commit/0e42fd3ba7596e9b9e2b47621d2cc8aee582b67d))
* release main ([80422b3](https://github.com/snowdreamtech/UniPkg/commit/80422b3a7cc9968cab27a4d902ae9409083848a9))
* release main ([72bdaa7](https://github.com/snowdreamtech/UniPkg/commit/72bdaa77106e77ca67751f682df13af72b9c30df))
* remove template docs and cleanup configurations ([5684232](https://github.com/snowdreamtech/UniPkg/commit/5684232d35c267771140efaa1993f268ddac85fb))
* reset initial version to 0.1.0 for UniPkg ([e12f45f](https://github.com/snowdreamtech/UniPkg/commit/e12f45f60cb0145f42853f8507446d9923a95bff))
* **toolchain:** clean up obsolete runtime environment variables and documentation references ([b3b6f1b](https://github.com/snowdreamtech/UniPkg/commit/b3b6f1be9b820fa4f522cf86af71b721b3412803))
* **toolchain:** remove unused golang runtime, linters, and migrate shfmt to github ([10188a0](https://github.com/snowdreamtech/UniPkg/commit/10188a077477e79de264a16617f23c69107d0273))
* **toolchain:** remove unused python runtime, tools, and configuration ([a4b63d4](https://github.com/snowdreamtech/UniPkg/commit/a4b63d4103a59360856a2586bce2bbe52515db2f))
* **toolchain:** specify alias shfmt for github:mvdan/sh in config ([aef9f07](https://github.com/snowdreamtech/UniPkg/commit/aef9f074abaced3cc51063f4352df19aa6d03220))
* **toolchain:** upgrade go to 1.27.5 ([334a7b4](https://github.com/snowdreamtech/UniPkg/commit/334a7b42d2b13dfac493c3dcf3580dce4c930321))

## [0.3.0](https://github.com/snowdreamtech/UniPkg/compare/v0.2.0...v0.3.0) (2027-01-01)


### 🚀 Features

* align with template dev and retain python and golang toolchains ([8236880](https://github.com/snowdreamtech/UniPkg/commit/82368805fb662ab53864f787121e6e3b56dddcd6))
* align with template dev and retain unigo configs ([f2702f3](https://github.com/snowdreamtech/UniPkg/commit/f2702f38d105ae550b932c9d11750ace65c15b7e))
* initial release of snowdreamtech project template powered by unirtm ([24e923b](https://github.com/snowdreamtech/UniPkg/commit/24e923b5e147ea84e68241c21d75ab6ef2940f1a))
* initialize UniPkg from UniGo template and port .uni packaging engine ([2b1041f](https://github.com/snowdreamtech/UniPkg/commit/2b1041f8e1cf9bd467200c706f898aa96f94d022))
* **pkg:** add --ticket verification and key info subcommand ([95b365e](https://github.com/snowdreamtech/UniPkg/commit/95b365e86f8d1d513454861bc8382a85f8753c80))
* **pkg:** add ed25519 keygen, sign, validate commands and env signing support ([3ed9580](https://github.com/snowdreamtech/UniPkg/commit/3ed9580351c62aa168f6f2e185b79d3dfe30e251))
* **pkg:** add notarization.asc support and unipkg notarize command ([a71c6d0](https://github.com/snowdreamtech/UniPkg/commit/a71c6d0db3e6a2e66e2995237d4b80de25810194))
* **toolchain:** isolate heavy CI tools into .unirtm.ci.toml overlay ([f88d680](https://github.com/snowdreamtech/UniPkg/commit/f88d680a0dd9873312c76ae07e441352ef91e08e))


### 🐛 Bug Fixes

* **deps:** bump github.com/klauspost/compress to 1.20.2 to fix GO-2026-6865 ([f6bf8bf](https://github.com/snowdreamtech/UniPkg/commit/f6bf8bf0f6d75c6c4e87a7699e3120c510ea5c0f))
* **deps:** upgrade golang.org/x/net to v0.64.0 ([9657c78](https://github.com/snowdreamtech/UniPkg/commit/9657c78981b6028f055a86d4723b450792983d2e))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([21d82d1](https://github.com/snowdreamtech/UniPkg/commit/21d82d1bac8dde819ef1ba95b80747207bd1fb5f))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([076cb8c](https://github.com/snowdreamtech/UniPkg/commit/076cb8c8686969f93567963b89238c3c13d4fa97))
* **docker:** keep Go pkg/ directory in docker build context ([2331f2f](https://github.com/snowdreamtech/UniPkg/commit/2331f2fa8adcc4df67782bc01705e128737c69f9))
* **lint:** migrate golangci-lint config to v2 format and resolve lint issues ([f911d4a](https://github.com/snowdreamtech/UniPkg/commit/f911d4aaf782f1fe87f8d595ff06f4ca3974fafe))
* **npm:** anchor /unipkg in .gitignore and track npm/unipkg package ([bb4fd40](https://github.com/snowdreamtech/UniPkg/commit/bb4fd40dc7fbc56562feaaacf2520469198ff86a))
* **security:** bump golang.org/x/net to v0.62.0 and ignore unused crypto openpgp in osv-scanner ([0b8e325](https://github.com/snowdreamtech/UniPkg/commit/0b8e325b39723217d1a5317d3ff0ae29da57fd17))
* **toolchain:** align Go to 1.27.3, bump golangci-lint to v2.15.0 and exclude template links in lychee ([1b8d0b5](https://github.com/snowdreamtech/UniPkg/commit/1b8d0b58ca6e2c4a6e33c904ea6a654a630f111d))
* **toolchain:** align Go toolchain to 1.27.1 and harden typecheck exclusion ([2ad1aa5](https://github.com/snowdreamtech/UniPkg/commit/2ad1aa55d90e4ba1786c9fedf7ffd2261635d81b))


### 🛠 Refactoring

* **cmd:** split pkg subcommands into individual cmd files ([e5116ca](https://github.com/snowdreamtech/UniPkg/commit/e5116caa99313fc25aecb22f7f768b0eb7bd9393))


### 📖 Documentation

* **pkg:** document new unipkg commands and add CLI workflow tests ([4293593](https://github.com/snowdreamtech/UniPkg/commit/4293593fa2cf3b5f31a31d1543f6b1a1ea32aff5))
* **unirtm:** fix dead link in unirtm-configuration.md ([4739b04](https://github.com/snowdreamtech/UniPkg/commit/4739b04a552029f057ef2e0699f044f23d7d2fe1))
* update README with Zero-Footprint MCP architecture and UniRTM workflow ([814ad43](https://github.com/snowdreamtech/UniPkg/commit/814ad438d08f5cb48f4f0a255ca533721f2bb5a8))
* update ROADMAP.md with UniPkg status and future plans ([b4f6365](https://github.com/snowdreamtech/UniPkg/commit/b4f6365d97353d88aa05e3a7c8a782376c845be8))


### ♻️ Miscellaneous Chores

* **deps:** bump dompurify in /docs in the all-dependencies group ([45aeda5](https://github.com/snowdreamtech/UniPkg/commit/45aeda5442d82ce78a029fca4e1aafec83d90b23))
* **deps:** bump postcss in /docs in the all-dependencies group ([bbefbce](https://github.com/snowdreamtech/UniPkg/commit/bbefbcea5cd8adcc50f43efc140eda5e5f3a39ab))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([7f6e0ea](https://github.com/snowdreamtech/UniPkg/commit/7f6e0ea14d29f4ba21aa0dba9b2922ff30190334))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([b1536d5](https://github.com/snowdreamtech/UniPkg/commit/b1536d558b54f000fb99749c1e0dbece9deb889a))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([140f19f](https://github.com/snowdreamtech/UniPkg/commit/140f19f2b0600b6b37a98be6bdd557bf0f20166d))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([9c82837](https://github.com/snowdreamtech/UniPkg/commit/9c828372252d26877fc361fd2e93332e28c4bfc4))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([f09c8a6](https://github.com/snowdreamtech/UniPkg/commit/f09c8a61d800fa282c57d30ec28697e3f2ee9d9f))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([6b41b07](https://github.com/snowdreamtech/UniPkg/commit/6b41b078b24a0495f36f57d307722852f692d0c6))
* **deps:** bump vite in /docs in the all-dependencies group ([d82e459](https://github.com/snowdreamtech/UniPkg/commit/d82e4593038f11a664275e1a8a15462d2242098e))
* **deps:** pin dompurify to exact version ([c32cde7](https://github.com/snowdreamtech/UniPkg/commit/c32cde7fafcdf22fb600a0799ef7088f52c1e240))
* **deps:** remove commitlint tools and obsolete configs ([1aa1467](https://github.com/snowdreamtech/UniPkg/commit/1aa14677ad6db61d83c2f5eb6c782a51d036d07c))
* **deps:** sync dependabot config and unirtm toolchain ([4d66de0](https://github.com/snowdreamtech/UniPkg/commit/4d66de0a4f75526afa364d3c7c7142edc2138f25))
* **deps:** sync dependabot config and unirtm toolchain ([644c594](https://github.com/snowdreamtech/UniPkg/commit/644c5944633bbe92bf9d99e761af676e7aa83908))
* **deps:** sync dependabot config and unirtm toolchain ([00437ac](https://github.com/snowdreamtech/UniPkg/commit/00437aca3e6af8e8a043d3d8103e908f554156f2))
* **deps:** sync dependabot config and unirtm toolchain ([b670ccb](https://github.com/snowdreamtech/UniPkg/commit/b670ccbd078a7f858c817905799cb43c1dd8eebd))
* **deps:** sync dependabot config and unirtm toolchain ([e124d2e](https://github.com/snowdreamtech/UniPkg/commit/e124d2eae5b0451d21787b4dfdc9bd7729e239e0))
* **deps:** sync dependabot config and unirtm toolchain ([57785fc](https://github.com/snowdreamtech/UniPkg/commit/57785fc161176b9bea6562e1e7a1ddfc1824552b))
* **deps:** sync dependabot config and unirtm toolchain ([3685ed4](https://github.com/snowdreamtech/UniPkg/commit/3685ed4b8b1b703e6de3843f8d68beab20460b3b))
* **deps:** upgrade Go to 1.27.4 fixing net/http GO-2026-6859 vulnerability ([6ebc6bc](https://github.com/snowdreamtech/UniPkg/commit/6ebc6bc29c976feb53dac62edd789ce026bda031))
* merge upstream/dev into dev ([df50f7b](https://github.com/snowdreamtech/UniPkg/commit/df50f7b1bd53f622bde9ae2a0fff126f44b51774))
* **merge:** merge upstream/dev into dev ([9a11f2b](https://github.com/snowdreamtech/UniPkg/commit/9a11f2b88448c0957cbd8e8ebaedd2d762048d6d))
* release main ([cc977c8](https://github.com/snowdreamtech/UniPkg/commit/cc977c89a4c93a5ba3e38517312bcdad5ed52723))
* release main ([616bda9](https://github.com/snowdreamtech/UniPkg/commit/616bda918a8c2430b09156b9b9d2070d0f8ef5f8))
* release main ([01ad6a3](https://github.com/snowdreamtech/UniPkg/commit/01ad6a3152672be9f924d6112a2026828a2da650))
* release main ([81f9c17](https://github.com/snowdreamtech/UniPkg/commit/81f9c17f4eef489dadeefa0253ceb5e42d33bf42))
* release main ([e2927ee](https://github.com/snowdreamtech/UniPkg/commit/e2927ee6b0186af23b32c5e683a9b3a6f1518b85))
* release main ([0e42fd3](https://github.com/snowdreamtech/UniPkg/commit/0e42fd3ba7596e9b9e2b47621d2cc8aee582b67d))
* release main ([80422b3](https://github.com/snowdreamtech/UniPkg/commit/80422b3a7cc9968cab27a4d902ae9409083848a9))
* release main ([72bdaa7](https://github.com/snowdreamtech/UniPkg/commit/72bdaa77106e77ca67751f682df13af72b9c30df))
* remove template docs and cleanup configurations ([5684232](https://github.com/snowdreamtech/UniPkg/commit/5684232d35c267771140efaa1993f268ddac85fb))
* reset initial version to 0.1.0 for UniPkg ([e12f45f](https://github.com/snowdreamtech/UniPkg/commit/e12f45f60cb0145f42853f8507446d9923a95bff))
* **toolchain:** clean up obsolete runtime environment variables and documentation references ([b3b6f1b](https://github.com/snowdreamtech/UniPkg/commit/b3b6f1be9b820fa4f522cf86af71b721b3412803))
* **toolchain:** remove unused golang runtime, linters, and migrate shfmt to github ([10188a0](https://github.com/snowdreamtech/UniPkg/commit/10188a077477e79de264a16617f23c69107d0273))
* **toolchain:** remove unused python runtime, tools, and configuration ([a4b63d4](https://github.com/snowdreamtech/UniPkg/commit/a4b63d4103a59360856a2586bce2bbe52515db2f))
* **toolchain:** specify alias shfmt for github:mvdan/sh in config ([aef9f07](https://github.com/snowdreamtech/UniPkg/commit/aef9f074abaced3cc51063f4352df19aa6d03220))
* **toolchain:** upgrade go to 1.27.5 ([334a7b4](https://github.com/snowdreamtech/UniPkg/commit/334a7b42d2b13dfac493c3dcf3580dce4c930321))

## [0.2.0](https://github.com/snowdreamtech/UniPkg/compare/v0.1.0...v0.2.0) (2026-12-31)


### 🚀 Features

* align with template dev and retain python and golang toolchains ([8236880](https://github.com/snowdreamtech/UniPkg/commit/82368805fb662ab53864f787121e6e3b56dddcd6))
* align with template dev and retain unigo configs ([f2702f3](https://github.com/snowdreamtech/UniPkg/commit/f2702f38d105ae550b932c9d11750ace65c15b7e))
* initial release of snowdreamtech project template powered by unirtm ([24e923b](https://github.com/snowdreamtech/UniPkg/commit/24e923b5e147ea84e68241c21d75ab6ef2940f1a))
* initialize UniPkg from UniGo template and port .uni packaging engine ([2b1041f](https://github.com/snowdreamtech/UniPkg/commit/2b1041f8e1cf9bd467200c706f898aa96f94d022))
* **pkg:** add --ticket verification and key info subcommand ([95b365e](https://github.com/snowdreamtech/UniPkg/commit/95b365e86f8d1d513454861bc8382a85f8753c80))
* **pkg:** add ed25519 keygen, sign, validate commands and env signing support ([3ed9580](https://github.com/snowdreamtech/UniPkg/commit/3ed9580351c62aa168f6f2e185b79d3dfe30e251))
* **pkg:** add notarization.asc support and unipkg notarize command ([a71c6d0](https://github.com/snowdreamtech/UniPkg/commit/a71c6d0db3e6a2e66e2995237d4b80de25810194))
* **toolchain:** isolate heavy CI tools into .unirtm.ci.toml overlay ([f88d680](https://github.com/snowdreamtech/UniPkg/commit/f88d680a0dd9873312c76ae07e441352ef91e08e))


### 🐛 Bug Fixes

* **deps:** bump github.com/klauspost/compress to 1.20.2 to fix GO-2026-6865 ([f6bf8bf](https://github.com/snowdreamtech/UniPkg/commit/f6bf8bf0f6d75c6c4e87a7699e3120c510ea5c0f))
* **deps:** upgrade golang.org/x/net to v0.64.0 ([9657c78](https://github.com/snowdreamtech/UniPkg/commit/9657c78981b6028f055a86d4723b450792983d2e))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([21d82d1](https://github.com/snowdreamtech/UniPkg/commit/21d82d1bac8dde819ef1ba95b80747207bd1fb5f))
* **devcontainer:** use posix if statement in logging functions to avoid SC2015 ([076cb8c](https://github.com/snowdreamtech/UniPkg/commit/076cb8c8686969f93567963b89238c3c13d4fa97))
* **lint:** migrate golangci-lint config to v2 format and resolve lint issues ([f911d4a](https://github.com/snowdreamtech/UniPkg/commit/f911d4aaf782f1fe87f8d595ff06f4ca3974fafe))
* **security:** bump golang.org/x/net to v0.62.0 and ignore unused crypto openpgp in osv-scanner ([0b8e325](https://github.com/snowdreamtech/UniPkg/commit/0b8e325b39723217d1a5317d3ff0ae29da57fd17))
* **toolchain:** align Go to 1.27.3, bump golangci-lint to v2.15.0 and exclude template links in lychee ([1b8d0b5](https://github.com/snowdreamtech/UniPkg/commit/1b8d0b58ca6e2c4a6e33c904ea6a654a630f111d))
* **toolchain:** align Go toolchain to 1.27.1 and harden typecheck exclusion ([2ad1aa5](https://github.com/snowdreamtech/UniPkg/commit/2ad1aa55d90e4ba1786c9fedf7ffd2261635d81b))


### 🛠 Refactoring

* **cmd:** split pkg subcommands into individual cmd files ([e5116ca](https://github.com/snowdreamtech/UniPkg/commit/e5116caa99313fc25aecb22f7f768b0eb7bd9393))


### 📖 Documentation

* **pkg:** document new unipkg commands and add CLI workflow tests ([4293593](https://github.com/snowdreamtech/UniPkg/commit/4293593fa2cf3b5f31a31d1543f6b1a1ea32aff5))
* **unirtm:** fix dead link in unirtm-configuration.md ([4739b04](https://github.com/snowdreamtech/UniPkg/commit/4739b04a552029f057ef2e0699f044f23d7d2fe1))
* update README with Zero-Footprint MCP architecture and UniRTM workflow ([814ad43](https://github.com/snowdreamtech/UniPkg/commit/814ad438d08f5cb48f4f0a255ca533721f2bb5a8))
* update ROADMAP.md with UniPkg status and future plans ([b4f6365](https://github.com/snowdreamtech/UniPkg/commit/b4f6365d97353d88aa05e3a7c8a782376c845be8))


### ♻️ Miscellaneous Chores

* **deps:** bump dompurify in /docs in the all-dependencies group ([45aeda5](https://github.com/snowdreamtech/UniPkg/commit/45aeda5442d82ce78a029fca4e1aafec83d90b23))
* **deps:** bump postcss in /docs in the all-dependencies group ([bbefbce](https://github.com/snowdreamtech/UniPkg/commit/bbefbcea5cd8adcc50f43efc140eda5e5f3a39ab))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([7f6e0ea](https://github.com/snowdreamtech/UniPkg/commit/7f6e0ea14d29f4ba21aa0dba9b2922ff30190334))
* **deps:** bump the all-dependencies group in /docs with 2 updates ([b1536d5](https://github.com/snowdreamtech/UniPkg/commit/b1536d558b54f000fb99749c1e0dbece9deb889a))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([140f19f](https://github.com/snowdreamtech/UniPkg/commit/140f19f2b0600b6b37a98be6bdd557bf0f20166d))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([9c82837](https://github.com/snowdreamtech/UniPkg/commit/9c828372252d26877fc361fd2e93332e28c4bfc4))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([f09c8a6](https://github.com/snowdreamtech/UniPkg/commit/f09c8a61d800fa282c57d30ec28697e3f2ee9d9f))
* **deps:** bump the all-dependencies group in /docs with 3 updates ([6b41b07](https://github.com/snowdreamtech/UniPkg/commit/6b41b078b24a0495f36f57d307722852f692d0c6))
* **deps:** bump vite in /docs in the all-dependencies group ([d82e459](https://github.com/snowdreamtech/UniPkg/commit/d82e4593038f11a664275e1a8a15462d2242098e))
* **deps:** pin dompurify to exact version ([c32cde7](https://github.com/snowdreamtech/UniPkg/commit/c32cde7fafcdf22fb600a0799ef7088f52c1e240))
* **deps:** remove commitlint tools and obsolete configs ([1aa1467](https://github.com/snowdreamtech/UniPkg/commit/1aa14677ad6db61d83c2f5eb6c782a51d036d07c))
* **deps:** sync dependabot config and unirtm toolchain ([4d66de0](https://github.com/snowdreamtech/UniPkg/commit/4d66de0a4f75526afa364d3c7c7142edc2138f25))
* **deps:** sync dependabot config and unirtm toolchain ([644c594](https://github.com/snowdreamtech/UniPkg/commit/644c5944633bbe92bf9d99e761af676e7aa83908))
* **deps:** sync dependabot config and unirtm toolchain ([00437ac](https://github.com/snowdreamtech/UniPkg/commit/00437aca3e6af8e8a043d3d8103e908f554156f2))
* **deps:** sync dependabot config and unirtm toolchain ([b670ccb](https://github.com/snowdreamtech/UniPkg/commit/b670ccbd078a7f858c817905799cb43c1dd8eebd))
* **deps:** sync dependabot config and unirtm toolchain ([e124d2e](https://github.com/snowdreamtech/UniPkg/commit/e124d2eae5b0451d21787b4dfdc9bd7729e239e0))
* **deps:** sync dependabot config and unirtm toolchain ([57785fc](https://github.com/snowdreamtech/UniPkg/commit/57785fc161176b9bea6562e1e7a1ddfc1824552b))
* **deps:** sync dependabot config and unirtm toolchain ([3685ed4](https://github.com/snowdreamtech/UniPkg/commit/3685ed4b8b1b703e6de3843f8d68beab20460b3b))
* **deps:** upgrade Go to 1.27.4 fixing net/http GO-2026-6859 vulnerability ([6ebc6bc](https://github.com/snowdreamtech/UniPkg/commit/6ebc6bc29c976feb53dac62edd789ce026bda031))
* merge upstream/dev into dev ([df50f7b](https://github.com/snowdreamtech/UniPkg/commit/df50f7b1bd53f622bde9ae2a0fff126f44b51774))
* **merge:** merge upstream/dev into dev ([9a11f2b](https://github.com/snowdreamtech/UniPkg/commit/9a11f2b88448c0957cbd8e8ebaedd2d762048d6d))
* release main ([616bda9](https://github.com/snowdreamtech/UniPkg/commit/616bda918a8c2430b09156b9b9d2070d0f8ef5f8))
* release main ([01ad6a3](https://github.com/snowdreamtech/UniPkg/commit/01ad6a3152672be9f924d6112a2026828a2da650))
* release main ([81f9c17](https://github.com/snowdreamtech/UniPkg/commit/81f9c17f4eef489dadeefa0253ceb5e42d33bf42))
* release main ([e2927ee](https://github.com/snowdreamtech/UniPkg/commit/e2927ee6b0186af23b32c5e683a9b3a6f1518b85))
* release main ([0e42fd3](https://github.com/snowdreamtech/UniPkg/commit/0e42fd3ba7596e9b9e2b47621d2cc8aee582b67d))
* release main ([80422b3](https://github.com/snowdreamtech/UniPkg/commit/80422b3a7cc9968cab27a4d902ae9409083848a9))
* release main ([72bdaa7](https://github.com/snowdreamtech/UniPkg/commit/72bdaa77106e77ca67751f682df13af72b9c30df))
* remove template docs and cleanup configurations ([5684232](https://github.com/snowdreamtech/UniPkg/commit/5684232d35c267771140efaa1993f268ddac85fb))
* reset initial version to 0.1.0 for UniPkg ([e12f45f](https://github.com/snowdreamtech/UniPkg/commit/e12f45f60cb0145f42853f8507446d9923a95bff))
* **toolchain:** clean up obsolete runtime environment variables and documentation references ([b3b6f1b](https://github.com/snowdreamtech/UniPkg/commit/b3b6f1be9b820fa4f522cf86af71b721b3412803))
* **toolchain:** remove unused golang runtime, linters, and migrate shfmt to github ([10188a0](https://github.com/snowdreamtech/UniPkg/commit/10188a077477e79de264a16617f23c69107d0273))
* **toolchain:** remove unused python runtime, tools, and configuration ([a4b63d4](https://github.com/snowdreamtech/UniPkg/commit/a4b63d4103a59360856a2586bce2bbe52515db2f))
* **toolchain:** specify alias shfmt for github:mvdan/sh in config ([aef9f07](https://github.com/snowdreamtech/UniPkg/commit/aef9f074abaced3cc51063f4352df19aa6d03220))
* **toolchain:** upgrade go to 1.27.5 ([334a7b4](https://github.com/snowdreamtech/UniPkg/commit/334a7b42d2b13dfac493c3dcf3580dce4c930321))

## Changelog

All notable changes to **UniPkg** will be documented in this file.
