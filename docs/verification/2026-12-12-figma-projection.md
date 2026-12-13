# Figma projection preservation verification

Part of #145 after PR221. Tests first failed on the missing projection API. The private helper now uses the actual selected Figma emitter and native read/map/normalize pipeline, then marks value/alias cells that can retain their authored definitions. Metadata planning remains independent and receives incoming metadata unchanged.

Importer race passed4.098s before the parent underflow repair merge. Projection helper functions100% scoped statement coverage; whole importer97.5%. Tests explicitly verify real mapped colors, derived-color flattening, selected font overrides while original stacks stay intact, filtered aliases, alias unlinking at the same resolved value, every compatible broad/partial context, native units, float32 storage and float64 arithmetic noise. Tiny/large meaningful numeric edits, every color channel, alpha edits and changed canonical types remain changes.

All224 app-design projection records compare unchanged. Invalid selected remBase shapes/nonfinite values, emitter errors and malformed/wrong-mode/wrong-type generated output fail with original causes. A missing baseline is an error; an empty exported system is valid. The public emitter's separate remBase validation gap is tracked in #223; this helper rejects it before projection. Scalar conversion underflow is repaired in its owning PR220 before the final gate for this slice.

No source files are edited. This flag is value-only: descriptions, scopes, tiers and identity metadata still require separate planning. No lock, edited-project equivalence proof or exposed import command is delivered. Full local Go/race/vet/build/WASM gate pending.
