# Focused local project config monitoring

- **Status:** Proposed
- **Date:** 2026-12-17
- **Related:** #345

## Context

A native panel retained a deleted project. Observation later passed, leaving the
original missed notification unproven. A real recursive-excluded fixture then
reproduced the failure. VS Code 1.105 traced a focused SDK delete as detected but
“ignored (not included)”; registration alone did not provide the needed delivery.

## Decision

Keep broad SDK discovery. Each registered file-scheme project owns one native,
nonpersistent directory watcher, filtering rename events to airframe.yaml or an
unknown filename. Refresh through the existing serialized registry queue. Dispose
monitors with their sessions; isolate failures and retain original causes.
Non-file providers retain their existing SDK behavior. No polling or new package.

## Consequences

This gives up a native watch handle per local project and a single monitoring
strategy across providers to make local config removal independent of workspace
recursive excludes. Node's watcher is already available in the extension host.
It does not establish new virtual-provider coverage or explain the first untraced
failure. The actual native exclusion reproducer must pass unchanged.

Alternatives: the existing broad SDK watcher failed the reproducer; a simple
RelativePattern watcher also failed in the pinned SDK. Periodic scanning would
add ongoing I/O and still delay updates. Private SDK APIs were not used.

References: [VS Code API](https://code.visualstudio.com/api/references/vscode-api#workspace.createFileSystemWatcher)
and [pinned 1.105 implementation](https://raw.githubusercontent.com/microsoft/vscode/1.105.0/src/vs/workbench/api/common/extHostFileSystemEventService.ts)
