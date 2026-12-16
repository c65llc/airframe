# Kotlin assignment resolution

- **Status:** Partial
- **Related:** #297

The Kotlin resolver assertion failed before implementation. Both generated native
consumers now compile and execute the same 23 schema-valid cases, with complete
valid records and typed refusals checked. They cover authored defaults, presets,
explicit values, omission restoration, all four value tags, Unicode text,
unknown/duplicate properties, enum nonmembers, minimum, JSON integer boundaries,
and signed-64-bit extremes. A component without presets also resolves. The shared
fixture is checked against Airframe's component schema before native generation.

The complete emitter suite passed (47.592 s), including generated Swift/Kotlin
execution, naming diagnostics and existing constructor/preset tests. `go vet ./...`,
`make build` and `git diff --check` passed. Full Go, wasm/design and downstream web
checks for the final commit are still required before merge.

An earlier wasm gate failed because its PATH omitted local Kotlin and an existing
consumer parser timing assertion exceeded its bound under concurrent heavy suites.
That failure is retained; subsequent gates must use the compiler PATH and run one
heavy gate at a time, without changing that assertion.

Not verified: UI control edit/preview/save/reopen, native Corten row registration,
actual macOS/Android runtime propagation or environment variants. These exports
are a prerequisite and do not complete #297's dogfood acceptance. No cloud work.
