# Shadow property reference verification

- **Date:** 2026-12-12
- **Related:** #193
- **Model commit:** 565464b

| Check | Result |
| --- | --- |
| Standalone model: full `go test ./...`, `go vet ./...`, `make wasm-vet` | Passed |
| Standalone model: `CI=1 make web-test` | Passed |
| Source parser/schema, mode-dependent resolution, type/unresolved errors, equality, multiple layers | Passed Go regressions |
| CSS/Tokens Studio alias output, filtered dependency literals, JSON mode values | Passed Go regressions |
| Source reports, resolved show values, usages, rename and semantic property tier policy | Passed Go regressions |
| Source layer: `CI=1 make web-test` | Passed, 505 tests |
| Editor source aliases, Chromium/WebKit/Firefox, axe 0 and CSP 0 | Passed, 3/3 |

Source layer `make site` passed, including all 126 site browser tests.
Source layer `go test ./...`, `go vet ./...` and `make wasm-vet` passed.

Not verified: live Figma/Penpot import, rendering, or synchronization. No local
visual baselines were regenerated. No dependencies or lockfiles changed.
