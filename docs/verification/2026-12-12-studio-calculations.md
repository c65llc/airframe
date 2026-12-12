# Studio calculation import verification

- **Date:** 2026-12-12
- **Related:** #156, #198

| Check | Result |
| --- | --- |
| Single-source dimension recipe at light/dark source values, concrete 8px/16px results | Passed |
| Repeated number references and duration unit retention | Passed |
| Multiple sources, incomplete references, invalid names, division by zero and unit mismatch: no files | Passed |
| Theme-dependent description mismatch: no files | Passed |
| All importer tests; importer statement coverage | Passed; 95.2% |
| Full `go test ./...`, `go vet ./...` | Passed |
| `CI=1 make web-test` | Passed, 505 tests |
| `make site` | Passed, 125 browser tests and static/unit checks |

WASM gate is recorded after completion.

Not verified: all sd-transforms arithmetic, multi-source formulas, unit conversion,
color modifiers, or live Figma/Penpot rendering/sync. Those unsupported values
remain errors; #156 remains open. Expression equivalence checks use the normalized
restricted model; concrete arithmetic results are additionally asserted in tests.
No dependencies or lockfiles changed.
