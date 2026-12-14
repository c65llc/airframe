# Native component authoring

- **Status:** Proposed
- **Date:** 2026-12-13
- **Related:** #275, #273, #106

Airframe's VS Code embed restricts navigation to token/contrast views and its
validated core channel explicitly excludes component editing. Browser controls
alone cannot satisfy native component authoring.

Expose component inventory/edit navigation using the existing browser views,
form groups and native controls. The extension supplies its own project files.
Accept only components (no arguments) and componentSet (one id/set record with
an optional boolean create). Reject reserved source snapshots, extra arguments,
malformed records and unrelated core functions before execution.

Represent held edits with their original operation and typed arguments. Apply
consumes exactly one owned preview, reruns the same operation against the current
project and compares all source/output bytes before WorkspaceEdit. Retain source
stamps, project/request generation checks, confined paths, protected directories,
symlink checks, vendored-base restrictions and source/output scope checks. A
new local inherited override must be authorized from the core-validated proposed
project's scope, never an arbitrary path supplied by the webview.

Native acceptance drives the real webview controls in disposable fixtures:
preview/apply, all default types, invalid drafts, shared/base preservation,
platform/environment token variations, unsaved buffers, reopen and stale-project
refusal. Include actual Corten source in disposable local verification; do not
commit private fixtures. Compare Swift/Kotlin generated defaults. Runtime-supplied
properties may override defaults; generated code does not prove native Corten
runtime propagation. No arbitrary evaluation, selectors or general write grants.
