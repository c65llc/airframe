# Figma MCP workflow verification

- **Related:** #150

The first snapshot diff tests failed because neither the agent catalog nor the
read-only MCP server offered the named tool. The new tool reuses the native
snapshot comparer and CLI load exclusions. The real CLI transport and agent
panel's in-memory call compare a generated snapshot with no differences and a
changed native scalar with a contextual finding. The configured snapshot and
explicit project-relative source are both exercised, including a snapshot
inside the token content directory. No changes are returned or written.

Targeted MCP, CLI and skill tests passed; the CLI result and fenced output
match the actual `airframe figma diff` command. Invalid or unavailable
snapshots, invalid project configuration and a synthetic filesystem error
are refused, and the I/O cause remains available without entering model-facing
text. The new diff handler has 97% focused statement coverage. Go vet passed.
The executable agent guide now demonstrates the missing snapshot recovery
message, and its MCP transcript passes.

The import tool, its fresh review/version check, actual persistence and the
complete workflow's protected CI verification remain subsequent work.
