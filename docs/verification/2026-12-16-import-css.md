# Import CSS verification

Part of #197 (`import css`: **File → Import CSS…**). Adds `importer.PlanCSS` and
`importer.CSSLeftovers`, which the CLI now runs through, the bridge's `importCSS`, and
an Import CSS… dialog in the app.

## Verified

- `importer.PlanCSS` (100% covered): a clean import is proved equivalent and gives the
  token files; import errors stop before the check; a failed check says whether it
  compared ("not equivalent") or could not ("check errors"). `CSSLeftovers` names the
  existing and stale targets and passes a stat error through.
- The CLI's output is unchanged: all `cmd/airframe/testdata/script/import_*.txtar`
  scripts and `internal/cli` tests pass.
- Bridge (`internal/wasmbridge/importcss_test.go`, 100% covered): plans the fixture,
  names existing targets, reports findings with no files, refuses an empty pick or a
  missing `airframe.yaml`; keeps the picked order so a later sheet wins, and refuses an
  order that does not name each sheet once.
- Through the real wasm worker, `importCSS` gives the files `bin/airframe import css`
  writes for `testdata/import`, byte for byte, and its summary line
  (`web/core/test/core.test.ts`); with two sheets declaring one property, the order
  given matches the CLI's argument order. The wasm brotli budget is now 2.2 MB (2.108 MB with
  the importer linked).
- App unit tests (`test/unit/css-import.test.ts`): stylesheets are read by name and
  refused over 1 MB each or 2 MB in all, or when two share a name, and keep the order
  picked; an import with errors, a stale file or files
  to replace (until Replace is ticked) is not written, with the step to take; only the
  changed token files are written; the notices. The File menu offers Import CSS…
  (`shell-adapter.test.ts`). All 639 app unit tests pass; `pnpm lint` clean.
- e2e (`e2e/import-css.spec.ts`, Chromium): the dialog passes axe and writes exactly
  what the CLI writes; a stylesheet with errors lists its findings and cannot be
  imported; existing token files need Replace; the dialog closes when another project
  opens.

## Not verified

- The desktop app was not run by hand (the file input in its webview was not tried).
- `--force` removing a stale file is not offered: the app never deletes files, so it
  refuses and names the file and the CLI command.
- `import tokens-studio` is not part of this change.
- A slow read superseded by a newer pick (the dialog ignores it) has no automated
  test; the guard is a pick counter in `ImportCSS.tsx`.
- Firefox and WebKit e2e lanes were not run locally.
