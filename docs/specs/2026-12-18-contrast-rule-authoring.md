# Contrast rule authoring

- **Status:** In progress
- **Related:** #354; c65llc/corten#151

Corten can edit token values and platform/environment variants in Airframe, but
Contrast currently tells authors to edit invariants.yaml. Its matrix already
retains complete context keys; the gap is rule authoring, not context grouping.

Add create, edit and remove controls for local contrast invariants. Fields are
ID, foreground token, one background or an ordered bottom-first background
stack, minimum ratio and forEach axes. Use the actual invariants schema and
project validation. Preserve scalar/list representations unless deliberately
edited, comments, ordering, all unrelated invariant kinds and imported sources.
Inherited rules remain identifiable and read-only; never silently override a
base rule. No new YAML vocabulary or UI-owned contrast calculation.

The shared core supplies rule records and planned edits through the existing
source/generated-output transaction. Native/browser/embedded hosts own writes.
Preview shows core diffs and lint changes; Save uses source ownership and stale
snapshot checks. Invalid types, missing records, duplicate creation, incompatible
kinds and stale edits refuse writes with a next step. A valid rule may reveal
contrast failures: report them, without disguising lint as a schema refusal.

The UI uses existing inspector fields, native buttons/selects and confirmation
patterns under app-design. Creating a rule requires explicit initial values;
editing a rule must not depend on it already producing matrix cells. Preserve
keyboard focus and accessibility labels. Removal must preserve unrelated rules
and be previewable before Save. Reopen must recover exact saved field values.

Verify Go planning/preservation/refusals, typed WASM calls and ownership/staleness,
then browser and supported embedded edit/preview/save/reopen/remove with real
Corten error roles and all declared contexts. Run existing Go, web, browser and
host integration gates for each affected layer; no dependencies or runner jobs.
Tradeoff: only contrast authoring is added here; other invariant kinds remain
preserved and visible through their existing workflows.
