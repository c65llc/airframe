# Reuse token editing for integration batches

- **Status:** Accepted for implementation.
- **Date:** 2026-12-12.
- **Related:** #145, #150.
- **Extends:** Existing preview and guarded edit pipeline.

## Context

A Figma import can create an alias before its target and edit several tokens in one source file. Planning each edit independently reloads an incomplete project or overwrites another edit. Copying the source editor into importer would duplicate layout, formatting and confinement policy. Importer must not depend on the MCP entry point.

## Decision

Expose a computed-only token batch planner in the existing edit package. Share parsed source documents and mode layout across the batch, then run the existing load/build/lint pipeline once after all mutations. Keep the one-token endpoint's behavior. Integration mapping returns edits to the application entry point, which orchestrates this planner and its independent import proof. No batch write tool is exposed by this prerequisite.

## Consequences

Forward references can be planned without temporary placeholder tokens. Duplicate token requests are rejected. Formatting and source placement remain shared. The batch result has no single record version; a later import entry point must enforce its project-level preview/conflict contract before writes. A future extraction into a shared application package may be appropriate as more hosts consume the planner; that larger refactor is not needed here.
