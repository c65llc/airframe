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

## Accepted-parent integration, 2026-12-13

Source `e8a9eabe95e114e7fe612457a2e99b80a6603d86` integrates merged main
`3ad4945` without rewriting the published calculation layer. Go source merged
automatically; three documentation conflicts retain the accepted parent and
the calculation-specific constraints.

| Check | Result |
| --- | --- |
| Formatting, full Go vet and race suite | Passed |
| CLI build, WASM vet, design drift and browser lifecycle checks | Passed |
| Complete web lint, production builds and 597 unit tests | Passed |
| Calculation editor in Chromium, WebKit and Firefox | 3 passed |
| Full site build, static checks and browser suite | 134 passed |

This record adds evidence only after the frozen-source gates. Native generated
Swift/Kotlin/XAML compilation, live designer-tool import and physical native UI
interaction were not repeated. Current-head CI and a clean automated review
remain required before merge.

## Figma guard review regression, 2026-12-13

Source `ffabaf810a20c2506d9306e32de72a3fb4ae1b65` preserves a calculation's
original grouped source and canonical expression when an import guard moves it
to an unselected mode. The consumer regression failed because the guard lost
Calculate, then passed through the batch editor and CheckFigmaValues proof. It
checks the preserved recipe and all four appearance/density contexts.

The exact source passed full formatting/vet/race, CLI/WASM/design/lifecycle
checks, the complete web build/unit gate (597 tests) and all three calculation
browsers. The new regression also passed as actual Go WebAssembly. The prior
134-test site run remains recorded above; it was not repeated for this importer
fix. Native generated-language compilation and live Figma remain unverified.
