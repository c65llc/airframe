# Dimension authoring guidance

Part of #106. Corten's actual token-context dogfood initially entered "30px" after
reading the effective CSS value. Preview correctly refused it, but the generic
hint did not explain the required dimension object. Shared, density and all
configured/added mode value fields now show a valid {value, unit} example, a quoted
alias and the canonical px/rem unit choices. Validation and file-writing behavior
are unchanged; this is guidance, not new structured number/unit controls.

The first fresh-checkout unit invocation needed the existing core package built.
After that setup, the regression failed on the missing dimension hint while 20
existing tests passed; all 21 form tests pass after the change. The complete web
build/lint/unit gate passes: 54 core, 614 app and 82 extension cases. Full Go
race/vet/build, WASM and design gates pass. Exact tested source belongs in the PR.

Three rendered cases pass across Chromium, WebKit and Firefox, with zero skips,
flaky or unexpected results. They retain invalid-string refusal and no-write
checks, save a shared value plus a combined platform/environment override, verify
both native outputs, reopen source, run Axe and pointer-focus the complete field
at 390px. Strict console/CSP assertions finish before evidence screenshots because
WebKit's capture utility injects a stylesheet. Desktop and narrow screenshots
were inspected; they are evidence, not snapshot baselines. The regression uses
the repository's normal test host; real read-only-folder author/download/reopen
was observed in Corten's separately recorded context flow.

Audit: arch-11 items 37/38 (keyboard/native focus) observed; 59/61 (Axe) passed;
62 (390px wrapping and field visibility) observed; 65 (shared authoring UI) uses the
same form metadata in existing hosts. No new control or platform primitive is
introduced. This gives up a dedicated number/unit editor: authors still enter
DTCG JSON, now with correct examples beside every supported dimension context.

Evidence: dimension-guidance-real-red.log, dimension-guidance-green.log,
dimension-guidance-full-web.log, dimension-guidance-e2e-final.log,
dimension-guidance-e2e.json, dimension-guidance-rendered/ and
dimension-guidance-go-design-gate.log under
/private/tmp/corten-buildout.8CY781/native-contract-validation.

The first complete CI browser run passed 386 cases and failed this new Chromium
case: edge-aligned scrolling left a fractional CSS pixel clipped (intersection
ratio 0.9983786940574646). The test now uses native centered scrolling before
requiring the same ratio of 1 and real pointer focus. All three focused engines
pass again, with zero skips/flaky/unexpected results; lint passes. This changes
only test positioning, not the visibility requirement or application layout.

Not verified: a passing complete browser suite, packaged desktop/VS Code hosts, live Corten
font propagation, every environment combination or full screen-reader navigation.
No dependencies, new CI jobs, generated-file edits or validation bypasses. #106
remains open for its wider acceptance.
