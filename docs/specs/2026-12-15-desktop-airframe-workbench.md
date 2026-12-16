# Airframe desktop workbench

Part of [UIJIG #37](https://github.com/c65llc/ui-jig/issues/37).

Modes use named values, an optional file source, and structured web selector and media-fallback mappings. The editor exposes the source YAML and keeps the existing inherited-mode and reset semantics. The component editor gives owned tokens a property view with their resolved values. Inventory and ownership edits share a draft with runtime properties, states and events so changing sections keeps the edit.

Diff prompts a desktop sandbox user to open a local Git repository. Comparisons group a token under an upstream token only when its changes come from the same unchanged alias in every affected context. Other changes remain visible at the top level. Ordinary CLI comparison reports remain compatible.

Specimen opens with the panels collapsed and offers a neutral inspection backdrop and fit or native-scale zoom. Export uses the sanitized sheet for SVG and rasterizes the same sheet for PNG and PDF. The user can still export a large specimen as SVG if it exceeds the raster limit.

Verify a named mode change, draft retention across component sections, alias nesting and all three exported file formats against the desktop host test fixture and the packaged app build.

In the desktop specimen controls, B cycles the dark, mid gray and light backdrop when focus is on a control that consumes no printable input.
