# Typed native component edit authorization

- **Status:** Proposed
- **Date:** 2026-12-13
- **Related:** #275
- **Extends:** Existing token-panel preview authorization

## Context

The VS Code panel authorizes token writes by retaining a core-produced preview
and rerunning tokenSet against current editor files. Component edits must preserve
that boundary and inherited overrides may introduce a new local component file.

## Decision

Use an operation-tagged edit record with typed token/component arguments. A
write must match one held preview, consume it once and rerun that same operation.
Keep the extension's source snapshot authoritative. Scope checks for a validated
new component use the core's proposed project; the webview supplies no paths or
source snapshots. Existing protected-path, symlink, generation and stamp guards
remain mandatory. Navigation reuses the browser component editor.

## Consequences

This gives up arbitrary core access and arbitrary file editing in the panel.
It adds explicit protocol/ledger cases and native acceptance work. No component
UI is considered verified until a real webview transaction passes. Preview-only
support may ship first without authorizing component writes.
