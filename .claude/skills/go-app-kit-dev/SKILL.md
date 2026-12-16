---
name: go-app-kit-dev
description: >-
  Modify, extend, or fix the go-app-kit library (Gin HTTP service foundation:
  core.Context, errcode, middleware, lifecycle, bootstrap module, Module
  interface). Use when the user asks to change go-app-kit itself or when a
  demo-admin-api / demo-app-api defect traces back to kit behavior. Not for
  writing demo-* business code that merely uses the kit.
---

# Working on the go-app-kit library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- **The widest blast radius**: demo-admin-api and demo-app-api depend on all of it — the `core.Context` response contract, `errcode.AsErrCode`, `Module`, and the middleware. Grep the demo callers and list the affected files before changing anything.
- Outside the nested `bootstrap` and `bootstrap/nacos` modules, which may read env and use viper (Nacos only in `bootstrap/nacos`): no viper, no environment reads, no Fatal, no package-level mutable state.
- Never define or test an environment name. Express environment differences as explicit options, such as `core.WithErrorDetail` or `bootstrap.LoadOptions.Validate`.
- Never import demo-*. Never push a business error code into `errcode`: nothing beyond the generic Web* and Lib* codes belongs there.
- The `Success` / `Fail` / `FailWithErrCode` response structure, the `Module` interface and the `AsErrCode` semantics are contracts with demo. Changing one is a breaking change → CHANGELOG plus a major version, then ask the maintainer to tag.
- Multi-package documentation ownership: the API lives in each subpackage's `doc.go`, and the README lists only subpackage links.

## Procedure

1. Find the subpackage (`go doc ./core` and so on) and read the constraints in its `doc.go`. Decide first whether this is a kit defect or a demo usage problem.
2. Implement, with tests per subpackage: middleware uses gin's httptest; `bootstrap` covers the Validator, source merging and reload; `bootstrap/nacos` uses a fake Client.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step. For a behaviour change, assess the call sites in both demo APIs.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag, and spell out what the demo side needs to adapt.

## Done checklist

- [ ] The affected demo callers are listed
- [ ] A contract change is marked breaking, with a major version recommended
- [ ] Tests and documentation are in step, and a tag has been requested
