# Authoring response ownership verification

- **Related:** #244
- **Status:** Full local validation passed; current-head CI/review required

Four rendered component tests failed first: a stale preview enabled Save, its
error appeared over a newer draft, a project replacement received an old preview,
and a completed save cleared newer text. A follow-up no-op superseding-request
case exposed busy state stuck after invalidation. The implementation fences
preview/save replies by draft revision, request, record, host and mounted lifetime;
preview additionally checks source identity. It preserves current save behavior
and leaves native fields editable during I/O.

Fourteen controlled-promise tests cover these failures plus fresh preview/save,
latest-request ordering, stale save errors, disposal and releasing busy state.
Full workspace lint/build/unit, browser correctness/performance and native
integration are pending. Manual visual and assistive-technology checks are not
claimed. No dependencies, lockfiles, generated contracts or CI changes.

Full validation passed at 2a0563b8fc89d3f35ffbd19a1e3b8de02371820a after
inheriting the refreshed #239 parent and main Figma/schema integration: Go vet,
all Go tests, WASM-linked tests/design checks, complete builds/lint, 53 core +
74 extension + 411 app unit cases, 290 browser correctness cases and one serial
performance case (nine existing capability skips), and all 43 native cases in
seven VS Code 1.105.0 suites. The following evidence update changes only this
verification document; production and test sources remain identical. A fresh
automated review and the required CI Gate must still pass before merge.
