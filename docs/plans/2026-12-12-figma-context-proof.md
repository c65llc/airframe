# Contextual value proof implementation

1. Write public-API tests using the actual batch editor and native designer fixture, plus tampered values, aliases, source placement, configuration and token membership.
2. Add bounded union-context enumeration and check own definitions separately from raw native projection. Preserve downstream effects while rejecting changes to unselected definitions.
3. Exercise conversion loss, no-op projections, graph failures and budget refusal. Run scoped race/coverage and full gates before review. Keep metadata and writes out of this API.
