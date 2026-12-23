# Figma MCP workflow plan

- **Related:** #150
- **Spec:** [Figma MCP workflow](../specs/2026-12-19-figma-mcp-workflow.md)

1. Test snapshot drift through MCP and the in-memory agent, including default
   configuration, explicit source overrides, fencing, invalid paths and the
   read-only list. Reuse the native drift comparer and offline project loading.
2. Expose the reviewed import plan and apply boundary. Test that stale plans,
   missing approvals and filesystem conflicts refuse writes, and that the app
   receives the same checked proposal without direct persistence.
3. Complete the workflow descriptions, agent instructions and skill installation
   regressions. Run full local and protected CI gates for each layer.
