# Readable component contract JSON

- **Status:** Active
- **Related:** #222

Corten exposed runtime properties, states and events reopening as compact JSON in
short textareas. The editor must reopen structured component contract values with
indentation and enough visible lines to review a small contract without scrolling
inside the field. Larger values retain native vertical scrolling/resizing and a
bounded initial height; multiline prose keeps its existing sizing.

This is a presentation change. Opening or previewing an unchanged form must not
rewrite component source, defaults, overrides or generated outputs. Preview/save/
reopen of an actual property edit must preserve its values and other contract
sections through the real WASM/host boundary. Token/axis serialization remains
unchanged. Existing native textareas, keyboard behavior and accessible labels stay
in use; no new dependencies or custom text editor are needed.

Specialized typed property controls and environment-variant authoring are outside
this small fix and remain separate work. No normative project ruling changes.
