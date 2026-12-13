# Native Figma reader verification

- **Status:** Reader slice of #145; no import command or token writes yet.
- **Date:** 2026-12-12.
- **Related:** [spec](../specs/2026-12-12-figma-import.md), exporter PR #185.

The reader tests were written before implementation and failed because
the reader did not exist. Additional failing cases exposed dropped
prefix/group-root variables and null aliasData; those now pass.

The exporter’s app-design files read as eight modes and 224 variable/mode
records. A redacted subset of the real native Figma export captured for
PR #185 verifies native unitless numbers, local IDs, same-collection
references and cross-collection aliasData. Its provenance is in the
fixture README. This is native output from the public app-design example,
not an independently authored design system.

Tests exercise malformed JSON and metadata, duplicate JSON keys and
variable/mode identities, inherited types, raw values and descriptions,
code syntax, publishing metadata, shared name prefixes, file/tree/record
bounds, symlinks, and preserved open/read/close failures. Scoped statement
coverage for figma_read.go is 100%; this is not a claim about the whole
importer package from a reader-only test run. Full gate commands and their
tested commit are recorded in the PR evidence table.

## Not verified

No live Figma import command, token conversion or write, axis/tier mapping,
lock-file update, equivalence proof, ZIP input, plugin/REST adapter, or app
and MCP preview has been implemented by this slice. The filesystem tests
use standard fs.FS fixtures for repeatability; a later CLI must supply the
existing confined project root and verify native-folder write behavior.

Current-main integration: merge 787f72378a2ab8cb9ad353b6ea90f1bac1047133 includes main a05ac2d (#195), changing only web/app/test/unit/cli-prompt.test.ts. CI=1 make web-test passed on this merge: full web lint, build, embed build and workspace unit tests. The reviewed Go implementation is unchanged; prior Go/race/vet/build/WASM evidence above applies to that implementation. Remote checks and refreshed automated review remain required on the pushed head.
