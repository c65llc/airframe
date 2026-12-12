# Tokens Studio capability roadmap verification

- **Date:** 2026-12-12
- **Status:** Implemented in focused draft PRs; refreshed CI pending
- **Integration tested:** 9b2adc2 (`codex/token-roadmap-preview`)

| Capability | Review entry point |
| --- | --- |
| Mode-aware downstream impact, CLI/MCP/WASM and shared UI | [#187](https://github.com/c65llc/airframe/pull/187), depends on #186 |
| Typed shadow property references | [#200](https://github.com/c65llc/airframe/pull/200), depends on #199 and #195 |
| Ordered Tokens Studio/Penpot import and all-theme equivalence | [#192](https://github.com/c65llc/airframe/pull/192), depends on #190, #189 and #188 |
| Bounded unit-aware scalar calculations | [#203](https://github.com/c65llc/airframe/pull/203), depends on #202 |
| Compatible imported scalar arithmetic | [#204](https://github.com/c65llc/airframe/pull/204) |
| Review notes and editable local-agent PR preparation | [#206](https://github.com/c65llc/airframe/pull/206), depends on #205 |

The import reader now depends on #200, making shadow support available throughout
the importer/calculation/review stack. Existing commits are preserved; conflicts
between scalar and shadow models were resolved in their owning calculation layer.
Impact remains an independent, cleanly composable stack. The attached preview
combines both stacks without widening the focused feature PRs.

| Integrated local gate | Result |
| --- | --- |
| `go test ./...`, `go vet ./...`, `make wasm-vet` | Passed |
| `CI=1 make web-test` | Passed: lint, all builds and 519 unit tests |
| Impact, scalar editor, shadow editor, review download and desktop comparison browser flows | Passed: 27 Chromium/WebKit/Firefox tests, applicable axe 0 and CSP 0 |
| `make site` | Passed: static/unit checks and 126 site browser tests |
| Shadow properties referencing calculated dimensions, both modes and filtered CSS/Studio exports | Passed regression |

Existing typography/border composites, relative colors, visual mode authoring,
vendored visual-host bases and Tokens Studio export remain the foundations.
The separately owned [Figma file exporter #185](https://github.com/c65llc/airframe/pull/185)
is not part of this integration preview.

Not verified: live Figma/Penpot import/rendering/sync, real signed-in local-agent
Git actions/publication, native WebView download dialogs, or native language
compilation of emitted Swift/Kotlin/XAML. Desktop browser tests use bridge
stand-ins. Unsupported designer types/modifiers and multi-source/unit-conversion
formulas fail explicitly; #156 remains open for that compatibility and live-tool
verification. No new dependencies or local visual baselines were introduced.
