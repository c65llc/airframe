# Extract Patterns… verification

Part of #197. Puts `airframe extract` in the app's Project menu.

## What changed

- `internal/lint/rules_comps.go`: `Extract` builds the report `airframe extract --json` prints (board, patterns with `modelled`, problems), moved out of `internal/cli/extract.go` so the CLI and the wasm bridge share it. `CompBoards` lists the HTML boards the `comps:` globs match, and `IsHTMLBoard` is the `.html`/`.htm` check the CLI, the rule and the bridge share.
- `internal/extract`: `SheetPath` (the path resolution `LocalSheets` did) and `LinkedSheets` (the hrefs a board links). The bridge's scope uses them so the app also reads the stylesheets a comps board links, wherever they sit in the project; before, the app's `comp-pattern-unmodelled` and extract saw only a board's `<style>` blocks.
- The wasm bridge has `extract`: with `files` it lists the comps boards; with a `board` it adds that board's report. A board outside the project root, a non-HTML file or a missing file is refused with a message that names it.
- The app's dialog (Project menu, Extract Patterns…) picks a board, shows each pattern's header and a table of its properties with what each reads, and closes when another project opens. It writes nothing.

## Checked

- Go: `TestExtractShouldListTheBoardsPatternsWithWhatModelsThem` (lint), the bridge tests in `internal/wasmbridge/extract_test.go` (100% of `runExtract`), `TestScopeReadsTheSheetsACompsBoardLinks` (a linked sheet in another folder is read; a remote or missing one is reported as the CLI reports it), `internal/extract` sheet tests, and the CLI extract tests unchanged and passing after the move.
- web/core: the client's report for the comp-pattern-unmodelled self-test fixture equals `airframe extract --json` for the same board.
- App: `test/unit/pattern-extract.test.ts` checks the header and "reads" text match the CLI's wording; the shell-adapter test covers the menu entry; `e2e/extract-patterns.spec.ts` (Chromium) opens the dialog, reads a board's patterns, switches boards, runs axe, checks the empty state and the close on project switch. `pnpm lint` is clean.

## Not verified

- The e2e test ran in Chromium only, not Firefox or WebKit, and not in the desktop app.
- Very large boards were not timed.
- A symlinked stylesheet: the browser hosts cannot see links, so the app reads what the link points to where the CLI refuses it.
