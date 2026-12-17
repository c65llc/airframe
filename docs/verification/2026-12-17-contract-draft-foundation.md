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

## Integrated watcher validation

The hold above describes the original source, not the current integration result.
After #347 and #343 merged, GitHub rebased this layer to
`ba223afa253b2ef8d6f8d35a729fb717ca9f3b16`, containing main
`3e77e5bfd24415c756123b9c2576054ed4366e87` and the native filesystem watcher fix.
Its own full web gate passed (702 app, 61 core, 87 extension tests), all 57 actual
native cases passed across eight suites, and strict design checks passed. The
stronger native profile recursively excludes the deleted root from SDK watcher
notifications; the original deletion assertion and deadline remain unchanged.

The dependent authoring head `f7bf72d6c828d777c9d08cd76ebb9659fe5e457c` also passed
its full web gate (714/61/87), all 59 native cases and 90 component/embed browser
cases. This resolves the reproduced watcher integration hold. The unseen trigger
of the first intermittent incident remains unproven; this is not a claim about
all lifecycle failures or completion of #310/Corten platform propagation. Existing
Go code is unchanged by the integration; each current head still requires green
CI and a fresh clean automated review before protected merge.
