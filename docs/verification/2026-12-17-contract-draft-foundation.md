# Contract draft foundation verification

Part of #310; layer 1 of the state/event control plan. The new helper test first
failed for its absent module. An initial form-test attempt could not load the
unbuilt workspace core, so that startup failure is not regression evidence.
After building the prerequisite, the duplicate-name test failed on exact parent
production files (21 existing tests passed); final files were restored in finally.
The helper/form/control suite then passed, followed by the full web gate.

The helper reads exact literals and surgically edits one member. Tests preserve
Unicode, unsafe/incomplete-to-domain numeric source spellings, unknown members,
ordered event references and unrelated whitespace; malformed/ambiguous/nonobject
paths return no edit. Iterative duplicate detection covers escaped equivalent
names and nested objects/arrays. Every contract field refuses ambiguous names
before JSON serialization; existing property refusal wording remains recognizable.
Canonical Preview still owns semantic validation. No new schema or dependency.

This is a foundation and data-loss guard, not completed state/event controls or
live Corten propagation. Browser refusal evidence, final complete gates and exact
source identity are recorded in the PR. Typed forms, native authoring/dogfood,
platform/environment acceptance and assistive-technology review remain open.


The actual full native run failed its existing panel case “survives the project
disappearing” at the unchanged 30-second deadline (#345). A diagnostic execution
with watcher/registry observation preserved that assertion and passed 20 panel
cases: deletion was observed, one refresh removed the root and the panel cleared.
This does not establish the original cause or a passing full native gate. Logs
were retained, temporary instrumentation was restored, and this layer must remain
a draft until the native failure is resolved. No retry/skip/deadline relaxation
is used to turn the failing gate into passing evidence.
