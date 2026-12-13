# Figma scalar conversion plan

Part of #145; depends on mapping PR212.

1. Write failing consumer tests for unitless native FLOAT dimensions/durations/weights and mapped aliases, with located failures for invalid types, units and numeric bounds.
2. Implement one private pure converter, using the existing color parser and typed token values. No new dependencies or writes.
3. Cover native DTCG unit objects and font families, finite conversion limits and source immutability.
4. Run importer race/coverage, full Go/vet/build/WASM gate and review. Source-preserving canonical planning and proof follow in separate layers.
