# Figma identity lock edit planning

- **Status:** Computed lock editor for #145 after reader #233.
- **Date:** 2026-12-12.
- **Related:** Identity placement in the Figma mapping spec.

Plan native/plugin/REST identity updates for one explicitly selected file without writing. Updates name a canonical token and supply its observed ID and/or publish key; absent fields preserve known identity, never clear it or invent another. Repeated consistent updates merge; contradictory updates fail. Preserve unknown fields, other files, collections, styles and exact numeric values. Validate the complete proposed identity index before returning bytes, so cross-token ID/key conflicts cannot produce a partial plan.

Nil source means no lock; no updates preserve source bytes exactly. Changed output is deterministic pretty JSON with a newline. Bounds:100000 update records,16MiB proposed JSON,64 nesting levels while formatting, plus reader limits. Preflight formatting expansion before allocation. This editor does not determine ownership, derive missing keys, rename/delete mappings, authenticate Figma, approve writes or update canonical tokens. The caller must establish file ownership and compose it with the final source/proof/conflict plan.
