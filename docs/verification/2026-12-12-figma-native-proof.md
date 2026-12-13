# Native comparison proof primitive

Part of #145. Tests failed on the missing primitive before implementation. Native raw dimensions compare in px and timing in ms, separately from the planner's canonical units. A regression rejects subnormal ms→s→ms loss that comparing two normalized seconds values could hide. Changed literals reject differences hidden by float32 or integer-ms rounding; unchanged values allow only the native representations already verified on this Mac, with directional rounding. Tests also cover raw units, tiny numbers, alias identity instead of fallback literals, malformed values/original errors, incompatible types, exact fonts and channel/alpha tolerance boundaries. Actual exporter records compare against themselves.

Scoped importer race tests pass; sameFigmaNativeValue has100% statement coverage and the importer has97.8%. This is a comparison primitive, not a completed contextual project proof. No native UI write, CLI/app/MCP entry point, metadata/lock editing, source-location validation or exhaustive old/new-context preservation is delivered here. No dependencies, generated files, lockfiles or CI configuration changed. Full gates and tested SHA belong in the PR evidence table.

Review repair: exact alpha0.001 and channel0.5/255 boundary regressions failed before the fix. Alpha comparisons now include the projection comparator's float64 arithmetic slack. The channel regression additionally exposed avoidable RGB→OKLCH→RGB error; native sRGB components/hex are now read directly for comparison, with other supported spaces still gamut-mapped. Exact-boundary, hex-only and other-space tests pass; mis-cased unknown color fields remain rejected by the canonical parser. This avoids a broad epsilon that could hide actual color changes.

Dependency merge `64eb11bbc4c4f46d108b746289f7d4d949b7da98` passed the complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate after inheriting the reviewed native reader/path guards and draft layer. Heavy Go gates ran serially under the local exclusive lease, keeping the full corpus, race detector and normal timeout unchanged. This verification-only follow-up does not claim writable CLI/app integration or live native GUI proof.

The fresh fe43afe review found that canonical alpha rounding could accept raw values just outside tolerance. New regressions failed for 0.5010004 versus 0.5, the opposite direction, both-side precision and long/short hex alpha. The fix reads raw alpha after validation with explicit/default/hex precedence intact. The complete importer race suite passes at 97.9% package coverage, retaining the existing exact-boundary tests. The corrective source still requires the full serial Go gate before publication and a fresh completed review afterward; the finding remains unresolved until the fix is pushed.

Corrective source `1913824225c8719018010bec1029027ed252c00e` passed the complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate with the full corpus, race detector and default timeout unchanged. This follow-up records evidence only.

Fresh review of 98fe45f found a second caller still comparing canonical rounded colors while deciding preservation. Public PlanFigmaValues regressions failed for both out-of-tolerance alpha directions and inclusive channel boundaries; short-hex exact-channel proof also failed. Preservation now shares the validated raw channel/alpha readers with native proof, and short hex uses exact expanded channels. Complete importer races pass (20.999 seconds, 97.9% package coverage); sameFigmaNativeValue, rawFigmaSRGB and sameFigmaProjectedValue are each 100% covered, rawFigmaAlpha 94.7% with a validated-input fallback boundary. This additional correction still needs its full serial gate before publication; the current review thread remains unresolved until then.

Corrective source `075da815050877efc874d014bb03524a51fa7dbb` passed the complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate with full corpus/default timeout unchanged. This follow-up records evidence only; publication, fresh current-head review and CI are still required before queue admission.

After inheriting PR #228's actual main/type-inference conflict resolution, reconciled source `04519e03043fa6a14c0acb626b50bf8b72bb8967` passed the complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate. The full corpus/default timeout remain unchanged, and the net layer still contains only native comparison/preservation proof and its regressions. This follow-up records evidence only; fresh current-head review and all CI remain mandatory before queue admission.


## Accepted-parent integration

Exact reconciled source `973e9d8810e6250775ac292b103ff828395acf91` passed
complete `go test -race -p 2 ./...`, `go vet ./...`, and `make build wasm-vet`.
The actual conflict with the merged draft primitive retained its verification
evidence and every raw-channel/alpha preservation regression. Full corpus, race
detection and default timeouts were unchanged. This follow-up records evidence
only; fresh current-head remote CI and completed clean automated review remain
required before native queue admission. No new live Figma/UI run is claimed.


The current-head-preserving main integration retains ca987684's proof evidence,
then inherits accepted main's fair browser admission/process checks and native
export-report changes. Production source 6bb9813b982377e56ae2b03208e40bacb670037a
passes formatting, complete Go race/vet, CLI build, WASM vet/conformance, design
checks and existing browser/process-governance coverage gates. The full schema
corpus and default timeout are unchanged. The net layer against accepted main
remains seven native-proof-owning files. This evidence-only follow-up does not
claim a fresh browser/native GUI pass or count the older cancelled hosted web
lane as passing; fresh exact-head automated review and every CI job are required.
