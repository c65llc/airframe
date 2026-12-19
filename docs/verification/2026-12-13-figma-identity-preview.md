# Identity-aware native preview verification

Part of #145. Tests first failed on missing selected-file/lock API fields. Full importer and source-editor race suites pass18.163s/6.282s: import orchestration96.4%, identity option helper100%, importer97.7%, legacy whole MCP91.1%. No repository-wide coverage-floor claim is made.

Tests isolate matching local IDs in two different Figma files, preserve original lock/style/foreign data, learn only observed new IDs, retain absent-versus-existing current-source evidence, avoid input aliasing and preserve the unbound read-only mapping API. Invalid lock/key/index provenance and a late identity-observation failure return no partial plan. With #242 integrated, configured default Figma outputs also build/lint successfully.

New regressions reproduced source/output conflicts at figma.lock.json, an uppercase case variant and a child path beneath it. The preview now checks every generated path, including unchanged outputs, before adding lock bytes. File-key/export ownership, source/input/options conflict hashes, atomic writes and CLI/app/MCP entry points remain adapter work. The defensive final build and lint-decode error guards are not forced through invalid private state. No dependencies, generated files, lockfiles or CI changes. Full tested SHA and gate results belong in the PR evidence table.

The reserved identity output path is now checked even when no Figma file key is selected. Actual regressions first reproduced lower/upper-case generated output replacing the existing identity file during an unscoped import. Every generated path, including unchanged outputs, is checked before optional identity planning. Corrective full gates and propagation remain pending.

On 2026-12-19, the original unpublished regression tests were recovered onto
current main before the planner; compilation failed for the missing identity
preview API. Recovering the final identity planner retained main's canonical
source-path guard. `go test ./internal/mcp -run 'TestFigma(IdentityPreview|Import)' -count=1`
passed on the reconciled sources. The full gate and current-head review are pending.
