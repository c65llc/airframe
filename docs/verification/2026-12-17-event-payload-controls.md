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
Do not remove the #346/#345 integration hold or close #310 from these editor tests.
