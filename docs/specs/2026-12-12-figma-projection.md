# Figma exporter projection and unchanged records

- **Status:** Private preservation slice of #145 after PR221.
- **Date:** 2026-12-12.
- **Related:** #145, Figma mapping spec section7.

Project the loaded system through the actual selected Figma emitter, then the bounded reader, canonical mapping and normalization pipeline. This captures platform filters, font overrides, aliases written literally, mapped colors and unit conversion without reproducing exporter policy. The empty exported system is a valid empty baseline. Fail with original causes on invalid configuration or generated data.

For each incoming normalized record, compare every compatible baseline record of that canonical token. Contexts are compatible when their common axes agree. A record is unchanged only if at least one baseline record matches its context and all compatible records match. Alias presence and canonical target must match; a fallback literal never overrides an alias. Literal colors compare in mapped sRGB with0.5/255 per channel and0.001 alpha. Dimensions compare in px and durations in seconds. Numbers and px dimensions accept only floating-point arithmetic noise or the actual float32 representation of the exported value; nonnegative durations also accept the exact integer-millisecond representation established by native import/export, rounding halves upward; meaningful small edits must not disappear behind an absolute epsilon. Family strings compare exactly.

Mark unchanged value/alias cells for the later planner to leave untouched; metadata changes are planned independently; do not replace authored values with the projected literals. This preserves derived expressions, wide-gamut colors and full font stacks, including selected font overrides and filtered-out alias targets. A changed alias edge remains a change even when its resolved value is equal. No writes, lock, canonical edit plan or equivalence proof of an edited project are delivered here.
