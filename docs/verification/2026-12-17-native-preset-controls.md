# Native preset and event controls

Part of #310; follows #348/#349. This layer extends the integration-only preview
bridge with bounded semantic actions for the existing native controls. Actions
cannot provide selectors, scripts, file paths or write payloads. Current
project/revision ownership and Preview/Apply authorization stay in place.

## Evidence

- Protocol first failed on the missing action vocabulary; nine existing cases
  passed. New guards reject unknown keys/types, array-valued kinds, unsafe indices,
  excessive counts and aggregate text budgets across the existing control fields.
- A targeting regression failed when an absent preset name matched a numeric
  assignment input's value. Rename now searches only each preset/event's name
  control. Stale/disconnected and disabled-control tests also pass.
- Full web lint/build/budgets/units passed: 714 app, 61 core, 82 extension cases,
  plus plugin/resource gates.
- Actual VS Code component suite passed all 13 cases, including both new flows.
  Native actions create/rename a preset; assign all four types with Unicode text;
  create/rename an event and select/reorder references; Preview/Apply without
  saving; explicitly File Save and reopen. Both emitted platforms and exact
  unrelated/base bytes are checked.
- The second flow starts each invalid proposal from a fresh unchanged draft,
  refuses unsafe/below-minimum integers and duplicate preset names, rejects an
  unavailable payload choice, and preserves all source/buffer/disk bytes. It
  persists omission and an empty payload, saves/reopens, removes the preset/event,
  then resets the complete shared contract and reopens it.
- Full actual native extension regression passed: 59 cases across eight suites,
  no failures/skips. Browser component/embed/variant authorization, accessibility
  and CSP regressions passed all 90 cases across Chromium/WebKit/Firefox.
- Go vet/full tests, WASM vet/tests/build and design checks passed.

## Limits

Actual inherited authoring controls are exercised over owned canonical fixtures.
This does not establish actual Corten regeneration/live propagation on macOS and
Android, full environment coverage or assistive-technology acceptance. The #345
watcher integration into the foundation remains required even when these native
cases pass. Do not close #310 or call the framework POC complete from this layer.
No schema, generated source, dependency, lockfile, runner or CI changes.


## Accessible action-name integration

The existing complete CI browser lane identified a visible-label/name mismatch
in the parent event controls. The parent regression failed first and its repair
passed 444 browser cases across three engines, retaining 15 existing platform
skips and all axe assertions. The bounded native bridge now follows those exact
corrected names for removal and reordering; accepted action kinds and authorization
are unchanged.

The protected queue merged the foundation/state controls and server-rebased the
event/native heads. Complete file-tree equality was verified against their prior
heads before appending the repair. The resulting native source at e254fd6b passed
the full web gate (716 app/61 core/87 extension) and all 59 actual installed
extension cases across eight suites without failures/skips. Its source tree was
identical to the full-web-tested 9d5d6eee tree after replaying on server ancestry.
This final note changes documentation only. Exact current-head CI/review remain
mandatory; the earlier failed CI runs are preserved, not counted as passes.

No schema, runtime dependencies, generated sources, CI or runners changed. Actual
Corten authoring/regeneration/live propagation and remaining environment/AT proof
remain open in #310.
