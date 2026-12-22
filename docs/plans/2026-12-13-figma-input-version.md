# Native input version implementation

1. Write failing public tests for deterministic versions, byte/path changes, ignored files, private sealing and a file changing immediately after its read.
2. Capture per-file SHA256 digests at the original bounded read and build a sorted length-framed version in the planned draft.
3. Run importer/source-editor race suites and full Go/build/WASM gates; wire the version into the final preview conflict guard separately.
