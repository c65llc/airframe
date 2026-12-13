# Browser queue foundation verification

**Reset-observation correction:** the first Starboard integration run passed
22 controls and failed the older-waiter case when a finishing peer reset its
observation. A deterministic new regression reproduces that ECONNRESET failure.
The API now preserves the older registration for the next ordinary admission
check and reports the original cause, rather than terminating the waiting job or
evicting a live owner. All 21 foundation process controls pass with 99.42% line,
83.95% branch and 100% function coverage (unchanged 95% line floor). Previous
full build/web receipts below precede this correction. Go/module and compiled
web product source is byte-identical to that tested source; only the two queue
files, their manifest entries and this record changed. Fresh focused manifest
checks, the local gate and current-head CI/review are required before merge.

- **Related:** c65llc/starboard#171; c65llc/starboard#177
- **Status:** Foundation; local Go/design/web gates pass, platform CI pending

Airframe carries the same queue module, process regressions and coordinator test
as the Starboard foundation. All three queue-related checksum entries match
byte-for-byte across the isolated tool branches. Existing unrelated shell and
manifest differences are preserved. Active gate admission is unchanged; the next
layer integrates ordered admission and its real overtaking regression.

All 16 queue/coordinator cases pass locally on macOS: FIFO identity, idempotent
cleanup, stale PID/nonces, temporarily unresponsive owners, cancellation, dead
registrations, filesystem registration errors and failed collision replacement.
The Starboard first CI run passed these cases on Linux but rejected the stale
coordinator-test checksum; this branch includes its explicit manifest correction.
No failing assertion was weakened. Full builds, local gates and this repository's
current-head CI remain pending; no Windows result is claimed yet.

The queue adds per-user metadata and one loopback listener. It preserves slow
owners and reclaims only proven dead/mismatched identities. Mixed gate versions
remain exclusive; fairness requires the coordinated three-tool rollout. Ordinary
interruption remains required because this is not a process supervisor.
No dependency, lockfile, CI, test deadline or capability change is included.

Malformed-peer hardening: an invalid JSON entry initially failed to name its
file. The reader now preserves its SyntaxError cause and identifies the exact
entry and owner/permission recovery. An unsupported-version control and the
malformed-input regression both prove invalid peers stay untouched. All 18
queue/process cases pass on the corrected source; the correction is mirrored
with its checksum entries across all three repositories.

A controlled peer-socket reset previously crashed a healthy waiter. The RPC
listener now reports the original socket cause while preserving the waiter's
place; the regression passes with all 19 queue/process cases. Node's built-in
coverage gate targets the actual queue module (a relative path from web/),
enforcing its 95% infrastructure line floor without adding dependencies. The
focused gate reports 99.35% lines, 81.58% branches and 100% functions. An initial
recursive-glob filter selected no files and is not treated as coverage proof.
Full validation at the next committed head remains pending. The admission module
is still unused by the active browser gate until the integration layer.

## Committed hardening verification

At 206c7745f971b4d344971d309b3afd062c7a453d, `go vet ./...`,
`go test ./...` and `make wasm-vet design-check` pass with pinned companion
tools. Full `make web-test` passes: CLI/WASM/workspace production builds,
lint/types, all 19 coordinator/queue cases with the enforced 95% module line
floor (99.35% measured), and all 573 units (53 core, 444 app, 76 extension).
The final commit adds only this verification record. Fresh current-head CI,
Linux/Windows process behavior, clean automated review and resolved threads
remain required before merge. Browser/native product behavior is unchanged by
this unused admission module; no new runtime UI evidence is claimed here.

## Review correction: idle accepted probe cleanup

Airframe #256's automated review reproduced an idle accepted connection keeping
server.close pending. A new child-process regression first failed with the
original implementation. Probe cleanup now destroys only its own accepted
connections before closing its listener, including failed-registration and
resource-port-collision cleanup. All 20 queue/process controls pass; actual module
coverage is 99.39% lines, 83.54% branches and 100% functions, above the unchanged
95% line floor. The source and test are mirrored across all three tools. The
previous 19-case full receipts precede this correction. Fresh full validation and
review are required. The queued Starboard web gate was verified childless and
cancelled before tests began so its checkout could be updated; no live owner or
other job was interrupted.

## Final foundation checks after idle-peer correction

At 9c88b86ef0237b006d8d74280d8ee2b9092f0921, the complete local Go/design gate
(`go vet ./...`, `go test ./...`, `make wasm-vet design-check merge-queue-check`)
and full `make web-test` pass: CLI/WASM/workspace production builds, lint/types,
all 20 coordinator/queue controls and 573 units (53 core, 444 app, 76 extension). Actual queue
module coverage is 99.39% lines, 83.54% branches and 100% functions against the
unchanged 95% line floor. Main integration and unrelated shared-shell differences
are preserved. The final commit changes only this verification record.

These web targets build and run workspace units; they do not run this repository's
separate full browser or native editor suites. No new product runtime UI behavior
is claimed for this unused admission module. Fresh current-head CI and automated
review remain required; Windows queue-process coverage belongs to the approved
existing-job checks in the active-admission integration layer.
