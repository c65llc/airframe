# Native metadata proof

Part of #145. Tests first failed on the missing public checker. Real planner/editor tests verify selected descriptions, tiers and scopes, unchanged token descriptions and ownership, missing/extra tokens, new tokens, mutable public requests, invalid stage inputs and explicit empty scopes versus absent scopes. Private metadata expectations are cloned before callers can mutate public edit requests.

Scoped importer race and coverage pass: proof helpers 100%, importer 97.6%. The final tested commit and full race/vet/build/WASM results belong in the PR evidence table. Values are checked by the separate contextual proof. Unknown source extensions remain the shared source editor preservation contract. Native UI, identity composition, write conflicts and CLI/app/MCP entry points are not verified by this layer. No dependencies, generated files or CI configuration changed.


## Reconciled source verification (2026-12-13)

Exact source `4ced826517e5098b38a26c1a11784f81d8a084eb` passed complete `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet` in a clean detached checkout, with unchanged source/check-out identity verified afterward. No schema corpus, race check, timeout or build target was weakened. This evidence-only follow-up inherits the reviewed value/context/scope and metadata-planning corrections.

Native GUI metadata editing was not repeated. The later CLI/app/MCP import interfaces remain separate delivery work. Current-head CI and completed clean automated review remain required before queue admission.
