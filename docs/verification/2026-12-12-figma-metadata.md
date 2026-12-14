# Native metadata request planning

Part of #145. Public API tests failed on the missing entry point before implementation. The independent designer fixture imports its description and ALL_SCOPES through the real shared editor, and value proof still passes. All224 app-design records preserve their contract without metadata edits/findings. Metadata-only description/STROKE changes retain custom extensions, explicit clearing removes the description, and new-token text resembling generated tier facts stays verbatim.

Tests cover exact generated-note stripping, numeric FONT_STYLE→FONT_WEIGHT versus string FONT_STYLE, missing-scope retention, custom code-syntax/publishing policy findings, explicitly selected existing-tier changes against updated export policy, cross-mode conflicts, immutable inputs, stage failures,100-finding/remaining counts and4096 edited-token refusal. Importer race10.855s passes: planner96.2%, helpers100%, importer97.5%.

A no-generated-suffix public test initially used an existing token without a configured tier and was refused during baseline mapping. That invalid setup is not product-bug evidence; the independent string-helper test covers suffix-free provenance directly. Unsupported syntax/visibility is reported, not written into new canonical fields. Scope requests still require canonical parser validation through the shared editor. Metadata proof, identity composition, full final build/lint, write conflicts and CLI/app/MCP entry points remain separate work. No dependencies, generated files, lockfiles or CI changes. Full gate and tested SHA belong in the PR evidence table.

Automated review regression: a three-token alias chain reproduced a target scope change silently changing a selected alias. The planner projects direct scope changes before deciding whether inherited scopes need explicit overrides; direct requests remain pinned. The regression checks all three resulting canonical scope overrides.


## Reconciled source verification (2026-12-13)

Exact source `40b6f1140cd485ca7bd52d9aa4ca7d8ababbe376` passed complete `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet` in a clean detached checkout. The branch and tested checkout were checked unchanged afterward. Package concurrency was bounded without skipping tests, race detection, the schema corpus, or build targets. This inherits the repaired native value/context proof and scope editing sources.

This commit records verification only. Native GUI metadata editing was not repeated, and the later CLI/app/MCP import interfaces remain separate delivery layers. Current-head remote CI and completed clean automated review are required before queue admission.
