# Component default control verification

- **Status:** Browser controls verified; native component authoring tracked in #275
- **Date:** 2026-12-13
- **Related:** #273

Production UI source 2044192869e3ebed686a5bddf5090d40afd3548d opened actual
Corten 6c93b7cb7cf49602ed7566352fd129c51d141509. Its eight runtime properties
occupy one JSON textarea. DOM control inventory found no per-property defaults.
The capture was inspected; runtime errors were zero and every memory-project file
was byte-identical afterward. No source or user document was written.

Not verified: typed controls, full default round-trip, new native runtime
propagation, complete structured schema/state/event editing or the broader
platform/environment matrix. This record must be updated after implementation.

## Layer 1: preserving the draft

Source `f0d8dc005b47544cfd3a4f829f584bfaa95eecff` passed the complete
`make web-test`: workspace lint/typechecks, CLI/WASM and production/embedded
builds, and 621 tests (53 core, 492 app, 76 extension). All 24 new consumer
cases passed, including the canonical four schema kinds, false/zero/empty
defaults, Unicode, signed zero, intermediate/unsafe integers, unknown entries
and exact preservation of unrelated JSON bytes.

Failing-first evidence includes the missing adapter and the signed-zero
regression. The first full gate rejected non-null assertions in tests; explicit
failure guards fixed lint, and the complete gate then passed. No dependencies,
lockfiles, generated source or CI configuration changed.

This layer is a pure draft adapter. It adds no visible controls or write path.
Visible UI, browser/native authoring acceptance and Corten generated-default
round-trips remain pending in the next layer; no coverage percentage is claimed.

## Layer 2: browser controls and Corten round-trip

Source `089102915810eb477d6ce84c8558274a46b46edc` passed the complete
`make web-e2e` and `make vscode-test`: lint/typechecks, CLI/WASM and full
production/embedded builds, 627 unit tests (53 core, 498 app, 76 extension),
308 functional browser tests, one performance check and 43 native extension
tests. Existing seven functional and two performance skips remain unchanged.

All four kinds round-trip through the real worker in Chromium/WebKit/Firefox.
Invalid, unfinished, unsafe and below-minimum integers refuse writes; inherited
contracts create local overrides, reopen and reset without modifying base files.
The form tests also verify shared raw/control drafts and stale-preview rejection.

Actual Corten `6c93b7cb7cf49602ed7566352fd129c51d141509` was opened in
disposable memory. All eight defaults had labelled controls. Text, boolean and
integer edits passed Preview/Save/reopen; generated Swift and Kotlin defaults
matched. Types, minimums, other defaults, state presets, events, implementations,
token contexts, Amicus/design sources and all other non-output files remained
unchanged. Axe reported zero violations and there were zero runtime errors.
The corrected capture was visually inspected. No project files were written.

The first visual inspection caught stretched checkboxes. A browser size
regression failed in all three browsers, then passed using the existing inline
checkbox style. The complete gates were repeated on the corrected source.
The first Corten harness completed its round-trip but failed at axe because it
used browser.newPage; an explicit browser context fixed the harness and the
complete Corten proof passed. Neither failure was treated as a pass.

Not verified: component authoring in the native VS Code panel. Its embed route
and RPC whitelists currently exclude component editing; the 43 passing native
regressions do not cover that unsupported path. Follow-up #275 records the
bounded native authoring work; #273 remains open. Generated defaults alone do
not prove Corten runtime propagation: application-supplied values may override
them. Full structured schema/state/event controls and the broader native
environment/runtime matrix remain separate. No new write grants, dependencies,
lockfiles, generated source or CI configuration changed.
