# Authoring response ownership verification

- **Related:** #244; #249
- **Status:** Full local gate passed; current-head CI and review required

The shared token/component form fences Preview and Save replies by request,
draft revision, record, host and mounted lifetime. Preview compares every file
key and content, allowing an unchanged reload while rejecting additions,
removals, renames and unrelated source changes. First inherited saves accept only
new source paths returned by their actual edit callback. Project messages create
a fresh host and keyed form lifetime, including identical-name/file projects.
Loading hides old drafts; read failures retain their cause and name recovery;
project revisions discard late open/reload errors.

The original stale-response regressions and inherited-source save regression
failed before their fixes. Two identical-reload success/error cases and five
embedded lifecycle cases also failed at their intended assertions before this
correction. An initial harness PWA import error was corrected before meaningful
lifecycle failures were recorded. All 31 focused ownership/lifecycle cases pass.

Full validation passed at 56cd66aff5a63b0e0de050aeae03b9da0f1fe669:

- CLI/WASM and complete workspace/embedded production builds; workspace lint/types.
- All 563 unit cases: 53 core, 434 app and 76 extension; ten coordinator tests.
- 293 browser correctness cases and one serial performance case, with nine existing
  capability skips across those lanes. The new embedded round trip runs on all
  three browser projects and checks reload preservation and same-name project reset.
- All 43 native macOS editor cases in seven suites, including initial Preview,
  source-change/re-run refusal and cross-project held-write rejection.

The native cross-project case now requires no stale preview and a loaded fresh
form, because a project switch removes the old Apply action. It retains direct
held-edit PanelRefusal, no dirty files and the replacement project's own bytes.
All other native refusal assertions and deadlines remain unchanged.

An initial gate stopped at pnpm's argument parser before any units ran; explicit
recursive run test corrected the driver. Completed same-SHA builds/lint/coordinator
checks were retained, then all unit/browser/native stages passed. The original
argument failure and staged receipts remain recorded; no failed test was retried.

All Go sources/tests/module files and website files are byte-identical to the
verified cfc754e website integration: full Go/WASM/design passed at d31e1be and
all CI passed at cfc754e. No new full Go/site rerun is claimed for this JS change.
After native stack rebasing, integration b1dae39bc842980e016e618f17f83b17592a0ebe
has an entirely byte-identical tree to 56cd66a (git diff empty). The following
verification update changes only this document. No remote commits were discarded.

Windows/Linux native CI must pass on the published correction before #249 is
resolved. No Android outliner runtime, assistive-technology or complete environment
certification is claimed here. No dependencies, lockfiles, generated outputs or CI
configuration changed.

## Restored-buffer Preview synchronization

At 4999c81, Windows native CI passed, but macOS and Linux each failed the
initial Preview in the source-typing refusal case, before the source was typed.
The panel reported a concurrent editor-file reload and no Preview. A controlled
regression reproduced the test hook submitting without first reading restored
editor buffers; five read/ownership cases failed before the correction. The hook
now reads current editor buffers before typing once and submitting once, and
abandons pending input/submission/errors after a project revision or host change.
No Preview retry, deadline increase or refusal-assertion relaxation was added.

Three further regressions required recovery text when changed project files
invalidate a successful Preview. The form now explains the invalidation and asks
for review and another Preview; Save stays disabled. Obsolete errors remain
suppressed and the comparison still checks every file key and content.

Full local validation passed at e85b93af9288bd375db2cf110a883a3b50fb36cf:
CLI/WASM/workspace/embed builds, lint/types, ten coordinator tests, all 569 units
(53 core, 440 app, 76 extension), 293 browser correctness cases, one serial
performance case and all 43 native macOS cases in seven suites. Nine existing
browser capability skips remain unchanged. The six hook cases include the five
original red controls and an additional host-replacement control; combined with
the form and embedded lifecycle suite, all 37 focused cases pass. An initial
lint run rejected test non-null assertions; explicit control checks corrected
those before the complete gate. All Go/module/website source identity still
matches the previously verified tree. This following documentation update does
not change executable source. All three native CI platforms remain mandatory
before merge; no current Windows/Linux result is claimed yet.
