# Import compatible Tokens Studio arithmetic

- **Status:** Implemented (draft PR stack)
- **Date:** 2026-12-12
- **Related:** #156, #198

For scalar number, dimension and duration values, translate arithmetic with a
single source reference into an Airframe calculation recipe. Repeated references
to the same source are allowed. The existing typed evaluator, graph validation
and all-theme equivalence checks remain authoritative. Source recipes remain
editable, while designer-tool exports resolve them to literals.

Multiple sources, unit conversion, unit-bearing coefficients, arbitrary names,
nonfinite results and incompatible units produce named errors and no files.
This does not implement all sd-transforms semantics or color modifiers.
Descriptions that differ by theme are rejected rather than silently replaced by
the base description, since Airframe descriptions are not mode-dependent.

Verification must prove concrete source values in at least two theme contexts,
preserved recipe references and atomic refusal for unsupported expressions.
