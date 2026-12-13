# Build JSON report plan

Part of #144; [spec](../specs/2026-12-12-build-json.md).

1. Add failing CLI tests for Figma skip diagnostics, check/write/no-op behavior, partial emitter failures, load failures, cleanup, I/O failures and a failed stdout stream.
2. Add the build flag and a small reporter that records diagnostics and actions from the existing build path. Preserve text behavior for build and its existing callers; never parse text output to construct JSON.
3. Document the versioned fields and update the Figma guide. Run focused tests red/green, all Go/vet/WASM gates and affected build/site checks, then open a focused PR with exact-commit evidence.
