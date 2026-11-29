# Changelog


## [{ver}] - 2026-11-29

### Added

- AI agent scaffolding
- Bump go-i18n/go-libs/go-logging/go-nacos patch tags.
- Bump go-i18n/go-libs/go-logging/go-nacos patch tags. (CLAUDE.md, AGENTS.md, .claude skill, .agents, .cursor rule).

## [0.4.0] - 2026-11-28

### Added

- `fieldcrypt.KeyProvider` with `LocalKEKProvider` for envelope encryption.
- Envelope ciphertext prefix `env1:` (random DEK wrapped by KEK); legacy `v1:`/`vN:` labels still decrypt when Keys are configured.

### Changed

- When `Config.KeyProvider` is set, `Encrypt` writes `env1:` blobs; without a provider, behaviour remains key-versioned AES-GCM.
- Go toolchain floor `1.27.4` (govulncheck / GO-2026-6859).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).


## [0.1.0]

- Initial release: Gin `core.Context`, shared errcodes, middleware stack, bootstrap/config loaders, logging and fieldcrypt helpers.
