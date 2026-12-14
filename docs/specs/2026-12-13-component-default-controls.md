# Typed component property defaults

- **Status:** Browser implementation verified; native authoring follow-up #275
- **Date:** 2026-12-13
- **Related:** #273, #106, #239

Actual Corten 6c93b7c in the Airframe production bundle built from 2044192 exposes
eight properties through one JSON textarea and no per-property default controls.
The inspected capture and source-preserving memory-host audit confirm the gap.

Use the existing EditPage field/group styling and labelled native controls. Add
Property defaults beside Runtime properties: checkbox for boolean, multiline text
for string, a signed integer field and declared-value select for enum. These are
the four canonical property kinds. Keep the schema editor available; both views
share one draft and the existing Preview/Save transaction. State presets and
runtime values can override defaults.

Change only the selected default. Preserve all types, enum choices, minimums,
other defaults, states/events, implementation paths and unrelated contexts/base
sources. Keep invalid/intermediate integer text visible without rounding; canonical
Preview validation must refuse wrong types, unsafe integers and minimum violations
without writes. Preserve source/project ownership, revision invalidation and
contract origin/reset behavior. Do not introduce per-property platform axes.

Verify all four kinds against the canonical schema; keyboard, axe/CSP, validation,
round-trip and source preservation through the real worker. Dogfood the actual
Corten contract and compare emitted Swift/Kotlin defaults. Generated output does
not establish runtime propagation when native application state supplies values.
Complete structured schema/state/event editing and the broader environment/native
runtime matrix remain separate. No new core API or dependency.
