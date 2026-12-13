# JSON build report verification

Part of #144. CLI tests were written first and failed because build rejected --json. The new path uses the existing build operations and records structured data directly, preserving the text path for existing callers.

Tests cover identical Figma skip names/reasons in text and JSON, sorted changed paths, --platform, --check without writes, unchanged deterministic reports, load errors, a failing Figma emitter alongside a successful CSS emitter, operational read failures, removal of owned stale colorsets and a failed report stream. All list fields remain arrays and stdout contains one report.

The full CLI suite checks existing init/extends/build text behavior. Exact commits and executed gates are recorded in the PR. Native permission-denied cleanup failures across all operating systems are not manually reproduced; existing filesystem boundaries remain responsible for confinement and safe removal. No Figma UI import or plugin/REST behavior is newly verified by this CLI reporting feature.

An app-design copy with a Figma platform was checked without writes and then built: the JSON reports nine output files and nine skipped shadow tokens; the emitted mode files contain 194 variables and 224 variable/mode records. The site contract initially caught the missing --json spelling in the hand-maintained llms.txt command list; its source template was updated before rerunning the site gate.

The full Go gate also exposed a skills-reference test that used build --json as its invalid example. That now-valid command was moved into the accepted examples; the invalid example uses find’s --retired flag on build instead. The reference validator implementation was not changed.

Automated review exposed load warnings that were emitted before the JSON reporter existed. A failing regression reproduced both extends-local and override-unused on stderr. JSON builds now retain those diagnostics and include them in the report on successful and failed loads; text builds still print them once on stderr.

Current-main integration: merge fefe19e0ae750118953eb4c0bdc8d908246a0cc0 includes main a05ac2d (#195), changing only web/app/test/unit/cli-prompt.test.ts. CI=1 make web-test passed on this merge: full web lint, build, embed build and workspace unit tests. The reviewed Go implementation is unchanged; prior Go/race/vet/build/WASM evidence above applies to that implementation. Remote checks and refreshed automated review remain required on the pushed head.
