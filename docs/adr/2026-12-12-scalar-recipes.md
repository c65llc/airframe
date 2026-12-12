# Explicit recipes for scalar calculations

- **Status:** Accepted
- **Date:** 2026-12-12
- **Related:** #198
- **Supersedes:** None

## Context

Token scales need arithmetic while preserving dependencies, types and modes.
String evaluation would obscure graph edges and introduce a second runtime.

## Decision

Use an explicit single-source recipe and reuse the restricted arithmetic AST
already used for relative colors. Evaluate typed quantities at build time;
platforms receive literals. Expressions are bounded and invoke no external code.

## Consequences

Rename, type checks and mode reachability use the existing source alias edge.
Only same-type, single-source expressions are supported. Multi-source formulas
and unit conversion need a separate design; unsupported imports fail clearly.
