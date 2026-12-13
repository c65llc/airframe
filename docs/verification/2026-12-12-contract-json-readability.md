# Component contract JSON readability verification

- **Status:** Verified authoring changes; final current-main integration results are recorded in the PR
- **Related:** #222, #232

The form regression failed first: a reopened property map was a single compact
line. After the fix all 20 existing/new edit-form cases pass. The fixture checks
Unicode defaults, boolean state values, event payloads, parsed value preservation
and no prepared edits when every field retains its initial text. Component JSON
now uses two-space indentation; token and axis serialization are unchanged.
Native textareas size JSON to 2–18 lines and retain vertical resizing/scrolling.

The real component-editor E2E adds readable multiline content and actual fitting
height checks before editing and after save/reopen, along with source preservation
on open and existing Swift/Kotlin generation and invalid-state refusal checks.
Full Go, web build/unit/browser and native extension gates remain required before
publication. Local browser work uses the shared coordinator, two unit workers and
one browser worker; test assertions/deadlines and all browser projects remain.

No dependency, lockfile, CI configuration or source grammar changes. Release notes
come from the existing release automation. This presentation fix does not supply
specialized typed property controls or certify the full environment/variant matrix.
Windows/macOS desktop shell packaging and assistive-technology certification are
not manually verified by this web-field change.

The first full-gate attempt passed Go checks but used a newer local Starboard CLI
than CI and reported three stale SVGs. Rechecking with CI-pinned Starboard v0.11.0
and Gantry v0.16.0 passed without regenerating or changing any SVG. Final validation
uses those pinned releases. The original failed attempt remains evidence.

The final web gate initially stopped at lint findings in the new tests (explicit
missing-field guards and regex spacing syntax). Those test-only corrections keep
the assertions identical; corrected ESLint and all workspace type checks pass.
Go/design checks passed at ea1255b, with their source unchanged by this correction.

All three browser projects then reproduced a remaining layout defect: textarea
rows were correctly 10, but shared `.field textarea` CSS forced control height.
The other 282 cases passed, with nine existing capability skips. The edit-field
style now allows native rows to determine height while retaining resizing. The
original trace/DOM evidence is retained; visible-content assertions are unchanged.

The subsequent full browser run passed 284 cases and exposed a variation-focus
race in Chromium. A deferred focus callback redirected the next field edit into
the variation JSON. Three deterministic focus cases failed before the fix; all
four focus-policy cases and the 20 form cases now pass. Pending focus is cancelled
on context change or unmount and respects newer focus and project ownership.
The existing real variant flow also checks both field values before Preview.
Full browser and native extension verification of the combined fix remains pending.

The combined gate caught a nullable reference captured by the focus test cleanup
callback. The harness now captures the non-null container before awaiting cleanup.
A fifth focus case also checks project changes when the next project reuses the
same field ID. The original failed type-check log is retained.

At cf2527b all workspace units and 285 browser cases passed (nine existing skips).
The native gate then failed before its tokens cases with ENOTSOCK caused by the
long checkout-based user-data path (#235). Two filesystem regressions were added
before the short-profile helper; all suites now use unique temporary profiles
and collect their full diagnostic profile in finally. Native verification of
this driver correction remains pending. Browser application sources are unchanged
by the driver correction, so the completed browser evidence remains applicable.

Full validation at 57f18dc passed after incorporating token/import main changes:
Go vet/tests, WASM vet/parity and CI-pinned design checks; complete workspace
lint/build with 53 core + 74 extension + 397 app unit cases; 287 correctness
and one serial performance case (nine existing skips); and all seven native
suites (43 cases). Complete native profiles were collected without errors.
The next main update adds only the Usage view and its browser case; the final
combined web/native integration is being checked and recorded in the PR table.
No passed result is claimed for that integration until its gate finishes.

The Usage-view integration at 62078f0 passed the complete workspace gate (53 core,
74 extension, 397 app cases), 290 browser correctness cases plus one serial
performance case (nine existing capability skips), and all 43 native cases in
seven suites. Main subsequently added Figma mapping and bounded schema tests;
the refreshed integration requires its Go/design and full web/native gates before
merge. PR239 remains draft while that local validation finishes. Its previous
required GitHub gate failed solely because a draft has no current-head automated
review; no failed test is being rerun unchanged.

## Native page reload ownership (#249)

The Windows child integration failed two Preview waits with a late file-reload
notice. A fake-timer regression proves a queued reload survives a token-page
rerender and reaches the replacement page; its new-invalidation control passes.
Dropping a page now cancels its pending notification. The complete native gate
and unchanged Windows cases must pass before treating their failures as resolved.
The source snapshot and project/write guards, assertions and deadlines are kept.

The native timer fix at cd28ce9005535f7157a26cb8f5a5a6cb8fa582d1 passed the
complete workspace build/lint/unit gate (53 core, 397 app, 76 extension cases)
and all 43 native cases in seven suites. The refreshed main integration at
4202b0813c44e0f6f473dbbeab5e4751ee002530 passed full Go vet/tests, WASM-linked
tests/design checks, the complete desktop build/test/Clippy gate (108 Rust and
35 desktop-host cases). Incoming changes were Figma reading and native-watcher
test synchronization, preserving the tested UI/extension source.

Main then added only the shared test coordinator; all ten coordinator tests pass
at 829d1ba428f82beb797a508a7157ce8b564eb4e2. Production app and browser-test
sources are unchanged from the 62078f0 browser gate, and extension source/tests
are unchanged from cd28ce9's complete native gate. The following evidence update
is documentation only. The child #247 must inherit this fix and pass the unchanged
Windows cases before their earlier failures are considered resolved. #249 stays
open for that combined verification. Current-head CI/review remain required.

The full GitHub checks passed at 1c83ad3dfacb3ffec2da05235d85cc79458061c5.
Main's subsequent #236 Figma importer integration at
46f1a1654a38528c6a284ec51ef5ecac50cb9a7b preserves the entire tested web/
and scripts/ trees (git diff is empty). All Go sources/tests plus go.mod/go.sum
are byte-identical to the d31e1be website integration, whose full Go vet/tests,
WASM-linked tests and design checks passed. No local browser/native rerun is
claimed for this unchanged UI integration. The following verification update is
documentation only; fresh current-head CI and automated review remain required.
The child Preview reload failure remains open in #247/#249.
