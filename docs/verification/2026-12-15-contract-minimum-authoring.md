# Integer minimum authoring

Part of #310. The first new unit suite failed because the helper did not exist.
The new and existing default suites then passed 44 cases through the shared browser
resource gate. A pure Node regression also first demonstrated that converting
-9007199254740993 would lose a digit. Decimal normalization now preserves equivalent
numeric spelling while keeping precision-losing and underflow inputs as strings for
canonical Preview refusal. No browser process was used by that pure data check.
The actual workspace typecheck passed. No dependency or job was added.

Full web build/lint/unit gate passed, including 598 app tests. The focused three
component-defaults cases passed in Chromium, WebKit and Firefox: nine expected,
zero skipped, flaky or unexpected. Exact SHA and logs belong in the PR evidence.
The flow preserves invalid drafts without writes, saves default 2/minimum 1.5,
reopens both controls, checks actual generated Swift/Kotlin comparisons, dismisses
the narrow Inspector, performs a real pointer edit, removes the minimum, saves
and reopens the unconstrained source.

This depends on the narrow-pane foundation for #319. Earlier three-browser traces
preserved the overlay intercepting Save. A later WebKit-only failure was caused
by Playwright screenshot synchronization injecting `body {}` styles into the
strict-CSP document. The trace timing and installed screenshotter implementation
identified the source. Screenshot evidence now runs after the complete functional
flow's zero-error/zero-CSP assertions; no policy or assertion was relaxed.

Evidence under /private/tmp/corten-buildout.8CY781/native-contract-validation:
minimum-full-web-test.log, minimum-e2e-results.json, minimum-browser-gates-final.log.
Original failure traces and minimum-rendered-evidence remain available. Browser
plugin not available; used the existing locked production-build Playwright lane.
Use labeled native inputs and the existing disabled fieldset/transaction; the control
does not write source until Preview and Save accept the complete draft.

Not verified here: packaged desktop interaction, real Corten shared/platform/context
transactions and both live outliner hosts, property/type creation, enum choice,
preset or event-payload controls. Those remaining #310/#297 acceptance items are not
closed by this integer-constraint slice.
