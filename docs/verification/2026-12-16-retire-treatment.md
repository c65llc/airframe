# Retire Treatment… verification

Part of #197. Puts `airframe retire --treatment` in the app's Project menu.

## What changed

- `internal/treatment` plans a treatment's retirement: the entry appended to `retired.yaml` (kept formatting, spellings grouped by adapter in the order given), the reload check, and the uses `retired-used` will report. It is the code `internal/cli/retire.go` ran inline, moved so the CLI and the wasm bridge share it; the CLI's messages and output are unchanged.
- The wasm bridge has `retireTreatment` ({files, id, spellings, ruling, marker}); refusals are values.
- The app's dialog takes the id, spellings (adapter and pattern rows), ruling and marker, previews the uses, and writes `retired.yaml` through `applyEdit`, which replans over the files as they are at save time.

## Checked

- Go: `internal/treatment` tests (spelling parsing, the written entry byte for byte, appending, refusals including an id the schema rejects and a `retired.yaml` that is not a list), bridge `TestRetireTreatment`, and the CLI's existing retire tests unchanged and passing.
- web/core: `core.retireTreatment` gives exactly the `retired.yaml` the CLI writes, and each use it lists is in the CLI's report.
- App unit: `test/unit/treatment-retire.test.ts` and the shell-adapter menu test; all 618 app unit tests pass; `pnpm lint` is clean.
- App e2e (Chromium): `e2e/retire-treatment.spec.ts` retires a treatment from the project menu, compares `retired.yaml` with the CLI's, checks axe on the open dialog, and checks a second retirement of the same id is refused.

## Not verified

- Firefox and WebKit e2e were not run here (not installed in this environment); CI runs them.
- The desktop app's native menu entry was not opened by hand; it comes from the same command list as the toolbar menu.
