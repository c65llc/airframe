# Figma drift delivery plan

- **Related:** #148
- **Spec:** [Offline Figma snapshot drift](../specs/2026-12-19-figma-drift.md)

1. Failing-first core tests for round-trip agreement, one changed value,
   missing and extra variables, and context/alias handling. Reuse native export
   and import policy for offline comparison and enforce bounded work.
2. Add the config/schema, source discovery and lint integration. Add one firing
   and one clean configured snapshot self-test fixture, rule documentation and
   shared-host scope/diagnostic parity coverage.
3. Add CLI text, JSON and Markdown, exit codes, help and reference examples.
   Verify round-trip, malformed and absent inputs end to end, plus browser and
   VS Code lint surfaces through the shared core.

Each layer runs the repository's Go, native and web checks applicable to its
changed paths. Close #148 after all layers are merged and CI is green.
