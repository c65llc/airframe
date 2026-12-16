# Rename Token… verification

Part of #197. Puts `airframe rename` in the app, as **Rename…** in a token's inspector.

## What changed

- The wasm bridge has `rename` ({files, old, new, path}). It runs `rename.Codemod` over the files sent, as the CLI does without `--base`, and returns the plan (edits, moves, manual items), every file the CLI would write (changed sources, edited consumer files, rebuilt outputs that differ) and the colorsets left stale, split as the CLI splits them: ones holding only what airframe wrote (to delete by hand, since hosts delete nothing) and ones holding the user's files (to check, not delete). A refusal is a value with the CLI's message and diagnostics.
- The app's dialog previews the plan as the name is typed, writes through `applyEdit` (which replans over the files as they are at save time), holds manual items until the person checks "Rename anyway, and finish these by hand", and opens the renamed token's inspector after a save.
- The wasm brotli budget is now 2.2 MB: linking the rename planner took it from under 2.1 MB to 2.107 MB.

## Checked

- Go: bridge `TestRename` covers a clean rename (the result sent back builds with no changes), manual items, a reordering move, refusals (unknown, existing, a project that does not load) and bad arguments. `go test ./...` passes.
- web/core: `core.rename` gives exactly the files `airframe rename gap spacing` writes in a copy of testdata/consumers, byte for byte, and the CLI's refusal message.
- App unit: `test/unit/token-rename.test.ts` (changed-file set, path passed through, refusal messages, manual gating, summary and notice text). All 619 app unit tests pass; `pnpm lint` is clean.
- App e2e (Chromium): `e2e/rename.spec.ts` renames gap to spacing from the inspector and compares every changed file with the CLI's output; renames space-2 with manual items only after the checkbox; shows a refusal and keeps Rename disabled; axe finds nothing in the open dialog.

## Not verified

- The e2e spec was not run in Firefox or WebKit here (those browsers are not installed in this environment); CI runs them.
- The desktop app and the File System Access host were not exercised by hand; both write through the same `applyEdit` as the memory host.
- Stale colorsets are covered by bridge `TestRenameStaleColorsets` (one to delete, one kept for holding a foreign file, using the CLI's own ownership check, now `emit.SortStaleColorsets`) and the app's unit tests, not end to end in a browser. A dotfile the browser host does not read (such as Finder's `.DS_Store`) is not seen by the app, so it cannot mark a folder kept.
