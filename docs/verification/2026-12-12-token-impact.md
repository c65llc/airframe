# Token impact verification

- **Status:** Core verified; visual-host verification in the dependent PR
- **Date:** 2026-12-12
- **Related:** #181

The report follows effective references, including composite parts and relative
colors, with deterministic shortest dependency chains. Regression tests cover
mode shadowing, cycles, empty results, platform filtering, invalid selectors,
context bounds and narrowing. CLI and WebAssembly results are compared.

Passed: `go test ./...`, `go vet ./...`, `make build wasm wasm-vet`, and
`CI=1 make web-test` (506 workspace unit tests, production and embed builds,
including size budgets). The focused impact functions have 97.6–100% statement
coverage under their regression tests; this is not a whole-project coverage claim.

Airframe has no `make ci` target. Its existing CI lanes are in
`.github/workflows/ci.yml`; no CI configuration was changed.

Not verified locally: Windows native builds, desktop bundles, VS Code Electron
integration, and the complete site/e2e suites. No designer-tool interoperability
is claimed by this change. Newly failing invariants are still reported by the
existing edit-preview lint delta, not predicted from a dependency alone.

The dependent visual explorer passed its production-browser acceptance test in
Chromium, WebKit and Firefox (3/3). The test checks mode-specific chains,
downstream consumer locations, empty contexts, opt-out behavior, zero axe
violations and zero CSP reports. The same page is embedded by the desktop and
VS Code hosts; their native-shell integration was not rerun locally.

Follow-up: the site build, static consistency/link/CSP checks and all 125 site
browser tests now pass locally. CI caught the missing `/llms.txt` usage flags;
these were updated. Running the full site suite also exposed an existing
macOS test-fixture problem: overriding userAgent did not override the host's
navigator.platform. The OS-selection tests now mock those signals consistently.
