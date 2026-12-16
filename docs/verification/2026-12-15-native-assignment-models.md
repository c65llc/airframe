# Native assignment models

- **Status:** Partial
- **Related:** #297

The missing model assertion and Swift consumer first failed against the previous
export. After implementation, the emitter regression suite passed (131.562 s),
the new Swift executable consumer passed, and the Kotlin 2.2.10/JDK 21 executable
consumer passed (28.03 s). Both preserve Unicode text and expose the same stable
wrong-type code, component/property and corrective message. `go vet ./...` and
`make build` passed. The full Go and wasm/design gates are running; their completion
is not claimed here.

No resolver, constraint enforcement, UI editing, Corten view registration, native
app propagation or platform/environment rendering is established by this layer.
Compilers are required on macOS; other platforms retain portable source assertions
and execute consumers when compilers are present. No extra runner jobs or runtime
dependencies were added. Local Kotlin uses the existing Android compiler cache.
