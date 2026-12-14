# Canonical metadata proof

- **Status:** Final metadata check for #145.
- **Date:** 2026-12-13.
- **Related:** Native metadata request planning.

Seal the expected known canonical metadata separately from public edit requests. Existing tokens begin with their original metadata; new tokens begin with the loaded value-only proposal. Apply only the selected descriptions, scopes and tiers. Reject a value-only proposal that already changes existing metadata. The final checker must reject altered or missing/extra known metadata, including unselected tokens, while treating formatting-only line changes and empty advisory maps as equivalent. Explicit empty Figma scopes remain distinct from inference.

This complements the declared-value/native proof; it does not authorize writes or establish remote identity. Unknown source extensions rely on the shared source editor's preservation contract and tests, not this model-level proof.
