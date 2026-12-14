# Component variant definition authoring

- **Status:** Proposed
- **Date:** 2026-12-14
- **Related:** Airframe #282; Corten #7/#9

## Outcome

The browser and embedded native component editors can create, inspect, edit, remove,
preview, save and reopen every canonical variant field: id, description and owned
token references. This does not add runtime property axes or new native components.

## Source and API semantics

The existing componentSet variants field replaces a list; null removes a local
key and restores inheritance. A local empty list suppresses all base variants.
The current component report exposes effective variants but no field origin; add
optional origin/override metadata through the existing report and WASM facade,
following contract origin conventions. The UI must distinguish inherited, local
replacement and explicit empty replacement without parsing source with a new library.
Cover bases with no variants key as well as explicit base empty/nonempty lists; do
not attribute an implicit empty default to a declaration that does not exist.
Preserve authored record omissions: changing one variant must not materialize
empty descriptions/token arrays in unrelated records merely because the effective
report fills defaults. Add a minimal authored projection if the existing report
cannot support this; prove the need with a consumer regression before API changes.

## Authoring design

Reuse the existing component form/draft and Preview/Apply transaction. Provide a
labelled group per variant with ID text, description text and owned-token controls,
plus add/remove/reorder actions. Keep the validated JSON field available for damaged
or partially entered source. Typed controls update the same JSON draft; do not keep
a second authoritative list. Empty or duplicate IDs remain visible until corrected.
A reset action removes the local variants field and names the shared origin. An
explicit empty list and inheritance reset remain distinct actions.

## Acceptance

- Browser and actual native webview: add, rename, change description/tokens, reorder,
  remove, Preview/Save or Apply, explicit native save and reopen.
- Preserve unrelated inventory, runtime properties, states/events, implementations,
  token modes, base bytes and other files.
- Reject malformed records, duplicate IDs and unowned token references with no writes.
- Verify inherited first override, explicit empty override and reset to the base.
- Retain stale project/source/result guards and native operation/scope authorization.
- Inspect labels/focus/keyboard and production CSP/axe in existing browser engines;
  use bounded fixed native test actions, no arbitrary selectors or file grants.
- Compare generated Swift/Kotlin and state explicitly where metadata has no runtime
  effect. Do not claim running Corten propagation from inventory/output alone.

## Limits

This is definition authoring. New runtime variant dispatch, structured schema/state/
event editors, new widget implementations and exhaustive platform QA remain separate.
