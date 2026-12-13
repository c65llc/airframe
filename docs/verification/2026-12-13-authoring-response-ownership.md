# Authoring response ownership verification

- **Related:** #244
- **Status:** Source-creation follow-up full gate passed; combined Windows verification pending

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

The current-head review found a first inherited save may gain its local source
while the host write is pending. The awaited-write regression fails on bf7100c
even after executing the real edit callback. Save now accepts only newly created
source paths returned by that callback; Preview and unrelated/local source moves
retain their fences. All 18 focused ownership cases and workspace lint/types pass.
Go/WASM/design sources are unchanged from the complete 2a0563b gate. Full web/native
validation of this follow-up remains pending; the review thread stays unresolved.

The source-creation follow-up at 30e8dfb7d01b5bd727d063dfd2cf3393e754ac43
passed full workspace build/lint (53 core + 415 app + 74 extension units),
290 browser correctness + one serial performance case (nine existing skips),
and all 43 native Mac cases. Its exact-head automated review is clean. Windows
CI then failed two existing Preview waits with a late file-reload notice; the
website separately failed its scrolling-code keyboard rule (#250/#252). Those
failures were not rerun unchanged or counted as passing.

The parent now includes #249's queued-reload cancellation, validated by two
fake-timer cases and the complete 43-case native gate, plus current main. The
combined integration at 29b8254e44415c93d6c291f0c7664a42ee9a505c passes
workspace lint/types. App and browser-test sources are byte-identical to the
complete 30e8dfb gate. The unchanged Windows cases must pass on this combined
head before #249 and its addressed review thread are considered resolved.
