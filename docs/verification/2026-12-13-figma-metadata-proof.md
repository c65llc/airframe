# Native metadata proof

Part of #145. Tests first failed on the missing public checker. Real planner/editor tests verify selected descriptions, tiers and scopes, unchanged token descriptions and ownership, missing/extra tokens, new tokens, mutable public requests, invalid stage inputs and explicit empty scopes versus absent scopes. Private metadata expectations are cloned before callers can mutate public edit requests.

Scoped importer race and coverage pass: proof helpers 100%, importer 97.6%. The final tested commit and full race/vet/build/WASM results belong in the PR evidence table. Values are checked by the separate contextual proof. Unknown source extensions remain the shared source editor preservation contract. Native UI, identity composition, write conflicts and CLI/app/MCP entry points are not verified by this layer. No dependencies, generated files or CI configuration changed.
