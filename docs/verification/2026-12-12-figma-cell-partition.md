# Native Figma context partition verification

Part of #145; prerequisite for value-draft API integration. Two end-to-end draft/editor regressions failed before this helper: a broad64px import converted an existing touch override from px to rem, and a broad value discarded an unchanged flattened alias in the standard context. The helper's own tests first failed on the missing API.

Importer race passed5.707s. Both new helper functions100% scoped statement coverage; whole importer97.9%. Tests cover contextual px/rem and ms/s units, alias unit dependencies, per-cell preservation flags, source constraints, omitted/unrelated axes, new tokens, conditional union-graph cycles, invalid contexts/units, source-located original resolution/conversion causes and context/global limits. Source inputs and project definitions remain unchanged. Global-limit tests use distinct variables and reject before allocating the overflowing product. No graph proof or write is offered.

Full Go/race/vet/build/WASM gate pending. Source-editor integration runs in the next layer; this slice is a private context partitioner. No dependencies, CI configuration or generated files changed. Scoped security/naming inspection found0 P0/P1/P2 issues; automated standards audit remains unavailable without .standards.yml. The complete native importer still requires metadata/identity/proof and entry-point work.
