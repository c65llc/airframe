# Runtime integer minimum authoring

Part of #310. The shared browser/desktop component editor must expose each integer
property's optional minimum beside its default. Use a labeled native text input
with decimal keyboard intent and the existing draft/Preview/Save transaction.
Blank removes the constraint; it does not replace it with zero. Canonical schema
minimum is a number, so fractional/exponent values are supported even though the
property value itself is an integer. Preserve numeric spelling and unrelated JSON
bytes; incomplete/nonfinite or precision-losing input remains a draft that Preview refuses. Do not
silently round numbers or overwrite unknown fields, presets, events or defaults.
Incomplete JSON remains owned by the raw editor. No new runtime type or dependency.

Verify insert/change/remove and incomplete inputs in unit tests, then actual
edit/Preview/Save/reopen plus Swift/Kotlin output in all configured browsers. Observe
keyboard labels, narrow layout, console/CSP/accessibility and capture evidence.
This slice does not complete property/type creation, enum choices, preset/event
controls, or real Corten host dogfood acceptance from #310.
