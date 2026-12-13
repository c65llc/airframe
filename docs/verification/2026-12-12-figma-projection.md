# Figma projection preservation verification

Part of #145 after PR221. Tests first failed on the missing projection API. The private helper now uses the actual selected Figma emitter and native read/map/normalize pipeline, then marks value/alias cells that can retain their authored definitions. Metadata planning remains independent and receives incoming metadata unchanged.

Importer race passed4.098s before the parent underflow repair merge. Projection helper functions100% scoped statement coverage; whole importer97.5%. Tests explicitly verify real mapped colors, derived-color flattening, selected font overrides while original stacks stay intact, filtered aliases, alias unlinking at the same resolved value, every compatible broad/partial context, native units, float32 storage and float64 arithmetic noise. Tiny/large meaningful numeric edits, every color channel, alpha edits and changed canonical types remain changes.

All224 app-design projection records compare unchanged. Invalid selected remBase shapes/nonfinite values, emitter errors and malformed/wrong-mode/wrong-type generated output fail with original causes. A missing baseline is an error; an empty exported system is valid. The public emitter's separate remBase validation gap is tracked in #223; this helper rejects it before projection. Scalar conversion underflow is repaired in its owning PR220 before the final gate for this slice.

No source files are edited. This flag is value-only: descriptions, scopes, tiers and identity metadata still require separate planning. No lock, edited-project equivalence proof or exposed import command is delivered. Final tested implementation7e642cf passed full go test -race ./..., go vet ./... and make build wasm-vet (WASM-linked schema43.688s). The subsequent parent merge adds verification documentation only. Refreshed importer race4.030s in the child value-planning layer confirms all projection functions remain100% scoped. Remote CI and automated review are required before merge.

Native [precision fixture](https://www.figma.com/design/6zI0mj9pTSKX52LcNPCfLI/Airframe-numeric-precision-verification?view=variables): two manually authored number variables entered as1.23456789 and10000000.1234 export as1.2345678806304932 and10000000. This confirms float32 number storage independently of our emitter. The timing control entered123.456789ms exports123ms; that UI observation does not establish native import duration storage. A failing regression now prevents applying number float32 tolerance to durations. Duration comparisons retain only float64 arithmetic noise. Native timing import precision remains unverified.

Follow-up native file import/export established nonnegative timing rounding:0.123456789s and123.456789ms both become123ms;123.75ms becomes124ms;0.5ms becomes1ms;1.9999s becomes2000ms. Five new regressions failed before comparison accepted this exact integer-millisecond representation. A changed123ms→124ms still counts as an edit; arbitrary float32 duration differences and unverified negative quantization remain changes. This native result supersedes the earlier timing-storage limitation. Tested timing repair cad9c7a passed full go test -race ./... (schema487.585s), go vet ./... and make build wasm-vet (WASM-linked schema55.306s). Importer race3.928s confirms every projection helper100% and whole importer97.5%. The later parent merge adds only the merged solo-review CI policy and verification docs; product code is unchanged.

Tested dependency merge da59e41ef53ca984cbfc9e76689869415df80836 passed the
complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet`
gate after inheriting #221's reconciliation of merged #220/#230/#251. The old
projection head demonstrably conflicted with merged main in three reader/map
files; updating the real dependency preserves all new path guards.

The first full run timed out in the existing schema differential stress test at
600.227s while several heavy Go gates overlapped. Feature/importer tests passed.
The corrected execution uses an exclusive local integration Go lease; the full
corpus, race detector and normal timeout remain unchanged. This complete serial
run passed, with schema race 398.604s. The original failure is retained in the
verification log; no skipped test, quarantine, raised timeout or partial-pass
claim is used. The final follow-up records verification only.
