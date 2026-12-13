# Host the offline suite plugin in Airframe

- **Status:** Accepted for implementation; plugin not yet delivered
- **Date:** 2026-12-13
- **Related:** #146; c65llc/starboard#107
- **Extends:** [Figma mapping spec](../specs/2026-12-12-figma.md)

## Context

Airframe is the first suite tool to need Figma writes. The issue specifies an
ordinary TypeScript plugin built by the existing pnpm workspace; later Starboard
frame drawing belongs in the same plugin. Variables and effect/text styles are
available locally through the Plugin API. The offline app must not inherit the
Enterprise-only REST authentication or network requirements.

## Decision

Use `web/figma-plugin/` in Airframe, with pure validated domain/transport and
planning modules, an application approval session, thin Figma infrastructure,
and an offline bundled UI. Reuse the existing compiler/build tools before adding
packages. The manifest denies all network access. Keep persistent object IDs in
explicit portable `figma.lock.json` artifacts rather than hidden workflow state.
Record declared mode capacity and file-key provenance in review; do not invent
private API access or mutate the file to discover its plan limit.

## Consequences

The package joins workspace build/lint/tests and the full relevant CI gate.
Starboard drawing can reuse the native port and UI shell while adding its own
domain modules. Plugin-pull transport needs a real #145 reader and proof route;
UI delivery alone does not complete the round trip. Native development-plugin
loading must be tested independently from remote API execution. Community
publication remains a separate explicitly approved action.
