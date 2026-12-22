# Figma persistence verification

Part of #145. Regression tests were written and failed before implementation.

PASS: `go test -race ./internal/mcp ./internal/importer -count=1
-coverprofile=/private/tmp/figma-import-write-all.cover` (MCP 90.9%, importer 97.7%).
The focused tests verify fresh-review and force requirements, changed source,
native and lock refusal, root binding, actual-disk lock authority, symlink and
reserved path refusal, and POSIX output permission failure after primary success.
The latter retains the permission cause and the committed canonical paths.

Boundary function coverage is preview 84.8%, apply 75%, path checks 96.2%, error
wrapper 100%. Real os.Root I/O errors and mid-rename failures remain thin native
boundaries; no complete transaction or full coverage is claimed.

Not verified: CLI/app/MCP exposure, remote ownership, native app round trips,
Windows permission failure behavior, concurrent external writers and rollback
of multiple successful renames. POSIX permission testing is platform scoped.
Full repository gate evidence follows completion of that run.

On 2026-12-19, the recovered persistence tests first failed compilation on the
missing writer. An added regression failed when different Unicode spellings and
parent/child targets were accepted by preflight. The writer now reuses native
path normalization and refuses parent collisions before staging any file.
`go test ./internal/mcp -run 'TestFigma(Root|WritePaths|OutputFailure)' -count=1`
passed on current main and the recovered layers, including POSIX symlink and
derived-output failure propagation. Full gate evidence is pending.
