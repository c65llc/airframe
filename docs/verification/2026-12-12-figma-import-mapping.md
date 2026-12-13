# Native Figma record mapping verification

Part of #145; this is source-to-token/context mapping, not a writable import command. Tests were written before implementation and failed on the missing mapping entry point. A later failing regression exposed a missing way to bind an alias to an existing renamed token; explicit target-name mappings now support that case.

The app-design exporter fixture maps all 224 source records to existing tokens, preserving their configured tiers. Unit tests cover ID precedence over WEB syntax, WEB matching, explicit naming and tier choices, tier inference across mixed alias/literal modes, combined-axis base selectors and full contexts, invalid names/modes/tiers, ID changes or collisions, conflicting token/context cells, cross-collection alias order and missing targets. Mapping functions have 100% scoped statement coverage; full importer coverage is reported separately.

No native UI import/write, canonical value normalization, token file planning, lock-file decoding/serialization, contextual alias-cycle proof, or app/MCP/CLI entry point is delivered by these mapping records. Contextual proof must succeed before a later caller offers writes. The selected file’s ID index is a caller-owned input and must not mix IDs from different Figma files.

Automated review found that Appearance/Value was rejected before reaching the documented single-mode neutral fallback. A regression reproduced that failure before the fix. Neutral Value mapping is now independent of collection naming; explicit mode mappings retain precedence.

A fresh-project regression reproduced WEB names being ignored when the token did not already exist. Exact `var(--token-name)` metadata now names new tokens too, and aliases bind to that selected name. Invalid selected names still fail validation.

Independent native evidence: `internal/importer/testdata/figma-designer/Appearance` was authored directly in a blank Figma file, without Airframe input, then exported using Export modes. Its four records retain IDs, descriptions, WEB syntax, light/dark numeric values and aliases. The mapper maps fresh WEB name spacing and binds space/action to spacing in both contexts. See the fixture README for provenance and remaining limits.

A boundary regression confirmed that arbitrary code syntax and CSS fallback expressions must not claim a canonical WEB token name. Only exact var(--canonical-name) is recognized; other code syntax leaves explicit/name fallback usable.

Final implementation90f5747524dddf093ed219ad0b6a83a9b6180cf1 passed full go test -race ./... (schema373.617s), go vet ./... and make build wasm-vet (WASM-linked schema60.076s). The branch includes the bounded differential test repair #219, whose automated review is clear; its final verification-only commit is merged afterward. Scoped mapping functions, including exact WEB extraction, remain100%; whole importer96.6% on bc34cb8. Parent main195 test repair is included. Later changes only update verification documentation.

A later automated review reproduced omitted-collection aliases ignoring their target ID lock: without an old-name token the import failed, and with one it could bind an unrelated token. Four failing regressions cover those states and stale locks. The omitted target now consults its supplied identity before name fallback and rejects stale lock targets. The caller must index published-key aliases deliberately when assembling the selected file's identity index; this change does not infer local IDs from native publish-key identifiers.
