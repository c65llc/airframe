# Native import proposal verification

Part of #145. Public tests first failed on missing orchestration APIs. The independent native designer fixture imports values, aliases, descriptions and scopes; preserves custom extensions; produces generated CSS and lint; and passes both sealed proofs without writing. Tests cover unchanged imports, metadata-only edits, explicit/implicit configured Figma policies including remBase, missing/wrong/ambiguous platforms, invalid native JSON/scopes, conflicting mode metadata, invalid original sources and final lint refusal.

Every successive project-config read is fault-injected until the preview succeeds: each I/O failure retains its cause and returns no partial plan. Simulated canonical changes during preview reach both metadata-stage validation and final value/metadata proof refusals. Scoped race passes; orchestration97.3%, all three helpers100%. The remaining defensive JSON-decode error cannot be reached through the actual in-memory lint encoder. Full-package coverage is inherited legacy coverage; no claim of a repository-wide95% floor is made. The full tested SHA and race/vet/build/WASM results belong in the PR evidence table.

Configured Figma tests use explicit output folders outside canonical content. Testing the default output discovered #238: generated native files are reloaded as canonical tokens. That defect remains separate work. Identity-lock composition, file ownership, write conflicts, native UI/CLI/app/MCP entry points and atomic writes are not verified by this read-only layer. No dependencies, generated files or CI configuration changed.

Portable output protection: actual failing consumer regressions reproduced generated paths `DS/TOKENS/MAIN.TOKENS.JSON` and `AIRFRAME.YAML` aliasing unchanged source/configuration files. The shared planner compares proposed output paths against every original source with portable case folding before returning a proposal, refusing collisions with a named path and recovery action. Source files remain unchanged. Corrective full gates and propagation to the import adapters remain required.


## Corrective full gate (2026-12-13)

Exact source `3c2f15c8a36dfe753c88131b3721e58edb81f821` passed complete `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet` in a clean detached checkout, with source identity and cleanliness verified afterward. This includes both portable unchanged-source collision refusals and the positive regression permitting a legitimate update to an existing generated CSS file. Full schema corpus, race detection, default timeout and build targets were retained.

The follow-up records evidence only; native GUI import was not repeated. Identity-lock protection and later adapters remain separate layers. Fresh current-head CI and completed clean automated review are required before native queue admission.


## Unicode source alias correction (#271)

A real temporary-filesystem probe on this Mac confirmed composed/decomposed
Unicode filenames and case variants resolve to the same file. The public planner
regression then failed: an unchanged decomposed `cafe\u0301.tokens.json` source
accepted the composed uppercase generated path. Portable comparison now applies
Unicode canonical decomposition to the existing case-normalized source/output
keys while retaining actual spellings in errors. The already pinned x/text
dependency supplies normalization; no dependency or lockfile changed.

The failing regression passes after the fix, as does the legitimate existing-CSS
update regression (targeted races 1.209 seconds). Complete MCP races passed; final
whole-project verification and propagation through the adapter stack remain
required before publication/queue admission. Earlier full-gate evidence covers
the earlier source only, not this new correction.


Current-head automated review found that a newly created canonical source was
absent from the original-source index. The public regression reproduced a
successful proposal containing canonical `ds/tokens/figma.tokens.json` and CSS
at `DS/TOKENS/FIGMA.TOKENS.JSON` before the fix. Protection now indexes both
original and proposed canonical paths with the same normalized keys. Complete
MCP races pass after this repair, including the unchanged-source, new-source,
Unicode and legitimate-generated-update cases. The finding remains unresolved
until this correction passes the full gate and is published.


## WASM normalization boundary

Directly linking Go NFD tables into the combined MCP feature measured 2,142,559
Brotli bytes, exceeding the unchanged 2,100,000 budget. The private platform
boundary retains x/text NFD natively and uses standard host String.normalize
inside js/wasm. Native MCP races pass (5.485 seconds); the committed normalization
contract also executes successfully under Go's real Node/WASM runner (0.259
seconds), covering ASCII, composed/decomposed accents and Hangul. An initial
platform split failed compilation because of an unused import; that import was
removed before these passing checks.

A read-only overlay into the actual combined MCP feature, including both source
indexes and the production JavaScript helper, built successfully. Its actual
public WASM agent bridge refused Unicode and newly created source aliases with
no proposal writes, and accepted a legitimate generated-output preview. Node
24.18.0 measured 11,198,352 raw / 2,098,723 Brotli bytes, SHA-256
`de4f5dfa78ef1640f3cb3205e3ce64771aee46fd9089f6717e50df4857b269b2`.
These overlay measurements establish the combined boundary behavior and size;
they do not replace full gates on the final propagated branch heads.


## Final corrective gate

Exact source `5ace4ad72a7a84c4f6bf7b68588110f3535e9cc0` passed complete
`go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet`.
Both newly proposed and original canonical paths are protected, with native/WASM
normalization and all regression cases present. The source and checkout remained
clean and unchanged throughout verification. This follow-up records evidence
only. Downstream adapters have received the correction and scoped MCP/wasm-vet
checks, but require their own final complete gates before publication.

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


Concurrent repair reconciliation retains early source/output validation before proposed-project loading, adds Unicode-safe keys, and preserves both exact-path and portable-case new-source regressions. The added exact-path regression failed with misleading lint errors before moving the normalized guard earlier. New complete gates are required for this combined source.


Reconciled source `9015866e040ee52dcaea40aaa63eaa3dcad0cc48`, containing the
concurrent earlier validation and both source sets' Unicode-safe keys, passed
the complete Go race/vet/CLI/WASM gate. The exact-path new-source regression
first failed against the later guard with misleading lint errors; it now returns
the located collision and recovery action before proposed-project loading.
Neither worker's evidence or identity/source safeguards were discarded. This
follow-up records the combined full gate only; final downstream web gates remain
separate requirements.


## Accepted metadata-proof and Unicode parity integration

Production source b1179a85b607dfa8bdc4aa0ccb981be5c1efd001 passes formatting,
complete Go vet/race tests, CLI build, WASM vet/conformance, design checks and the
existing browser/process-governance coverage gate. The existing five Unicode path
cases also execute successfully through the actual Node/WASM implementation,
including composed/decomposed accents and Hangul, alongside the native Go cases.
The existing source guards, no-input-mutation checks and legitimate generated CSS
replacement remain covered by the complete MCP suite.

The supplemental WASM harness initially inherited native GOMAXPROCS=2 and stopped
inside Go runtime initialization before any test ran. The failed receipt/log are
preserved. Its corrected WASM stage uses that runtime's single-thread setting;
native race checks retain GOMAXPROCS=2. No production code, test assertion, corpus,
retry, timeout or capability skip was changed to obtain the passing result.

The append-only parent integration retains the accepted metadata proof and all
existing Unicode/source-protection corrections. Merging the parent's final evidence
changes documentation only; every production/test source remains byte-identical
to tested b1179a8. This final follow-up records evidence only. No new dependency,
lockfile, generated source, runner job or write grant. Fresh exact-head review and
all CI remain required before protected stack merge. No new live Figma, browser
UI import, native GUI, identity write or full CLI/app flow is claimed.
