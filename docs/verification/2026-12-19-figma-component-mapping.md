# Figma component mapping verification

- **Related:** #149
- **Status:** Offline mapping model

Failing-first component tests covered the absent URL parser and mapping,
including the Figma design and legacy file routes, branch key selection,
hyphen, escaped-colon and colon node IDs, and malformed, duplicate or
foreign-origin URLs. The component schema checks the URL form; the loader
also validates the host, path, node query, input size and exact branch key
without fetching the file. Base inheritance, local replacement and explicit
null reset are tested.

The text and JSON `show` regressions initially omitted the mapping, then
passed with the authored URL preserved. Existing components still omit the
optional JSON key. A shared-worker regression covers the same `components`
report. Focused Go component and CLI tests pass.

The mapping does not prove whether the Figma node is a published component.
Code Connect template generation, optional coverage and property-snapshot
lint, Code Connect CLI verification and the publishing guide are subsequent
layers; no publishing or Figma file mutation was performed.

The first complete gate passed the component/CLI/worker mapping tests but the
existing raw WASM limit rejected 12,015,720 bytes. The same configuration-package
only no-inline build setting measured independently for the drift work in #148
produced 11,778,733 bytes on this layer. The implementation uses that setting for
WASM only, preserving the native build and both existing raw/Brotli limits. The
full browser and bundle budget tests remain required on this corrected head.

A further suite-consistency regression first demonstrated that a Figma component
URL could carry an unrecognized credential-like query or fragment, unlike the
existing Starboard/Gantry reference readers. The component parser now permits
only the shared list of copied-link UI parameters and exactly one node ID. It
refuses credential-like keys and fragments without echoing their values. The
focused component and CLI link tests pass.
