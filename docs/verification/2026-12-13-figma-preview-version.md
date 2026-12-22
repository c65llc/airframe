# Figma preview version verification

The preview version binds the consumed native bytes, mapping choices, original
sources, proposed sources and outputs, identity data, lint and proof report.
Apply adapters must freshly replan before checking the reviewed version.

- PASS: `go test -race ./internal/mcp ./internal/importer -count=1 -coverprofile=/private/tmp/figma-preview-version-all.cover`.
- Regression tests reject changed sources, native bytes, choices, identity state,
  fabricated plans and mutations of public preview fields. Equivalent choice-map
  insertion orders produce the same version.
- New hash framing helpers have 100% statement coverage. The seal, result and
  check functions retain unforced encoding-error guards; their coverage is
  85.7%, 85.7% and 92.9%. Package coverage is MCP 91.2%, importer 97.7%.

Not verified here: disk writes, filesystem atomicity, CLI/app/MCP entry points,
remote Figma ownership, native application round trips or concurrent writes.
This read-only version does not itself grant write permission or bind a root.
Full repository gates are recorded separately once completed.

On 2026-12-19, the recovered preview-version tests failed on the missing plan
fingerprint API before the implementation was restored. Current-main focused
version, import and identity tests then passed with the source-protection and
native input fingerprint layers retained. Full gate evidence is pending.
