# Native component variant authoring

- **Related:** Airframe #282; Corten #7/#9
- **Tested source:** `75b0ec1f0e3217c6b1c7d9c04e00291e16d71cf7`

Bounded integration-test actions operate existing labelled variant controls. They
admit no arbitrary selector, script or file grant and run only with the existing
native test configuration. Project identity and a per-edit sequence discard stale
automation. Preview and Apply retain the existing componentSet authorization,
source stamps, exact-byte replay and unsaved WorkspaceEdit boundaries.

Failing-first guard tests reproduced the missing action protocol and an array
masquerading as an action kind. The actual native regression timed out before the
control handler existed, then passed without changing its timeout or assertions.

| Verification | Result |
|---|---|
| Complete web lint/build/unit gate | 678 core/app/extension cases pass |
| Full three-engine browser correctness/performance | 347 correctness + one performance pass; existing seven/two capability skips unchanged |
| Actual native extension | All eight suites, 55 cases pass |
| Go/vet/WASM/build/design | Passed on identical Go source `9d3072a` |

Populated controls pass axe and native CSP in all three editor themes and browser
engines. Actual native controls edit IDs, multiline descriptions and owned tokens,
add/reorder/remove records, refuse invalid IDs and forged writes, explicitly save
and reopen, preserve empty overrides and reset shared declarations. First inherited
edits create only their authorized local file: WorkspaceEdit creates its empty disk
placeholder while contents remain unsaved until explicit Save. Unrelated sources,
base bytes and both native outputs remain unchanged.

A disposable copy of accepted Corten source
`6c93b7cb7cf49602ed7566352fd129c51d141509` passed the real native control
lifecycle and duplicate-ID refusal. Only its copied row manifest changed after
explicit Save; all eight runtime properties, states/events, ownership/implementation
metadata, copied foundation sources and generated Swift/Kotlin bytes stayed intact.
Corten has no configured component variants; shared inheritance/reset is verified
on the public native fixture rather than invented production definitions. The
copy and temporary editor profile were removed; no real user files were written.

Not verified: new runtime variant dispatch, running Corten propagation, physical
keyboard/IME or a full assistive-technology audit. These definitions are authoring
metadata; unchanged Swift/Kotlin output is expected. No dependency, lock, generated
source, runner policy, assertion or timeout changes are included.
