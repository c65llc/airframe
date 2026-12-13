# Token batch preview planning

- **Status:** Source-edit prerequisite for Figma #145.
- **Date:** 2026-12-12.
- **Related:** #145, #150; integration batch ADR.

Plan up to4096 token edits on one loaded project and shared ordered JSON documents. Reject duplicate canonical token names and invalid edits without returning partial results. Permit forward aliases because the whole edited project is validated after the batch. Preserve existing single-token errors, file confinement, source layout and formatting. Check the final token graph for unresolved/type-conflicting aliases, contextual cycles and ambiguous modes, then run the existing full preview pipeline once to load, build and lint all resulting sources. Refused plans have no generated outputs and write nothing. This API computes only; no MCP write tool, filesystem writer or Figma equivalence claim is added. RecordVersion is empty because the batch does not name one record; later import conflict control covers the whole project.
