# Native Figma record mapping verification

Part of #145; this is source-to-token/context mapping, not a writable import command. Tests were written before implementation and failed on the missing mapping entry point. A later failing regression exposed a missing way to bind an alias to an existing renamed token; explicit target-name mappings now support that case.

The app-design exporter fixture maps all 224 source records to existing tokens, preserving their configured tiers. Unit tests cover ID precedence over WEB syntax, WEB matching, explicit naming and tier choices, tier inference across mixed alias/literal modes, combined-axis base selectors and full contexts, invalid names/modes/tiers, ID changes or collisions, conflicting token/context cells, cross-collection alias order and missing targets. Mapping functions have 100% scoped statement coverage; full importer coverage is reported separately.

No native UI import/write, canonical value normalization, token file planning, lock-file decoding/serialization, contextual alias-cycle proof, or app/MCP/CLI entry point is delivered by these mapping records. Contextual proof must succeed before a later caller offers writes. The selected file’s ID index is a caller-owned input and must not mix IDs from different Figma files.

Automated review found that Appearance/Value was rejected before reaching the documented single-mode neutral fallback. A regression reproduced that failure before the fix. Neutral Value mapping is now independent of collection naming; explicit mode mappings retain precedence.
