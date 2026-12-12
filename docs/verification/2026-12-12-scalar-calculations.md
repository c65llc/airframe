# Scalar calculation verification

- **Date:** 2026-12-12
- **Related:** #198
- **Engine commit:** 5b7e178

| Check | Result |
| --- | --- |
| Engine layer: full Go tests, vet, WASM vet/linked-package tests and complete web gate | Passed |
| Evaluator and calculation validation statement coverage | 100% of new files |
| Source/schema, chained aliases, number/dimension/duration, mode-specific failure, equality and context bound | Passed Go regressions |
| CSS/JSON/Swift/Kotlin/XAML and Tokens Studio calculated output | Passed Go regressions |
| Source inspection, editor recipes, mode values and rename | Passed Go regressions |
| Source layer `CI=1 make web-test` | Passed, 505 tests |
| Editor in Chromium/WebKit/Firefox, axe 0 and CSP 0 | Passed, 3/3 |
| Source layer `make site` | Passed, 125 browser tests and static/unit checks |

Source layer `go test ./...`, `go vet ./...` and `make wasm-vet` passed on c1536cd.

Not verified: native Swift/Kotlin/XAML compilation or live Figma/Penpot import
and rendering. Unsupported designer-tool formats remain explicitly rejected.
No dependencies, lockfiles or local visual baselines changed.
