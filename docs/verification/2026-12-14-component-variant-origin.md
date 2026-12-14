# Authored component variant metadata

- **Related:** Airframe #282; Corten #7/#9
- **Tested source:** `4260b241542de478a9fc43c1cf458c8863bfb665`

Component reports now include optional `variantDefinitions`,
`variantsInheritedFrom` and `variantsIsOverride`. Definitions retain authored order
and omitted fields, including explicit empty descriptions and token lists. No
variants declaration produces no projection or invented origin. A shared empty
list remains a real declaration; a local empty override and inheritance reset
remain distinct. Existing effective `variants` retain their original shape.

Failing-first report consumers reproduced missing metadata. The actual WASM
edit round trip then exposed explicit empty fields being dropped by the existing
write tool. A direct MCP consumer reproduced that failure before its typed
optional-field fix. Returned definitions are independently owned, including nested
strings and token lists.

| Local check | Result |
|---|---|
| `go vet ./...`, `go test ./...` | Passed |
| `make wasm-vet build wasm design-check` | Passed |
| `make web-test` | Lint, complete builds and 672 core/app/extension unit cases pass |
| `make web-e2e` | 332 correctness and one performance case pass; existing seven/two capability skips unchanged |
| `make vscode-test` | All eight actual native suites, 51 cases pass |
| `make desktop-test` | Complete macOS build, 106 Rust cases, Clippy and 39 desktop host cases pass |
| New definition/source accessors | 100% statement coverage; component package overall 79.7%, not a claim of complete package coverage |

The actual WASM consumer edits inherited definitions, reopens them, creates an
explicit empty replacement and resets to shared declarations. It preserves every
original base, token, lock and configuration byte. Report consumers cover base
absence, shared empty/nonempty declarations, local metadata and local overrides.
No dependencies, lock files, generated source or CI configuration changed.

Not verified: new variant authoring controls, browser/native variant-specific
interactions, physical device input, runtime variant dispatch or running Corten
propagation. This is the read-model and source-preservation prerequisite. #282
remains open for the UI and native dogfood layers.


Final malformed-record consumers reproduced explicit `description: null` and
`tokens: null` being silently omitted and written. Source-preserving MCP tests and
actual WASM consumers now reject them with the named field and an omit-to-remove
next step; valid empty strings/lists and top-level inheritance reset still work.
Full Go/vet/WASM/build/design, 672 web units, 332 browser correctness plus one
performance and all 51 native cases passed at
`9d3072abede741140ea546d69eeb36957ef809b5`. Rendering and Rust code are unchanged.
