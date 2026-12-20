# Token property and context authoring coverage

- **Related:** #106 and c65llc/corten#9
- **Extends:** [Outliner token and variation authoring](2026-12-10-outliner-authoring.md)

The field coverage regression reads the exact shared tokenSet writable keys and
name formats accepted by the token schema, then compares them to the actual
dimension token form. All existing writable metadata, names, density shorthand
through canonical mode keys, and manually added legal combined modes have an
authoring field. Fixed-name formats explicitly explain the current restriction
to their standard emitted spelling; Swift, Kotlin and XAML retain editable
custom names. Clearing a token's retired flag removes the optional marker.

The shared Values report preserves both explicit empty Figma scopes and
inference. The form distinguishes a cleared field from an explicit JSON empty
array and refuses non-string arrays before Apply. The existing canonical parser
still checks scope names, duplicates and type validity in the proposed project.
Context origins are requested only by the variation chooser, obtained from the
same authored value selection as token resolution, and identify the supplying
mode and file/line before following an alias.

Failing-first report and form regressions pass; the focused shared report and
WASM bridge tests, all 26 edit-form tests, core production TypeScript build,
app and VS Code typechecks and scoped ESLint pass. A disposable CLI project
with the browser fixture's CSS, Figma, Swift and Kotlin emitters built the
combined override and preserved the fixed CSS name. The fixed-name limitation
is intentionally verified with an invalid custom spelling refused by the core.

The complete browser and installed VS Code test cases additionally exercise
scope validity, explicit empty vs inference, fixed-name refusal, a custom
native name, actual source/effective context origin, save/reopen/reset and
unchanged sibling properties. Full cross-engine and desktop/extension gate
results are recorded for the exact PR head before merge.

The initial full browser lane passed the new token authoring cases on all
three engines and identified an embedded protocol gap. A focused failing
guard test now covers explicit true/false origin requests and refuses
non-boolean values. The corrected message guard permits the bounded,
read-only provenance option without relaxing the reserved-field or
unknown-option checks. All 13 message guard tests and app and extension
type checks pass. A fresh full browser and installed-editor gate is required.
