# Token batch planner implementation

1. Write failing public-API tests for forward references, shared source preservation, refusal and conflicts.
2. Reuse the existing token editor with an optional shared document state, and format once after all edits.
3. Run the existing final project load/build/lint pipeline once; retain single-token behavior and tests.
4. Run focused race/coverage, full Go/vet/build/WASM and document the unimplemented import proof and write boundary.
