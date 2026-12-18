# Contrast rule authoring

Part of #354, discovered while dogfooding Corten's shared error roles.

## Change and design

Contrast now lists policies independently of measured cells and opens structured
create/edit controls for ID, foreground, ordered bottom-first background layers,
minimum ratio and declared context axes. Imported policies expose their fields
read-only. Local edits use the normal source/generated-output Preview and host
write ledger. ID changes navigate only after a current successful application;
removal disables ignored required controls while retaining their drafts. Layer
add/move/remove returns keyboard focus to the affected selector.

The existing inspector-form pattern, field groups, native controls and shared
spacing tokens apply. No new platform ruling or schema vocabulary is introduced.
The tradeoff is deliberate: other invariant kinds are preserved, without adding
editors for them. Contrast remains calculated by the core.

## Evidence collected before publication

- Failing-first Go reader/planner, typed bridge/client, structured-control,
  stale-completion, minimum, removal and focus regressions were retained.
- An additional failing regression caught an invalid preservation fixture:
  max-chroma selects with `only`/`match`, not `tokens`. Fixtures now exercise an
  actual valid unrelated policy. The validation rule was unchanged.
- Final core commit `50c01b5107e3cd170e7d3c8e1eeaec2deae487bb` passed
  gofmt, Go vet, the complete Go test suite, and WASM vet/link/dependency checks
  and linked classic-JSON tests in an independent exact-commit archive.
- The complete web lint/typecheck/production/embed build and budgets passed
  after the final fixes: 737 app, 87 extension unit and 63 core tests.
- The broad browser run passed 453 functional cases with 15 existing platform
  skips. Its performance lane passed the supported Chromium case; the existing
  WebKit/Firefox exclusions remained unchanged. Before that pass, all three
  engines caught an unnecessarily changed empty-state sentence. The original
  sentence was restored, and its regression now also opens Create without writes.
- After the parser/preservation fixes, all 24 affected browser cases passed in
  Chromium/WebKit/Firefox: structured authoring, layer focus/order, save/reopen,
  inherited inspection, source-byte preservation, empty entry, invalid/stale
  refusal, matrix filters/ratios, YAML stream refusal and first-rule note retention.
  Authoring and inherited inspection passed light/dark axe and CSP checks.
- All 64 native extension cases across nine suites passed. The five contrast
  cases also passed against disposable actual Corten sources using VS Code
  1.105. Actual labelled webview controls drove Preview/Apply. Apply retained
  dirty buffers until explicit save; reopen recovered values. Stale/invalid edits,
  forged extra paths and invalid YAML streams preserved source/disk bytes. A
  missing-file case observed the real SDK deletion notification before testing
  fresh creation; its original stale attempt was correctly refused, not overwritten.
- Desktop build, 144 Rust tests, clippy and 40 desktop-host tests passed after
  the final fixes. Existing build caches were used; no dependencies or jobs added.
- Automated core review found that a second YAML document could be silently
  dropped. Nine failing-first create/edit/remove cases reproduced valid, empty
  and malformed suffix loss. The existing single-document decoder now rejects
  all of them before planning, with source path, cause and next step. Core,
  bridge, real browser and native-webview rejection cases passed.
- The source-preservation audit additionally reproduced comments lost when
  creating the first rule, then on reopening/removing it. Retaining file-leading
  YAML notes on creation/removal passes consumer and actual browser cycle tests,
  including preservation before unrelated policies. No YAML text parser added.
- Corten's actual source fixture passed authoring in all three browser engines:
  its error foreground/surface rule covered appearance, density, platform and
  text-scale (36 combinations). A minimum of 7 exposed 18 expected failing
  combinations. Removal restored the original policy bytes. All unrelated
  source/generated files stayed unchanged.
- Independent CLI lint of those snapshots was clean before authoring and
  reported the expected `contrast-below` finding afterward: 5.35:1 in light,
  minimum 7. The CLI reports that identical failure once; the matrix retains
  all 18 affected combinations. There were no other errors or warnings.
- CLI regeneration exactly matched all 75 captured Swift, Kotlin and color-set
  outputs. These policy edits did not change generated native values. The real
  Corten checkout was untouched; private fixture contents are not published in
  this repository.
- Airframe's full design-check passed using the existing pinned design tools.

Browser plugin was unavailable; validation used the repository's Playwright
workflow. Earlier optional WebKit screenshot capture injected Playwright's
synchronization stylesheet and caused CSP reports after functional/axe checks.
Optional capture was separated from the functional test; all original CSP,
accessibility and authoring assertions remained in place. Retained images were
inspected, and no local visual baseline was committed.

## Remaining verification

The core layer is published in PR #355; its addressed review finding was resolved
and fresh current-head automated review and CI are required. Split and publish
the remaining bridge, shared form, UI and native-host layers with exact-commit
evidence and independent validation. No layer may merge on partial CI or a stale
review. The feature is not merged yet.

This does not close broader #310 or Corten's scene/lifecycle follow-up #120.
VoiceOver/TalkBack, IME, device/performance and complete native-shell acceptance
remain tracked separately. No collaboration, accounts, sync or cloud feature is
included. Actual native macOS/Android rendered color consumption was verified by
Corten's merged error-role changes; CLI equality here alone does not repeat that
native rendering audit.
