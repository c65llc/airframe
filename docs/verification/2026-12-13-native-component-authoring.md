# Native component authoring verification

- **Status:** Read/preview and existing component Apply verified; native UI pending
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

## Layer 2: operation-bound component Apply

Source `bb88685d7d916e7463ded0c04104719ee460b602` integrates accepted main
through c7582b0 and passed full `make web-test` and `make vscode-test`: all
lint/typechecks, CLI/WASM and production/embedded builds, 669 unit tests
(53 core, 535 app, 81 extension) and 46 native extension tests.

Five failing-first operation tests verify token/component identity, request
snapshots, readback isolation and exact owned-preview matching. The native
panel first reported 17 passed/two failed cases: component Apply had no held
authorization, and a refused component preview left an older token authorization
usable. After implementing operation-matched replay, a real-core delayed-response
regression reported 19 passed/one failed because the older component result
replaced a newer token authorization. A per-edit request sequence and clearing
authorization before accepted edit requests fixed it. All 20 native panel cases
then passed before the complete gate passed.

Apply reruns the same tagged operation, compares every source/output byte and
consumes the preview once. Existing scope, protected-path, symlink, source-stamp
and project/page generation checks remain in place. Actual native IPC tests
confirmed the component source changes only in unsaved editor buffers and replay
is refused; the original disk source remains unchanged. No general write grant
or frontend-supplied project snapshot was added.

Not verified by this layer: new inherited local component files, native component
UI controls/navigation, platform/environment control transactions or actual Corten
native authoring. These are the next two focused layers. Passing native backend
transactions is not native control acceptance. No dependencies, locks, generated
source or CI configuration changed. Exact-head review/all CI remain required.
