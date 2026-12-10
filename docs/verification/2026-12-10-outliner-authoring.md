# Outliner token and variation authoring

Related: #106 and c65llc/corten#9.

Token forms now expose widget ownership and native emitted names alongside the existing
writable fields. Every configured single-axis context is available without a source
edit; the variation chooser adds combined contexts, previews their saved effective
values, and focuses their override field. Clearing an override restores inheritance.
Preview/save continue through the core's existing conflict-protected edit protocol.

Verified with Node 24 and the locked pnpm workspace:

- New failing unit regressions preceded implementation; all 17 edit-form tests pass.
- Workspace lint/build/test pass: 51 core, 330 app and 68 VS Code unit tests.
- Existing editing plus outliner round-trip browser suites: 27 passed across Chromium,
  WebKit and Firefox; 3 existing platform-specific skips (not added by this change).
- The outliner fixture edits a native Kotlin name and a combined appearance/density
  value, previews generated Swift/Kotlin output, saves, reopens and removes the override
  without losing the shared value or native name. Accessibility checks pass.
- `go vet ./...`, `go test ./...` and `make wasm-vet` pass. This repo has no `make ci`.

Not verified: the full browser suite, native Tauri app or VS Code integration host.
Component inventory editing already exists; richer typed component contracts and
creation of new configuration axes remain outside this focused token-form change.
