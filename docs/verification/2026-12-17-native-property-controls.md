# Embedded native property authoring verification

Part of #310; follows #342. New protocol tests failed first because unrecognized
property actions were ignored instead of refused. The native test target failed
for the missing panel method/status type. An additional malformed array-valued
kind regression failed before its explicit string-kind guard was added.

The real VS Code component suite then exposed a dropped canApply status field:
the webview reported button availability but the panel omitted it. Forwarding it
preserves false as well as true. The actual suite now passes all 11 cases,
including two new inherited-contract flows. Invalid proposals start from a fresh
unchanged draft; an earlier Preview cannot satisfy a later refusal assertion.

The flows use actual labelled controls for add/rename/type/enum/minimum/remove,
coherent default 2/minimum 1.5, Preview/Apply, explicit File Save and reopen.
They check unsaved buffers versus disk, both Swift/Kotlin exports, preservation
of all unrelated source/base bytes, invalid enum/minimum/duplicate-name refusal,
property removal and restoration of the exact shared contract. Writes keep the
existing source-stamp authorization; test actions cannot supply scripts,
selectors or file changes. Final full gates and source identity are in the PR.

Limits: these are actual embedded authoring controls over owned canonical
fixtures, not running Corten runtime behavior or an assistive-technology audit.
Actual Corten dogfood, structured state/event controls and complete environment
coverage remain open in #310. No schema, generated source, dependency, lockfile,
runner or CI policy changes.
