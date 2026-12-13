# Machine-readable build report

- **Status:** Planned, closes the JSON reporting acceptance gap in #144.
- **Date:** 2026-12-12.
- **Related:** [Figma mapping](2026-12-12-figma.md), exporter PR #185.

`airframe build --json` performs the same confined build (or `--check`) as text mode and returns one JSON document on stdout. It does not emit progress lines or diagnostics alongside that document. Platform filtering, warnings versus errors, partial output after an emitter error, file writes and cleanup retain the existing build behavior. Commands that reuse the build pipeline without the flag keep their text output.

Version 1 has `version`, `check`, `exitCode`, `written`, `removed`, `stale`, `errors`, `warnings` and `failures`. All list fields are arrays, including when empty. Paths describe changed outputs, removed folders/files or stale paths under check, in sorted order. Diagnostics retain the same rule, file, token path and reason as text mode, including Figma type skips. Operational failures retain the original cause and an actionable next step. A failed output stream returns exit 2. Usage errors and failures before the project can be loaded retain the CLI’s ordinary stderr behavior.

The report does not change warning severity, silently discard skipped tokens, or claim all generated files changed. A successful unchanged build has empty changed-path arrays and still reports emitter warnings. No dependency or CI change is needed.
