# Figma type and unit mapping verification

Part of #145 after scalar conversion PR220. Tests were written first and failed on the missing normalization API before implementation. The private helper combines type constraints across alias-connected token families, then converts each mapped record with existing contextual units or reported new-token defaults/choices.

Importer race tests pass3.979s. New helper functions100% scoped statement coverage; whole importer97.3%. Tests cover all supported canonical types; unconstrained FLOAT defaults; aliases that constrain FLOAT before defaulting; opposite alias edges across modes; existing px/rem and duration units; explicit choices and inference flags; family scope hints/known aliases; incompatible constraints; unknown choices; invalid units/unsupported types; source errors with no partial result; original resolution causes; and source/project definition immutability.

All224 app-design source records normalize with existing types and no inferred type/unit flags. The independent native designer fixture normalizes a chosen spacing dimension type and retains aliases in both modes. These are private normalization tests, not a writable import or whole-project equivalence claim.

Tested implementation5b7e62a6ef76b9d3dd8fc722773101cd7df1ecc0 passed full go test -race ./... (schema363.420s), go vet ./... and make build wasm-vet (WASM-linked schema52.960s). Scoped security/naming review found0 P0/P1/P2 issues in the two new Go files. No full-repository coverage or automated standards-audit claim; the checkout has no .standards.yml. No network/process/dependency/CI/generated-file changes. Source-file planning, preserving unchanged exporter projections, lock persistence, contextual graph/equivalence proof and CLI/app/MCP entry points remain unverified/unimplemented in this slice. The helper intentionally does not reject global alias cycles; only the future contextual proof can decide whether an alias graph cycles in a particular mode.

After the parent scalar underflow repair, tested merge5c73b2dc5eb88cf5d8e0afefce76908834531ba5 passed full go test -race ./... (schema387.338s), go vet ./... and make build wasm-vet (WASM-linked schema48.581s). The following parent merge adds verification evidence only.

After #220, #230 and #251 merged, tested b3f0c7c5a8672d1872bb60234072d077549840ca
passed `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet`.
The updated branch preserves the main reader's expanded-path budget and located
error recovery guidance. Against merged main, only the type-mapping helper,
its tests and these feature documents remain in the PR; no reader guards or
other main changes are removed. The final follow-up records verification only.
