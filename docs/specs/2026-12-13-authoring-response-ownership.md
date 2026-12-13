# Authoring response ownership

- **Related:** #244; #239

The shared token/component editor must keep fields editable while Preview or Save
is pending. A reply may update preview, status or draft text only while its
request, draft revision, record and project still own the form. Preview also
requires the unchanged source snapshot. Saving may legitimately replace that
snapshot, so its response instead checks draft and project ownership. Newer text
survives old successes and failures; disposed forms ignore all replies. Busy
state belongs to the active request and releases even when a draft has changed.

Keep native fields, existing file-stamp checks and retained-save behavior. The
tradeoff is discarding obsolete preview results, requiring a new Preview for the
new draft. No platform-specific behavior or new grammar is introduced.

The first local edit of an inherited component creates its source file. Save must
accept that null-to-created-source transition for the same record/project/draft,
using source paths returned by its actual edit operation. Unrelated source moves
remain fenced. Preview still requires an unchanged source path and snapshot.
