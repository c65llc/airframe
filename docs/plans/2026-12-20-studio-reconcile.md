# Tokens Studio reconciliation plan

- **Related:** #157
- **Spec:** [Tokens Studio reconciliation baseline](../specs/2026-12-20-studio-reconcile.md)

1. Derive deterministic per-file, token and metadata receipts from the actual
   emitter output and exercise both layout formats.
2. Store the receipts in the generated project lock while preserving base-only
   lock compatibility, filtered-build behavior and failure handling.
3. Compare current and baseline receipts, report named changed, removed, added
   and conflicting leaves, and register a lint rule with self-test fixtures.
4. Translate reviewed changes into exact editable source locations using the
   importer normalization, revalidate current source and metadata, prove the
   re-emission, and expose the staged CLI and MCP operation.
