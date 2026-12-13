# Figma import delivery plan

- **Status:** Active, part of #145.
- **Date:** 2026-12-12.
- **Related:** [spec](../specs/2026-12-12-figma-import.md), PR #185.

1. Bounded native reader and source records, with regression tests first.
2. Mapping and canonical edit planning, including lock identity and tiers.
3. Equivalence proof over the proposed project and incoming modes.
4. Confined CLI, then previewed app/MCP integration and executable guide.

Each slice is a focused dependent PR, builds and tests on its own, and
states what is not delivered. Preserve the active Tokens Studio reader
stack (#188 onwards); share an abstraction only after both formats need
it. The first reader uses the existing ordered JSON parser and standard
filesystem interfaces, with no dependency additions.

For each slice, run focused tests red then green, the full Go/vet/wasm
checks, and affected build/app/site gates. The reader does not change the
app menu, write token files or claim a complete import command.
