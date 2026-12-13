# Native Figma cells across canonical contexts

- **Status:** Context partition prerequisite for #145 value drafts.
- **Date:** 2026-12-12.
- **Related:** #145; value draft integration regressions.

A broad native mode may cover canonical cells with different units or different unchanged authored expressions. Before projection comparison, partition each normalized source record across relevant unconstrained axes from its token's authored alias dependencies and the actual exporter baseline. Keep source constraints and raw metadata; do not expand unrelated axes. Re-convert literal dimensions/durations into the existing resolved unit in each cell; aliases retain their selected edge and inherit target units.

An explicit unit choice must be compatible with every selected existing literal context. Never choose only the base context's unit for a broad import. Run unchanged-value comparison after partitioning so an unchanged flattened alias/derivation in one context can stay intact while another cell changes. New tokens need no historical expansion. Bound each record to4096 cells and the complete expansion to100000; return no partial result on invalid axes, resolution/conversion failure or limits. This is not graph proof or a write operation.
