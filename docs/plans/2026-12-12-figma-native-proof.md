# Native value proof implementation

1. Write failing raw-record tests exposing subnormal duration conversion loss, changed values hidden by float32/rounding, alias fallback literals and malformed values.
2. Decode raw values using fixed native comparison units, without consulting canonical units, and compare with explicit unchanged-only quantization rules.
3. Verify documented number/color/font tolerances and actual emitter data; retain original source errors. Run scoped race/coverage and full local gates before review.
4. Compose this primitive with contextual whole-project proof in a subsequent focused PR; do not expose writes here.
