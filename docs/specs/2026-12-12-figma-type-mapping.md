# Figma canonical type and unit selection

- **Status:** Private normalization slice of #145; writable import remains a follow-up.
- **Date:** 2026-12-12.
- **Related:** #145, reader PR208, mapping PR212, scalar conversion PR220.

## Contract

Normalize mapped records using existing token types and contextual resolved units. New FLOAT variables have ambiguous canonical types: number, dimension, duration or fontWeight. Alias edges constrain the whole token family across modes; select one compatible canonical type without imposing a global alias order. A graph with edges in opposite directions in different modes may still be valid, so contextual cycle checking belongs to the proof layer. Conflicting type constraints fail at a named source variable.

An explicit new-token type choice wins over inference. Existing token types and units are retained; a conflicting explicit choice is an error. An unconstrained new FLOAT family defaults to number and reports inference. New native strings require an explicit fontFamily choice, a FONT_FAMILY scope hint or an alias constraint from a known family token; arbitrary text must not silently become a font family. Other unsupported native scalar types fail.

New dimension literals default to px and durations to ms unless an explicit compatible unit is supplied; report inferred units. Existing aliases resolve in the full source context solely to obtain canonical unit metadata. Mapped incoming aliases remain aliases. Every literal then passes the scalar converter, including numeric bounds and finite conversion checks. No partial result on failure, no source/project mutation, and parser/resolution causes remain available in source-located errors. Unknown type-choice names and invalid units are errors.

This layer does not preserve unchanged authored expressions/font stacks by itself. The source-file planner must compare actual exporter projections before replacing authored values. No canonical file edits, lock persistence, contextual graph/equivalence proof or user-facing import is included.
