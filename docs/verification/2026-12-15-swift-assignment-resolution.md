# Swift assignment resolution

- **Status:** Partial
- **Related:** #297

The new resolver assertion failed before implementation. Generated Swift then
compiled and executed all 23 shared valid/refused assignments: complete default
restoration, presets and explicit overrides, Unicode text, exact enum membership,
all type tags, duplicates, unknown properties, minimum and safe JSON integer limits,
and signed-64-bit extremes. A separate empty-contract consumer first failed on
invalid generated syntax and now passes. Components without presets also resolve.
`go test ./internal/emit -run '^TestSwiftAssignmentResolver' -count=1` passed.

The preceding assignment-model tree's full `go test ./...` completed successfully,
including its generated Swift/Kotlin consumers. It does not cover this layer's new
resolver. Full gates and CI for this layer remain required before merge.

Kotlin resolver parity, edited schema propagation, actual Corten views and UI
edit/preview/save/reopen remain unverified here. No cloud features are included.
