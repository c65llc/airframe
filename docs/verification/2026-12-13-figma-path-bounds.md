# Native path expansion verification

Fixes #246; part of #145. Tests first reproduced acceptance of oversized variable/file/mode/alias paths and explicitly mapped canonical names. The reader now checks variable byte lengths before Join, alias references before splitting, and keeps error locations short with truncation markers. Normal Unicode and exact4096-byte variable, file, mode, alias and canonical-name boundaries remain accepted. Existing64-group-depth and byte/record limits remain covered.

The complete importer race suite passes4.374s with96.8% statement coverage; changed reader/mapping functions and new bounds helpers100%. Actual cross-file verification fills exactly64MiB of retained variable names using a compact grouped document, then adds one more path in another file: the first input succeeds and the latter returns a source-located error with no partial document. Smaller remaining-budget parser cases verify exact and exhausted budgets without oversized fixtures. No OOM test was run.

These are importer resource policies, not Figma service name-limit claims. No dependencies, generated fixtures, lockfiles or CI configuration changed. Full tested SHA and Go race/vet/build/WASM results belong in the PR evidence table. Native UI maximum-name behavior and direct Windows path access are not claimed; filesystem/path handling uses the existing shared reader.
