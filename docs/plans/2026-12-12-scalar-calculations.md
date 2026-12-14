# Scalar calculation plan

- **Status:** Implemented (draft PR stack)
- **Date:** 2026-12-12
- **Related:** #198

1. Test and implement a bounded, typed evaluator using the existing arithmetic AST.
2. Wire recipes into parsing, schema, alias resolution and validation.
3. Preserve source inspection and emit resolved values in all platforms.
4. Translate compatible single-source Tokens Studio arithmetic explicitly.
5. Run full Go, WASM, web and site gates and targeted editor tests.

Ship the evaluator and source integration as separate focused PR layers.
