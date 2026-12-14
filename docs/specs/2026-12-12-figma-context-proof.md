# Contextual Figma value proof

- **Status:** Value proof application boundary for #145.
- **Date:** 2026-12-12.
- **Related:** Native comparison and value draft specs.

Check a fully loaded proposed project against a sealed value draft and the original project. Configuration must match. Existing tokens retain their type and source file/path; only draft tokens may be added, and no token may disappear. In every relevant old/new/dependency/source/export context, selected changed cells retain the exact normalized authored definition and match incoming raw native values through the actual exporter. Selected unchanged cells and all unselected existing cells retain their original own definitions, so legitimate downstream alias effects remain allowed. New tokens inherit the selected base definition outside imported modes. Alias targets and derived arithmetic are definitions, not merely resolved values.

Enumerate only relevant axes, at most4096 contexts per token. Preflight an aggregate comparison budget of1,000,000 before allocating contexts or comparing records. A failed check returns no proof, with a source-located actionable error. Reject invalid final token graphs. This proof covers values, canonical types and source placement, not metadata, identity locks, unrelated source files, full build/lint or write conflict approval. Those checks must compose before import writes are offered.

The shared fallback is observable independently of fully assigned native contexts through JSON/Tokens Studio exports. Seal planned defaults in the private draft and check them separately; unrelated or unplanned fallback changes are invalid even when every axis value has an override. The actual exporter currently considers all loaded axes during probing, so projection also has a conservative global4096-context/1000000-work budget before emission. Dependency-only proof preflights cannot substitute for that guard.

Partially constrained mode declarations are also exported independently by JSON/Tokens Studio. Seal mode deltas alongside planned defaults and compare the complete authored mode map against original declarations plus the sealed edits, including missing/extra keys, before contextual comparisons. This protects masked partial declarations as well as the unconstrained fallback.
