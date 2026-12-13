# Figma type and unit mapping verification

Part of #145 after scalar conversion PR220. Tests were written first and failed on the missing normalization API before implementation. The private helper combines type constraints across alias-connected token families, then converts each mapped record with existing contextual units or reported new-token defaults/choices.

Importer race tests pass3.979s. New helper functions100% scoped statement coverage; whole importer97.3%. Tests cover all supported canonical types; unconstrained FLOAT defaults; aliases that constrain FLOAT before defaulting; opposite alias edges across modes; existing px/rem and duration units; explicit choices and inference flags; family scope hints/known aliases; incompatible constraints; unknown choices; invalid units/unsupported types; source errors with no partial result; original resolution causes; and source/project definition immutability.

All224 app-design source records normalize with existing types and no inferred type/unit flags. The independent native designer fixture normalizes a chosen spacing dimension type and retains aliases in both modes. These are private normalization tests, not a writable import or whole-project equivalence claim.

Full Go/race/vet/build/WASM gate pending. No network/process/dependency/CI/generated-file changes. Source-file planning, preserving unchanged exporter projections, lock persistence, contextual graph/equivalence proof and CLI/app/MCP entry points remain unverified/unimplemented in this slice. The helper intentionally does not reject global alias cycles; only the future contextual proof can decide whether an alias graph cycles in a particular mode.
