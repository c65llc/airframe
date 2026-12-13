# Native Figma scalar value conversion

- **Status:** Implemented private conversion slice of #145 after reader/mapping; writable import remains a follow-up.
- **Date:** 2026-12-12.
- **Related:** #145, native import and mapping specs.

## Contract

A pure scalar converter accepts one mapped source record plus the selected canonical token type and unit. The later planner selects those from existing token metadata or an explicit/inferred mapping; this converter never invents types or edits files. It returns a typed tokens.Value or a source-located FigmaError with the original parser cause, without partial results. Aliases use the mapped canonical target and retain the edge; graph/type compatibility is proved later.

Native FLOAT exports use number even when the canonical token is a dimension, duration or font weight. Convert dimensions from px into the selected px/rem unit using an explicit finite positive remBase; convert durations from seconds into selected ms/s. Native DTCG dimension/duration unit objects retain their producer units before conversion. Reject incompatible types, unsupported scalar types, invalid units, invalid numeric shapes, overflow, underflow-to-zero and invalid font weights. Native string/fontFamily values may become canonical fontFamily values only when selected as that type. Colors use the existing DTCG color parser, including its channel and alpha validation.

This layer does not decide whether an unchanged exported literal should preserve an authored color, derived expression or font fallback stack. The planner must compare the incoming record with the real exporter projection before replacing authored values. This converter cannot establish whole-project equivalence, lock identity, overwrite permission or writable source placement.
