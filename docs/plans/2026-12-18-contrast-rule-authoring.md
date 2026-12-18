# Contrast rule authoring delivery

1. Add failing core consumer tests for local create/edit/remove, missing/duplicate
   records, invalid schemas and semantic references, inherited-rule ownership,
   comment/order preservation and generated-output/lint plans.
2. Implement the minimum shared-core reader/planner through the existing YAML
   node and transaction pipeline; retain all original causes and source paths.
3. Expose typed WASM operations; verify input immutability, invalid edits and the
   existing host ledger's stale-snapshot/source ownership checks.
4. Follow the existing app-design inspector pattern for Contrast create/edit and
   remove. Test empty matrices, rules that yield no cells, background ordering,
   axis selection, accessible fields, Preview/Save and reopen.
5. Replay the real Corten fixture in browser and supported embedded host, compare
   CLI regeneration and run existing full affected gates. Record exact commits
   and residual manual checks. Submit focused stacked PRs if core/bridge/UI work
   exceeds one review; require clean current-head reviews and green CI.

## Publication layers

Keep each layer independently buildable, in this order:

1. Go policy reader/planner and consumer tests, with the spec/plan.
2. WASM dispatch, typed client and production embedded-host operation guards and
   replay, including protocol and ownership tests.
3. Shared edit-form inactive fields/current-application navigation and regressions.
4. Contrast routes, controls, read-only inspection and browser/unit regressions.
5. Bounded native control driver, isolated integration fixture/suite and final
   verification evidence. The production host support precedes the UI routes;
   native test controls do not grant file or selector capabilities.

No layer may be merged on a stale review or partial CI pass. Record exact
commit evidence after creating the focused stack, and retain fixture contents
from private Corten only in local evidence.
