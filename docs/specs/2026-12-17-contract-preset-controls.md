# Structured state and event authoring

Part of #310; follows #342/#343. The shared browser/embedded component editor
must author named state presets and event payload references through controls.
Use only the four canonical property types, existing state/event naming rules and
current Preview/Save authorization. Keep raw JSON and repairable intermediate
values; never silently delete unknown references or round unrelated literals.

Design: each state has a name, labelled property assignment controls with explicit
include/remove (omission inherits defaults), and add/remove actions. String values
use multiline fields, booleans native checkboxes, integers exact text inputs and
enums declared selectors. Each event has a name and ordered payload-property
controls. Unknown references remain visible/removable. Add/remove preserves focus;
reset disables controls without losing drafts. Platform/environment token editing
stays separate; no new schema syntax or custom modal.

Plan three independently buildable layers: lossless JSON member editing and
ambiguous-name refusal; typed forms with browser Save/reopen; embedded/native
proof and actual Corten dogfood. Preserve imported bases and unrelated files.
Generated output assertions alone do not establish live Corten propagation.
