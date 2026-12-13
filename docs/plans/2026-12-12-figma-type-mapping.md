# Figma type mapping plan

Part of #145; after PR220.

1. Write failing tests for contextual existing units, alias-constrained fresh FLOAT types, mixed literal/alias modes, explicitly chosen types/units and safe inference reports.
2. Unify type constraints across alias-connected components with a bounded iterative graph walk; avoid global cycle rejection.
3. Normalize each record with the scalar converter, retaining alias edges and original causes; fail without partial output or mutation.
4. Test incompatible constraints, unknown choices, unhinted strings, invalid units and invalid existing resolution. Run importer race/coverage and full local Go/vet/build/WASM gates before a focused PR.
