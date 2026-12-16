# Swift assignment resolution

- **Status:** Partial
- **Related:** #297

The new resolver assertion failed before implementation. Generated Swift then
compiled and executed all 23 shared valid/refused assignments: complete default
restoration, presets and explicit overrides, Unicode text, exact enum membership,
all type tags, duplicates, unknown properties, minimum and safe JSON integer limits,
and signed-64-bit extremes. Components without presets also resolve. The shared
fixture uses valid authored identifiers and nonempty property records; Unicode is
exercised in text and refused enum nonmembers. Empty model-only contracts were
explored but excluded because the authoring schema requires properties.
`go test ./internal/emit -run '^TestSwiftAssignmentResolver' -count=1` passed.

The preceding assignment-model tree's full `go test ./...` completed successfully,
including its generated Swift/Kotlin consumers. It does not cover this layer's new
resolver. Full gates and CI for this layer remain required before merge.

Kotlin resolver parity, edited schema propagation, actual Corten views and UI
edit/preview/save/reopen remain unverified here. No cloud features are included.
