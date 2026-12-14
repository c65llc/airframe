# Native observed identity verification

Part of #145. Public tests first failed on the missing planner. Importer race passes16.362s: observation planner97.9%, publish-key helper100%, importer97.7%. Tests use the independent native designer fixture, mutate public mapping IDs to prove private-record provenance, preserve foreign local IDs/published keys/styles, learn a key only for an included local target, and leave remote/missing-ID targets unclaimed. No-ID plans preserve exact lock bytes and return a clone. Contradictory publish keys, published local-ID placeholders, malformed keys and invalid lock/file/draft inputs return no partial bytes.

Two initial test setups attempted to create drafts with duplicate or mode-changing native IDs. Existing reader/mapping validation rejects these before this planner, so those invalid setups were removed rather than bypassing the boundary. The remaining unforced planner guard propagates a contradictory local-ID error already prevented upstream. Full tested SHA and race/vet/build/WASM results belong in the PR evidence table.

Native export/file-key pairing still requires the caller to establish ownership; this is not a remote ownership check. No writes, final project proofs, preview conflict checks, CLI/app/MCP endpoint or native UI import are verified here. Identity reader/planner and preview stacks are dependencies. No dependencies, generated files, lockfiles or CI configuration changed.


## Reconciled source verification (2026-12-13)

Exact source `3259f8d00bc68b7cb41d7c8d2263cf8ecbe9ce5e` passed complete `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet` in a clean detached checkout. Source identity and cleanliness were verified afterward; no schema corpus, race checks, timeouts or build targets were weakened. The source includes the parent planner's protection against generated output colliding with unchanged canonical/configuration sources.

This follow-up records verification only. It does not establish remote ownership of a native export or deliver later writable adapters/native UI. Fresh current-head CI and completed clean automated review remain required before queue admission.


## Accepted import-parent integration

Production source e68864e2ef76703c13bcef462f649ed990956478 passes formatting,
complete Go vet/race tests, CLI build, WASM vet/conformance, design checks and the
existing browser/process-governance coverage gate. The append-only integration
preserves the reviewed metadata proof, read-only import planner and original/new
canonical-source protections, including the native/WASM Unicode normalization.
Net changes against the import parent remain five identity-owning files.

Merging the parents' final verification changes only their two documentation
files; all production/test sources remain byte-identical to tested e68864e.
This final follow-up records evidence only. Full schema corpus, race detector,
assertions and default timeouts remain unchanged. No new dependency, lockfile,
generated source, runner job or write grant. Fresh exact-head clean automated
review and all CI remain mandatory before protected native-stack admission.
No new live Figma, browser/native GUI, identity-lock write, writable adapter or
complete CLI/app import is claimed.
