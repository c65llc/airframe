# Event payload controls

Part of #310. Follows the state preset editor in #348 and shares its lossless
contract-field draft foundation (#346).

## Design and behavior

Native name and property selectors author named events and ordered payload
references. Add/remove and move actions restore focus to the resulting selector,
nearest event name or add action. Selectors follow the current properties draft;
unknown references remain visible and replaceable/removable. An event with no
payload is an explicit empty array. Reset preserves the draft and stale Preview
results cannot authorize saving newer edits.

Malformed/non-string payloads stay in raw JSON for repair. Editing another event
preserves their exact literal, including unsafe numbers. Surgical event-member
replacement does not rewrite unrelated entries. This gives up editing malformed
array elements through selectors; canonical Preview retains authority over the
complete contract before any write. No private vocabulary or new schema is added.

The existing Airframe inspector/group/field styles apply. No additional platform
ruling applies to this form. Visible actions are concise at narrow widths and
accessible names identify their payload position and event. No custom dialogs,
menus, focus rings or checkbox appearance are introduced.

## Evidence so far

- First unit run: four new cases failed on missing controls; sixteen existing
  property/state cases passed.
- Implemented controls: all twenty focused cases passed, covering order/focus,
  live renamed references, exact invalid literals, reset and stale Preview.
- First full web lint/build/budgets/units passed: 711 app, 61 core and 82 extension
  tests, with plugin/resource gates.
- First real browser flow reached save/reopen and unknown-reference refusal,
  then failed the new narrow action bounds assertion (x = -100). Visible button
  labels were shortened while complete accessible names remain available.
- Final full web gate passed with 711 app, 61 core and 82 extension tests.
- All 21 focused Chromium/WebKit/Firefox cases passed, including both generated
  exports, ordered save/reopen, unknown-reference refusal without writes, empty
  payloads and removal, axe/CSP and the unchanged narrow action bounds assertion.
  Retained screenshots were inspected in all three engines. No local visual
  baseline was committed.
- Final full actual native extension suite passed: 57 cases across eight suites,
  without failures or skips. This preserves existing authoring/authorization
  behavior; new bounded native event actions remain subsequent acceptance.
- Go vet/full tests, WASM vet/tests/build and design checks passed.

## Remaining acceptance

Bounded native state/event authoring actions, inherited preset/event proof, actual
Corten regeneration/live propagation on both macOS and Android and remaining
platform/environment/assistive-technology acceptance remain separate work.
The #346/#345 watcher integration hold was resolved by the separately recorded
strong-profile full native integration run. These editor tests do not close #310.


## Current-head keyboard review regression

Review thread PRRT_kwDOV-qfEc7FyrEs identified focus loss when deleting the final
unknown payload reference after the property map becomes empty or incomplete.
The removed button owned focus; the resulting Add payload button was disabled.
The new regression failed against the prior implementation with focus on body.
The effect now selects the enabled Add payload button, or falls back to the
native event name input. Existing selector and event-removal focus is unchanged.

- Full web gate passed: 712 app, 61 core and 87 extension tests, plus build,
  lint, bundle and resource/plugin checks.
- All 24 component authoring cases passed in Chromium, WebKit and Firefox.
  Empty and incomplete property drafts both retain focus and exact draft text;
  removing the reference writes no files.
- Design/shared chrome checks passed.
- Full installed extension suite passed: 57 cases across eight suites, with no
  failures or skips.

No schema, dependency, generated artifact or CI configuration changed. Actual
Corten propagation and assistive-technology traversal remain unverified here.


## Full CI accessible-name regression

Full CI at d77cc113 (#349) and inherited 5bb002c8 (#350) failed the existing
invalid-variant axe case in all three engines: visible Move up, Move down and
Remove property labels were absent as contiguous phrases in their accessible
names. This was a product accessibility defect, not an infrastructure failure.
The new unit regression reproduced it before the fix. Accessible names now begin
with each visible action and retain the payload position/event context. Visible
labels and narrow layout are unchanged; browser/semantic-action selectors follow
the corrected names. No axe rule or assertion is suppressed.

Full web lint/build/budgets/units passed with 713 app, 61 core and 87 extension
tests. The complete non-performance browser lane passed: 444 cases, with the 15 existing
platform-inapplicable skips unchanged. The original invalid-variant axe case passes
in Chromium, WebKit and Firefox. No assertion, rule or deadline was relaxed.
Design/shared chrome checks passed. Native integration is recorded separately in
the PR after collection; this note does not claim pending checks passed.
