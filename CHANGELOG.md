# Changelog


## [Unreleased]

## [0.4.3] - 2026-11-30

### Changed

- `fieldcrypt` is now a deprecated compatibility alias that forwards to `github.com/andywang2011/go-crypto/field`. Prefer importing `go-crypto/field` directly.
- Pin `github.com/andywang2011/go-crypto@v0.2.0` and `github.com/andywang2011/go-libs@v0.2.2` in `go.mod` / `go.sum` (removes the temporary `replace => ../go-crypto`).

## [0.4.2] - 2026-11-29

### Changed

- Changelog-only tag; `go.mod` was not updated. Use `v0.4.3` instead.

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
