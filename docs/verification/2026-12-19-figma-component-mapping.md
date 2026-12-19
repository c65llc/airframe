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
