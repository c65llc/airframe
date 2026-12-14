# Native Figma metadata planning

- **Status:** Metadata requests for #145 after scope editor #234.
- **Date:** 2026-12-12.
- **Related:** Figma import, value proof and scope contracts.

Compose description/scope and explicitly selected tier edits with a value draft through the existing batch editor. Metadata is independent of unchanged value markers. Preserve existing authored metadata when source facts match the actual proposed exporter policy. For existing tokens, strip only the exact generated tier/owner/widget suffix established by that token's actual export; preserve new-token descriptions verbatim. Convert native STROKE and numeric FONT_STYLE to canonical scope names, retaining STRING FONT_STYLE. Do not invent per-variable code syntax or publishing fields absent from the canonical model: report mismatches with the source variable and corrective policy choice.

Metadata for one variable must be consistent across all imported modes; reject conflicting snapshots. Missing scope metadata retains existing overrides and reports uncertainty. Keep original value requests, locations and custom source extensions through the shared editor. Cap reported policy findings at100, counting the remainder. No writes, lock changes, full metadata proof or native command are exposed here; final canonical load/build/lint and value/metadata proof must compose before writes.
