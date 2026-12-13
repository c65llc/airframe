# Fair admission integration verification

- **Related:** c65llc/starboard#171; #256
- **Status:** Focused controls pass; full gates and platform CI pending

The owning foundation now preserves live registrations after ECONNRESET during
observation and reports the original cause. A deterministic regression first
failed, then passed; the older-waiter FIFO assertion and timeout remain unchanged.
The earlier Starboard integration run's 22 passes and one reset failure are
retained separately. The corrected shared integration has 24 process controls
and four CI governance checks, with a 95% line floor on the actual queue module.

The user explicitly approved the process check in existing macOS/Linux/Windows
jobs and matching local Make targets; no runner jobs are added. No dependencies,
locks, test retries, deadlines, capability guards or baselines are changed.
Shared coordinator sources and manifest entries match the sibling integrations.

Fresh full production/browser/native gates, current-head CI, Windows behavior and
a clean automated review remain pending. Mixed legacy gates remain exclusive;
only updated registrations participate in ordered admission.

## Completed local GUI gates

Tested implementation: `42700b3cedde7b77dbf033ddeb1bdf66540011f0`.
`make web-e2e` passed CLI/WASM/workspace production builds, lint/types, 573 units
(53 core, 444 app, 76 extension), 296 functional browser tests and one isolated
performance test. Seven functional and two performance capability skips remain
unchanged. `make vscode-test` passed all 43 native macOS tests across seven
suites. Both commands ran through the updated shared resource coordinator;
no other owner was stopped and the shared resource port was not bypassed.

All 24 process controls and four CI governance controls pass; actual module
coverage is 99.42% lines, 83.95% branches and 100% functions against the unchanged
95% line floor. The owning foundation at e9d204b passed its full Go/WASM/design
checks and current-head CI after its exact-head automated review completed.
This integration does not alter Go/product source. Its current-head CI, clean
automated review and Linux/Windows queue behavior remain unverified. Mixed
legacy gates remain exclusive; fair order covers updated registrations only.
