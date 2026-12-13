# Shared source editing for Figma scopes

- **Status:** Source-editor seam for #145 after contextual value proof #231.
- **Date:** 2026-12-12.
- **Related:** Figma scope contract and batch-edit planning ADR.

The existing computed token editor and preview/version-gated MCP token_set accept figma.scopes. A string array writes the nested canonical Airframe figma.scopes extension; [] remains an explicit empty scope list, and null removes the override to restore inference. Existing token location, sibling extensions and formatting remain intact. The canonical parser validates scope names, mapped variable type, duplicates and exclusive scopes on the fully proposed project. Invalid requests never produce writable output. This does not import metadata automatically or introduce another writer.
