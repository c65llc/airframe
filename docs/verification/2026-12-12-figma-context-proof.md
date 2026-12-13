# Contextual Figma value proof

Part of #145. Public API tests failed on the missing checker before implementation. Tests apply the actual shared batch editor to the independent native designer export, then validate the fully loaded proposal. They reject altered selected values and aliases despite equal resolved values, unselected definition edits, moved sources, changed types/configuration, unexpected/missing tokens, stale axes, missing filtered projections and subnormal timing loss. New tokens inherit their selected base outside imported modes. All224 app-design native records pass unchanged; downstream alias effects are permitted.

Context and aggregate-work limits are checked before native emission, then checked again including actual export axes. The superseded test run without the first preflight was stopped after excessive context expansion; it is not reported as a passing check. Final budget tests refuse immediately. Scoped importer race tests pass in9.126s: proof file107/112 statements95.5%, context helper100%, public orchestrator94.0%, whole importer97.7%. Residual branches protect inconsistent sealed records or impossible/invalid exporter output; no fault hooks or dead code were added for coverage.

This checks values, canonical type/source placement and the final token graph. Metadata/identity lock proof, unrelated file preservation, complete build/lint validation, write conflicts and native write UI are not delivered by this API. The full local gate and tested SHA are recorded in the PR evidence table. No dependencies, generated files, lockfiles or CI configuration changed.

Review repair: a safe two33-value-axis regression reproduced the missing exporter budget without exhausting memory. The native projection boundary now separately bounds the actual emitter's loaded-axis Cartesian probes at4096 contexts and1000000 estimated comparisons, before every call, including baseline planning. This is conservative: unrelated loaded axes count because the emitter currently probes them. The contextual proof's own dependency-aware limits remain separate.

A JSON-only native-axis regression reproduced an edited shared fallback being hidden by complete light/dark overrides, for both selected and unselected tokens. The draft now seals its planned default definitions separately from public edit requests. The proof checks every shared fallback before fully assigned contexts, rejecting unplanned changes while allowing intentional planned defaults. All review regressions pass with importer race tests8.031s; the exporter-probe budget helper has100% statement coverage. Initial shared-fallback test setup used CSS without a selector and was corrected to a JSON platform before reproducing the defect; its setup failure is not evidence of the product bug.

A second review extended the hidden-fallback issue to nonempty partial mode keys. Six failing regressions reproduced masked additions/removals/replacements for selected and unselected tokens under complete two-axis overrides. Planned mode deltas are now sealed privately, and every authored mode key/value must equal the original plus those deltas. This check runs after the work preflight and before projection; its comparisons are included in the estimated budget. Fully assigned raw native comparisons remain independent. Existing error assertions now recognize earlier refusal at the declared-mode guard.

Reconciled source `27457a22d9453e4b7015830dffcba6540d33882d` inherits the current native source/path guards, raw alpha/channel preservation corrections and actual main/type-inference conflict resolution. It passed the complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate with full corpus/race detector/default timeout unchanged. The net layer remains its eight contextual-proof source/test/documentation files. This follow-up records evidence only; publication still requires fresh current-head review and all CI before queue admission. It does not claim complete native CLI/app/plugin integration.


## Accepted native-proof parent integration

Source 9a1bdcde9635bfdde68089bbebae9a6ecc7bf0e0 passes formatting, complete
Go vet/race tests, CLI build, WASM vet/conformance, design checks and the existing
browser/process-governance coverage gate. Full schema corpus, race detector and
default timeouts remain unchanged. The append-only integration retains contextual
draft defaults/mode edits and accepted main's native/value proof verification.
The net layer remains eight contextual-proof-owning files. This evidence-only
follow-up requires a fresh exact-head clean automated review and every remote CI
job before queue admission. No new live Figma, browser/native GUI, application
import UI or Corten runtime acceptance is claimed.
