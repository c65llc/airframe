# Native component instance overlays

Issue #351. Corten needs to overlay draft text, focus and safety values on an
already resolved record without resetting unrelated authored properties.

Generate additive Swift `updating(property: Type? = nil, ...) -> Self` on every
component contract, with or without presets. Begin with the receiver; nil means
retain, while false, empty text and zero remain explicit. Include every declared
property automatically, including properties added later and escaped identifiers.
Keep the original value unchanged. Kotlin keeps its existing data-class `copy`.

This is an unchecked typed-copy API, like the constructor and Kotlin copy. It does
not enforce integer minima or replace `resolveAssignments` at runtime boundaries.
Properties are nonnullable, so nil is unambiguously omission. Existing static
resolution and state application keep their behavior. No schema or dependencies
change. Tradeoff: trusted shell overlays can construct values below authored
minima; untrusted assignments must continue through the throwing resolver.

Verify real generated Swift and Kotlin against shared overlay cases: omitted and
explicit values, every property type, presets and no presets, Unicode, zero below
an authored minimum, source-name collisions and preservation of a later-added
property. This API alone does not prove Corten adoption or UI authoring/live
propagation; those require subsequent pinned regeneration and native checks.
