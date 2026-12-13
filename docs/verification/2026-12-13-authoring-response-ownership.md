# Authoring response ownership verification

- **Related:** #244
- **Status:** Focused regressions passed; full validation pending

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
