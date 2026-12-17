# Runtime property definition controls

Part of #310. Add labelled native controls beside the existing default/minimum
controls for property names, the four canonical types and enum members, plus
add/remove actions. Keep raw JSON available. Use the same draft and canonical
Preview/Save transaction: incomplete names, duplicate names, incompatible defaults
and stale state/event references must not be silently fixed or written.

Design: one fieldset per property in source order, name input, type selector and
one-enum-member-per-line textarea. Add focuses the new name; remove focuses the
nearest remaining name or Add. Reset disables all controls without losing drafts.
The shared web/embedded form owns these controls; no custom dialog or dependencies.
Edits preserve unrelated JSON bytes, unknown metadata and exact numeric literals.
Malformed or duplicate-key JSON remains repairable through raw editing.

Verify helper boundaries, rendered focus/reset/stale-preview behavior and actual
browser Preview/Save/reopen, refusal and both exports. Embedded native delivery,
state/event controls and actual Corten runtime propagation remain separate #310
acceptance; this slice does not close that issue.
