# Figma contextual value plan

Part of #145 after projection preservation.

1. Write failing tests for selective base/nonbase edits, existing intersections, neutral edits, aliases/derived preservation and new-token fallback.
2. Bound the relevant context product before allocating it; reject overlapping conflicting cells.
3. Plan default/mode deltas over cloned token definitions, protecting untouched contexts with guards where required.
4. Verify every planned context against intended authored values; run importer race/coverage and full Go/vet/build/WASM gates. Document remaining source editing and proof work.
