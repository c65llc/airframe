# Component properties and native environment authoring

Extends PR #108. Component inventory editing now includes a property chooser for
owned typed tokens; it reuses the same token editor, validation, native names,
combined contexts, preview/save/conflict handling and inheritance reset.

Browser plugin not available; repository Playwright validates the production build.
The flow edits shared component spacing, constrains light/compact/macOS, saves,
reopens, resets to shared and checks unrelated inventory preservation and axe.
Chromium, WebKit and Firefox: component + outliner variants + existing edit suites
pass 30 tests with three existing platform skips. Frontend suites pass 449 tests.
Go vet/test and WASM link guard pass; full frontend lint and production build pass.

The first component browser replay caught the parser refusing explicit base values.
A Go regression proved light/compact must resolve its override while dark/compact and
light/standard inherit. Native-only axes now support that distinction; axes with CSS
attributes/selectors/media fallback retain their cascade restriction. The values
report exposes optional explicitBase capability and the UI hides unsupported choices.
Density shorthand normalization remains unchanged. Existing CSS regressions pass.

Corten dogfood uses this development CLI and production web build against its actual
Amicus-derived DTCG source. Shared and platform/environment edits are exported after
UI save/reopen/reset/restore; both native hosts consume independent CLI generation.
This covers typed token-backed style properties. Arbitrary behavior props, editing
axis definitions and full native accessibility/IME/environment QA remain open.

A follow-up regression also proves a partial preview context fills omitted axes from
configured bases without mutating the caller's map. Browser previews and native
full-context resolution therefore agree on explicit base-valued variants.
