# Native metadata proof

Part of #145. Tests first failed on the missing public checker. Real planner/editor tests verify selected descriptions, tiers and scopes, unchanged token descriptions and ownership, missing/extra tokens, new tokens, mutable public requests, invalid stage inputs and explicit empty scopes versus absent scopes. Private metadata expectations are cloned before callers can mutate public edit requests.

Scoped importer race and coverage pass: proof helpers 100%, importer 97.6%. The final tested commit and full race/vet/build/WASM results belong in the PR evidence table. Values are checked by the separate contextual proof. Unknown source extensions remain the shared source editor preservation contract. Native UI, identity composition, write conflicts and CLI/app/MCP entry points are not verified by this layer. No dependencies, generated files or CI configuration changed.


## Reconciled source verification (2026-12-13)

Exact source `4ced826517e5098b38a26c1a11784f81d8a084eb` passed complete `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet` in a clean detached checkout, with unchanged source/check-out identity verified afterward. No schema corpus, race check, timeout or build target was weakened. This evidence-only follow-up inherits the reviewed value/context/scope and metadata-planning corrections.

Native GUI metadata editing was not repeated. The later CLI/app/MCP import interfaces remain separate delivery work. Current-head CI and completed clean automated review remain required before queue admission.


## Accepted metadata-parent integration

Source e7158d93431612d1c108fe47a016179dce45018b passes formatting, complete
Go vet/race tests, CLI build, WASM vet/conformance, design checks and the existing
browser/process-governance coverage gate. Full schema corpus, race detector and
default timeouts remain unchanged. The sole Go conflict retains this layer's
private sealed metadata expectations; the five parent verification documents
were accepted only after proving each contains the entire previous evidence.
Net changes against accepted main remain six metadata-proof-owning files.

This follow-up records evidence only. No new dependency, lockfile, generated
source or CI job. No new live Figma interaction, browser/native GUI or writable
CLI/app import is claimed. Fresh exact-head clean automated review and all remote
CI remain mandatory before protected native-stack admission.
