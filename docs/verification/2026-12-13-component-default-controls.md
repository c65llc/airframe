# Component default control verification

- **Status:** Draft adapter verified; visible controls pending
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
