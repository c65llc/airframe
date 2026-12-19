# Preview version implementation

1. Write failing public tests for repeatability, native/source/options/lock changes and public proposal tampering.
2. Hash framed file maps and deterministic raw-byte option records; seal the input/option intent and complete proposal version privately.
3. Reject empty, stale, fabricated or changed previews; run source-editor/importer race suites and full local gates before review.
