# Export Specimen Sheets verification

Part of #197 (`specimen --out`: **Export Specimen…**). Adds the bridge's
`exportSpecimen` and a Project menu command, **Export Specimen Sheets**, that writes
what `airframe specimen` writes.

## Verified

- `exportSpecimen` returns every sheet `specimen.Render` gives, at
  `<content>/generated/specimen/`, refuses a path outside the project, and returns no
  files and the findings for a project that does not load (`internal/wasmbridge`).
- Through the real wasm worker, the sheets equal, file for file and byte for byte,
  what `bin/airframe specimen` writes on `testdata/consumers` (`web/core/test/core.test.ts`).
- App unit tests (`test/unit/specimen-export.test.ts`): the command is in the Project
  menu, changed sheets are written and the notice says where, a view-only folder keeps
  only the changed sheets for download, a project with errors writes nothing and says
  why, a late result after switching projects is dropped, a core failure says what to
  retry. All 622 app unit tests and 55 core tests pass; `pnpm lint` clean.
- Docs: `docs/guides/app.md` and `docs/guides/desktop.md`.

## Not verified

- No e2e drives the menu; the e2e lanes were not run locally (CI runs them).
- The desktop app was not run by hand. Its writer already takes
  `<content>/generated/` (Export for Figma writes there).
- `--out` (another folder) is not offered: the command writes where the CLI does by default.
