# Figma contextual authored-value planning

- **Status:** Private value-planning slice of #145 after exporter projection.
- **Date:** 2026-12-12.
- **Related:** #145; Figma projection preservation.

Compute value edits for one token without editing files. Preserve its own authored values and alias/derive edges in every context outside changed incoming constraints. An unchanged incoming projection retains that context's original authored value. Never freeze an untouched alias to its resolved literal. New tokens need a value covering the configured base context; unspecified contexts then inherit that value.

Enumerate only axes mentioned by this token or the incoming constraints, with at most4096 contexts and65536 comparisons budgeted for incoming records, existing modes and possible guard cells. Reject conflicting overlapping inputs, invalid constraints and missing values with a located error and no partial plan. Inherited base tokens cannot be changed. Metadata is independent.

Retain existing definitions, then add or replace the smallest necessary contextual cells in increasing specificity. CSS base constraints are represented through the shared default plus explicit nonbase guards; native-only axes can retain explicit base constraints. Preserve untouched authored definition objects. No serialization, filesystem writes, graph proof, lock or public entry point is included. A later source planner and independent whole-project proof must validate the final edited system before exposing writes.
