# Native import proposal verification

Part of #145. Public tests first failed on missing orchestration APIs. The independent native designer fixture imports values, aliases, descriptions and scopes; preserves custom extensions; produces generated CSS and lint; and passes both sealed proofs without writing. Tests cover unchanged imports, metadata-only edits, explicit/implicit configured Figma policies including remBase, missing/wrong/ambiguous platforms, invalid native JSON/scopes, conflicting mode metadata, invalid original sources and final lint refusal.

Every successive project-config read is fault-injected until the preview succeeds: each I/O failure retains its cause and returns no partial plan. Simulated canonical changes during preview reach both metadata-stage validation and final value/metadata proof refusals. Scoped race passes; orchestration97.3%, all three helpers100%. The remaining defensive JSON-decode error cannot be reached through the actual in-memory lint encoder. Full-package coverage is inherited legacy coverage; no claim of a repository-wide95% floor is made. The full tested SHA and race/vet/build/WASM results belong in the PR evidence table.

Configured Figma tests use explicit output folders outside canonical content. Testing the default output discovered #238: generated native files are reloaded as canonical tokens. That defect remains separate work. Identity-lock composition, file ownership, write conflicts, native UI/CLI/app/MCP entry points and atomic writes are not verified by this read-only layer. No dependencies, generated files or CI configuration changed.

Portable output protection: actual failing consumer regressions reproduced generated paths `DS/TOKENS/MAIN.TOKENS.JSON` and `AIRFRAME.YAML` aliasing unchanged source/configuration files. The shared planner compares proposed output paths against every original source with portable case folding before returning a proposal, refusing collisions with a named path and recovery action. Source files remain unchanged. Corrective full gates and propagation to the import adapters remain required.


## Corrective full gate (2026-12-13)

Exact source `3c2f15c8a36dfe753c88131b3721e58edb81f821` passed complete `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet` in a clean detached checkout, with source identity and cleanliness verified afterward. This includes both portable unchanged-source collision refusals and the positive regression permitting a legitimate update to an existing generated CSS file. Full schema corpus, race detection, default timeout and build targets were retained.

The follow-up records evidence only; native GUI import was not repeated. Identity-lock protection and later adapters remain separate layers. Fresh current-head CI and completed clean automated review are required before native queue admission.

## Proposed-source collision review repair

The next consumer regression reproduced case-equivalent generated output aliasing
new ds/tokens/figma.tokens.json, which is absent from the original-source snapshot.
Both that uppercase path and the exact path now return no plan, name the canonical
source and ask for a separate platform output path. Original project and native
input bytes stay unchanged. Protection covers the union of original and proposed
sources before final load/proofs/lint can treat output as canonical data. Existing
unchanged-source refusals and legitimate generated-output updates still pass.

Corrective source f8977926660cdc48aa5e49a6053c51f877166997 passes complete Go race
and vet suites, formatting, make build wasm-vet design-check, and the branch's
existing Node process/governance tests. The full schema corpus and default timeout
are unchanged. No GUI import or writable adapter is claimed. The final follow-up
only records evidence; a fresh exact-head review and all CI remain required.
