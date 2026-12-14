# Native component authoring verification

- **Status:** Component source authorization verified; native UI pending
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


## Layer 3: inherited local-source authorization

Source `5c14255` passed full `make web-test` and `make vscode-test`: all lint,
CLI/WASM and production/embedded builds, 669 unit tests and 48 native extension
tests. The new disposable component workspace has a pinned, digest-verified
base, four typed runtime properties and local tokens for both native emitters.
It declares contracts only; it does not invent widget implementations.

The initial fixture check incorrectly expected the vendored base not to be a
separate discovered project; selecting the local manifest corrected the harness.
The actual failing-first regression then passed forged-write rejection and failed
Apply with `inherited-row.yaml is outside the project's scope`. Apply now first
replays the owned operation and compares every byte, then derives scope from
that trusted proposed source only for component creation. Existing confined-path,
protected-path, symlink, source-stamp and project-generation checks still apply.

Both new native IPC cases pass: a local inherited override produces Swift Int
and Kotlin Long defaults, unrelated/base writes are refused, original disk
sources remain byte-identical and one-use authorization rejects replay. New
files receive empty on-disk placeholders as required by VS Code WorkspaceEdit;
their content and the existing lock edit remain unsaved. Explicit saves of the
owned fixture persist exact preview bytes, and rereading through core sees the
local override. The fixture is removed by the integration runner.

Not verified: native component navigation or typed control interaction,
platform/environment control round-trips, actual Corten native authoring, or
Corten runtime consumption of changed defaults. These remain layer 4. No new
dependencies, general write grants, generated source or CI configuration changed.


Windows CI exposed a fixture issue: the one-line lock had no line ending, so VS
Code chose its Windows CRLF default when inserting the multiline preview. The
fixture now ends both JSON sources with LF, allowing the editor to detect their
existing line ending. The exact-byte source and saved-content assertions remain;
no platform test is skipped or normalized to hide a mismatch.


The next Windows job passed the exact buffer/line-ending checks and exposed a
second harness mismatch: filesystem snapshots used backslashes while core paths
use slashes. The isolated component suite now converts the native separator to
slashes for inventory comparison; hashes and the complete file set are unchanged.
