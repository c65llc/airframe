# Figma import record mapping

Part of #145, layer 2 after the bounded reader. This implements the mapping contract in the native import spec before value normalization and canonical file planning.

- Match a source variable by a file-scoped ID index, then exact WEB var(--token-name), explicit name mapping, then slash-to-kebab name. A stale identity or a collision is an error, never a silent fallback. Report inferred matches. Validate every resulting name.
- Map known collection names onto configured axes (including the exporter’s combined collection labels and ordered mode labels). Value is the neutral mode only for a single-mode collection. Other spellings require an explicit collection/mode map; every mapped selector is checked against configured axes. Preserve the full source context and derive a canonical selector by omitting configured base values.
- Preserve existing tiers. New variables with any alias mode infer semantic, otherwise primitive; explicit tier mappings must name a configured tier. Report guesses. Bind aliases after all source names have been mapped, so cross-collection order cannot change the result.
- Reject duplicate source identity, ID inconsistencies across modes, two variables targeting one token/context, and missing alias targets. Return no partial mapping on error. Do not write or mutate the project, options or source records.
- Tests first; then minimal implementation. Value/type conversion, canonical files, lock serialization and context-sensitive alias-cycle checking follow before the proof and CLI layers are exposed.
