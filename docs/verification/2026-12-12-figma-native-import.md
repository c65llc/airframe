# Figma native import verification

- **Status:** Verified with the scope-name correction in PR #185.
- **Date:** 2026-12-12.
- **Related:** #144, #142; [mapping spec](../specs/2026-12-12-figma.md).
- **Environment:** macOS, Figma Design on a Professional team; native
  variables import/export in the desktop app and Chrome.
- **Source:** PR #185 at `c6810547ac51f99e747884e471edf906e159bfaa`,
  followed by the `STROKE` / `FONT_STYLE` correction in this PR.
- **Scratch file:** [Airframe PR 185 native import verification](https://www.figma.com/design/CSeCZyaetWqWIZSbVNTuwa/Airframe-PR-185-native-import-verification?view=variables).

## Procedure and results

Imported `internal/emit/testdata/figma/app-design/` into a fresh file,
creating collections with the exact names in `IMPORT.md` and importing
base-mode files first. The textual golden test proves these files equal
what the exporter writes from `app-design`.

| Collection | Variables | Modes |
| --- | ---: | --- |
| Primitives | 63 | Value |
| Appearance | 23 | light, dark |
| Density | 6 | standard, touch |
| Titlebar | 1 | standard, mac-overlay |
| Tokens | 101 | Value |

All 194 variables imported. Exported all five collections using native
**Export modes** and compared their eight JSON files with the exporter’s
files. All 224 variable/mode entries have the expected names, mode names,
values and aliases. Dimensions were compared as pixel numbers, since
Figma exports FLOAT as `number`; sRGB channels/alpha were compared within
`0.000001` for Figma’s float32 storage. Same-collection references and
cross-collection alias target names/collection names survived. Descriptions,
WEB code syntax and hidden-from-publishing flags matched.

![Appearance modes and cross-collection aliases](figma-native-import/appearance.jpg)

![Density modes](figma-native-import/density.jpg)

![Titlebar modes](figma-native-import/titlebar.jpg)

## Scope correction

The first native round trip exposed a wire-format bug: Plugin API scope
names `STROKE_COLOR` and `FONT_WEIGHT` are not accepted by native import.
Nine Appearance variables lost stroke scope, and twelve Tokens variables
(strokes and weights) became `ALL_SCOPES`. The native format uses `STROKE`
and `FONT_STYLE` instead.

A regression test failed on the old names before the emitter changed.
Re-imported files with the native spellings and inspected the Scope tab:
only Stroke was selected for `button/border`, and only Font weight for
`weight-regular`. A second native export matched every non-primitive
scope, plus all other emitted extension metadata.

![Stroke-only scope after correction](figma-native-import/stroke-scope.jpg)

![Font-weight-only scope after correction](figma-native-import/weight-scope.jpg)

Empty primitive scopes are a native-import limitation: `[]` becomes
`ALL_SCOPES` for all 63 primitives. Their hidden-from-publishing flag
survives, but they remain available in local pickers. The guide and spec
now state this limitation instead of promising semantic-only pickers.

![Native import makes empty primitive scopes available everywhere](figma-native-import/primitive-scope.jpg)

## Re-import

Right-clicked the existing `Value` column header in Tokens and chose
**Import mode**. Importing a changed `button/radius-small` from 5px to 7px
reported **1 variable updated**. The collection remained at 101 variables
and one mode. Native export confirmed that all 101 variable IDs matched
the export before the update, and aliases still referenced the same
variables. Imported the original value again and confirmed 5px was restored.

![Existing mode updated without duplicate variables](figma-native-import/reimport.jpg)

## Automated verification

`TestFigmaNativeScopeNames` covers stroke, fallback colour and font-weight
wire names. The existing fixture suite covers all supported type rows,
combined axes, aliases, code syntax, publishing, filters, options, errors
and deterministic output. The CLI guide test executes its project and
compares the documented output. Export-action regressions also cover a
project switch while export is pending: a late success, invalid-project
result or worker failure writes nothing and preserves the new notice.
The failure notice retains the original cause and supplies a retry step. The Go suite, wasm vet/build, and web
lint/build/unit suites are run for the final PR head; the PR evidence table
records that commit and its results.

## Built app menu replay

Opened the built Airframe app in Chrome, chose **Open Example Project**,
then the project menu’s **Export for Figma**. The action reported seven
files at `design-system/generated/figma`, with `IMPORT.md` instructions
and the suggestion to configure a platform for future builds. This replay
used the example’s in-memory host; it does not claim a native-folder save.

![Built app Figma export action](figma-native-import/app-export.jpg)

## Not verified

Renaming/removing variables, changing their type, cyclic collection
re-import, published-library bindings in a separate consuming file,
Organization/Enterprise limits, and REST sync were not tested. Combined-axis
and duration cases are covered by automated fixtures, not this native
`app-design` replay. Per-token scope overrides remain outside PR #185.
The browser and desktop Export for Figma write paths have automated
coverage; this replay tested the resulting files in Figma, not a manual
round trip through each Airframe host.
