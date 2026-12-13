# Native path bound fix

1. Reproduce oversized grouped prefix/path acceptance with bounded-memory tests; cover file/mode/alias/manual-name boundaries.
2. Check byte budgets before path allocation; pass remaining aggregate budget through the existing parser and preserve source-located errors.
3. Add exact remaining-budget and Unicode regressions, run complete importer/mapping tests and full Go/build/WASM gates before review.
