# Typed defaults delivery

- **Status:** Live
- **Date:** 2026-12-13
- **Related:** #273

Two focused layers: the byte-preserving draft adapter, then visible controls and
round-trip acceptance.

1. Write failing consumer tests for canonical type coverage, safe/intermediate
   integer drafts, Unicode/multiline strings, false/zero/empty defaults, enum
   choices and preservation. Add the minimum pure draft adapter and native controls.
2. Reproduce missing controls in the production form, then wire the controls into
   the existing Runtime properties draft. Preserve raw editing, inheritance/reset,
   source ownership and stale-preview invalidation; add actual round-trip tests.
3. Dogfood actual Corten in disposable memory, inspect captures and generated native
   defaults; run appropriate complete local builds/gates before a focused draft PR.
   Require fresh exact-head clean review and all original CI before protected merge.
