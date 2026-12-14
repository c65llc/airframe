# Component variant controls

- **Related:** Airframe #282; Corten #7/#9
- **Initial tested source:** `00ae60a90535e4bf188180ea2605118fc5094cf2`
- **Reset regression source:** `278815e` (complete web/browser/native gate repeated)

The component editor exposes IDs, multiline descriptions, owned-token selection,
add/remove/reorder and explicit-empty replacement controls. They edit its existing
JSON draft; optional fields stay omitted until edited. Malformed JSON stays
repairable, and duplicate/empty IDs or unowned tokens are refused without writes.
A shared-origin note distinguishes inherited versus local definitions. Reset uses
the existing null-removes-local-key operation and disables competing list edits.

| Local check | Result |
|---|---|
| Full Go vet/tests, WASM vet/build, CLI build and design checks | Passed |
| Complete web lint/build/unit gate | 677 core/app/extension cases pass after the reset regression |
| Full three-engine browser correctness/performance | 338 correctness and one performance pass; existing seven/two capability skips unchanged |
| Actual native extension suites | All eight suites, 51 existing cases pass |
| Current macOS desktop build, Rust tests and Clippy | Passed, 106 Rust and 39 desktop host cases; debug symbols and incremental artifacts disabled locally to conserve disk |

New browser cases exercise real labelled controls, ordering/focus, Preview/Save,
reopen, explicit empty replacement and shared reset. They preserve base/token/
configuration bytes and unrelated component metadata. Generated Swift/Kotlin stay
identical through variant list changes: this metadata adds no runtime dispatch.
Axe runs in light and dark appearance; production CSP reports remain empty in all
three engines. The production native embed capture was visually inspected after
its multiline description sizing correction; both Unicode lines remain visible.
The capture is isolated Chromium, not a physical desktop screenshot.

Failing-first unit cases reproduced missing controls and repeated-empty focus loss.
Visual inspection found clipped descriptions; a browser assertion failed in all
three engines before the content-sizing fix. A full browser run later failed with
ENOSPC while recording traces. Only this task’s completed Rust build cache was
removed, then the unchanged full browser/native gate passed. No assertions,
timeouts, retries, capability skips or security policy were relaxed.

Automated review reproduced reset being blocked by a discarded malformed draft.
Two failing-first unit cases cover variants and runtime contracts; the browser
round trip now resets malformed variant JSON. Disabled fields are excluded before
parsing using the same predicate that disables their controls, and cancellation
retains the original draft. Complete lint/build/unit, three-engine browser and
all 51 native cases pass again. Go and Rust code are unchanged from the initial
verification above.

Not verified: variant-specific native Apply/save/reopen, actual Corten variant
editing, physical input, assistive technology or new runtime variant dispatch.
Those native authoring checks remain the next layer; #282 remains open.


After inheriting the backend’s strict malformed-record fix without rewriting
reviewed commits, real browser cases confirm that null descriptions/token lists
stay visible, report the named field and next step, and change no files. Complete
lint/build/677-unit, 338-browser/one-performance and 51-native gates pass at
`f9dbeb7`. Existing rendering, skips, limits and authorization are unchanged.
