# Figma scope overrides

Part of #144, following the contract in [the Figma spec](../specs/2026-12-12-figma.md#51-scopes-by-role).

1. Add failing parser/schema and emitter tests for an explicit scope list, an empty list, invalid names/combinations, and metadata on an override declaration.
2. Preserve optional scope metadata on a token. Use canonical Plugin API names in source; convert STROKE_COLOR and FONT_WEIGHT only at the native DTCG boundary. Explicit metadata wins over inferred names and primitive defaults. Alias fallback respects a target’s explicit list.
3. Validate the object, scope names, duplicates, and exclusive ALL_SCOPES/ALL_FILLS combinations before emission. Source metadata is descriptive, so only the first declaration may set it. No IDs or credentials enter token files.
4. Extend the hand-authored JSON Schema, document usage and native empty-list limits, run Go/race/vet/WASM and the affected web gates, then submit a focused PR. Native import testing verifies the known wire spellings rather than assuming Plugin API names work in files.

The scope names follow [Figma VariableScope](https://developers.figma.com/docs/plugins/api/VariableScope/); no dependency is added. This slice validates scope names/combinations, rather than inferring extra constraints from token names.
