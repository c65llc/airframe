# Shadow reference plan

- **Status:** Implemented in PR stack; merge in progress
- **Date:** 2026-12-12
- **Related:** #193

1. Write failing parser/schema/resolution regressions.
2. Preserve typed property references alongside existing shadow literals.
3. Resolve and memoize properties through the existing alias graph.
4. Update source serializers, CSS and Tokens Studio output.
5. Run Go, wasm and shared-host tests; document verification limits.
