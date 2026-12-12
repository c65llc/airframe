# Controlled scalar calculations

- **Status:** Implemented (draft PR stack)
- **Date:** 2026-12-12
- **Related:** #198

Number, dimension and duration tokens may use an Airframe recipe as their
$value: `{"from":"{space.unit}","expression":"value * 2"}`. The source has
the same type as the result. Arithmetic supports +, -, *, /, parentheses,
unary signs, min, max, clamp and calc. Only `value` names source data.
Expressions are bounded to 1024 characters and 64 nested parentheses.

Dimensions and durations retain their source unit. Addition and comparisons
require matching dimensions (unitless zero can promote); multiplication and
division track powers, and the result must have the declared type. Nonfinite
intermediates, division by zero, unknown names and extra recipe fields fail
with an actionable diagnostic. The source remains a normal dependency edge.

Resolution computes each mode independently, including chained recipes. Validation
covers the shared fallback and compatible unions of reachable mode keys, including
partial contexts used by exporters, with at most 4096 distinct contexts.
Editors retain recipes; native and designer-tool output writes resolved values.
This is an Airframe extension, not DTCG or arbitrary JavaScript. Existing
relative color arithmetic remains unchanged. Initial authoring uses the raw
value editor; a calculation-specific visual form is outside this change.
