# Native preset and event authoring proof

Part of #310, following #348/#349. Extend the integration-only component preview
message with bounded semantic state/event actions. Fixed named controls only: no
selectors, scripts, file paths or write payloads. Reuse current project/revision
ownership, Preview authorization and explicit Apply/File Save lifecycle.

Exercise the actual VS Code webview over an inherited contract: create/rename
presets, include/remove assignments, edit all four types; create/rename events,
select/reorder/remove payload references; reject invalid proposals without writes;
save and reopen; remove overrides and restore the shared contract. Verify both
exports, unchanged base/unrelated bytes and unsaved buffers versus disk.

This proves embedded authoring over owned fixtures. It gives up claiming actual
Corten runtime propagation, which requires the subsequent Mac/Android dogfood
run. No new schema, dependencies, runners or CI changes.
