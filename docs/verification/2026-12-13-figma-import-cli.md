# Native Figma CLI verification (#145)

Failing tests preceded the CLI and null-mapping fixes. PASS:
`go test -race ./internal/cli -run TestFigmaCLI -count=1`.

Tests exercise JSON dry-run without writes, required reviewed version, force,
successful canonical persistence, stale preview refusal, explicit grouped-name,
mode, tier and type choices, duplicate records, unknown fields, invalid native
paths, missing mapping files and null/trailing mapping documents.

The full CLI race suite also passes after correcting the help synopsis width
regression found by TestRetireHelpWidth.

The built CLI also passed app-design export -> preview -> apply -> rebuild:
224 mappings, zero canonical source edits, identical complete JSON contract and
byte-identical canonical token files. Real designer fixture import passed with
four mappings, two observed identities, spacing 0.5rem / 0.75rem, retained alias
and lint exit 0. A CLI regression now automates that designer on-ramp.
JSON previews expose changed source text directly for review, not base64 maps.

Not verified yet: the full repository gate at the final CLI head, new Figma
desktop round trips, plugin/REST inputs or app/MCP exposure.
The whole integration issue remains open until those criteria are satisfied.

Current-main recovery on 2026-12-19 began with the CLI tests failing on the
missing parser. After integration with the existing CSS and Tokens Studio
commands, the native CLI, tier-map, real independent designer fixture, and
complete app-design JSON contract tests passed. The app-design test exports
its actual native variables, previews and applies the native import, then
rebuilds and asserts the emitted contract is byte-identical. The designer test
checks lint, source spacing and alias preservation and scoped observed IDs.
A further duplicate-key regression failed before the mapping decoder was
connected to the existing duplicate-aware JSON parser and now passes. The
existing Tokens Studio, command-help and Figma guide tests also pass. The full
repository gate and current-head review remain pending on the recovered stack.
