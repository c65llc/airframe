# Native component authoring verification

- **Status:** Baseline confirmed; implementation pending
- **Date:** 2026-12-13
- **Related:** #275

Accepted base b5fd0f5 limits embed routes to tokens/tokenEdit/contrast and the
core RPC whitelist excludes components/componentSet. Existing native extension
tests cover token-panel transactions, not typed component authoring.

Not verified: new protocol, component authorization, navigation, native control
round-trips, new inherited files or actual Corten native authoring. Record exact
source commits and completed gates per layer before claiming them.

## Layer 1: bounded read/preview channel

Source `1dbaaff37d15c9be65947ee5465460a40c7849c7` passed complete
`make web-test` and `make vscode-test`: lint/typechecks, CLI/WASM and full
production/embedded builds, 620 unit tests (53 core, 491 app, 76 extension) and
43 native extension regressions. Focused protocol/channel tests passed 43 cases.
The 23 new consumer cases first reported five failed valid-call/forwarding
checks and 18 passed malformed-call refusals before implementation.

The new calls accept only components() and componentSet(id/set/optional boolean
create), reject source injection and extra arguments, and omit webview files
when forwarding. Component previews do not enter the existing token write
ledger; this layer grants no component write authorization or UI navigation.

The first full gate caught an obsolete bundle heuristic using componentSet as
a UI marker. The corrected assertion uses unique editor UI copy, verifies the
PWA contains it and the embed excludes it, and retains all size, wasm/service
worker and allowed-call checks. All eight bundle tests passed, and the complete
gates then passed. The embed still renders only its original three views.

Not verified by this layer: native component Apply/control transactions, new
inherited component files, component navigation or actual Corten native
authoring. Those remain layers 2/3. Passing native token regressions is not
component authoring acceptance. No dependencies, locks, generated source or CI
configuration changed. Fresh exact-head review/green CI are required to merge.
