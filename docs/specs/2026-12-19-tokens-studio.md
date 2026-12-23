# Tokens Studio, Penpot and DTCG resolver mapping

- **Status:** Draft; self-hosted Penpot round trip recorded, Tokens Studio single-file GitHub sync pending
- **Date:** 2026-12-19
- **Related:** #152, #154, #155, #156, #157, #158, #161
- **Extends:** [Airframe design](2026-11-27-airframe-design.md), [Tokens Studio import mapping](2026-12-12-tokens-studio-import.md)

## Context

Airframe owns the typed token source and resolves it in a selected combination
of axes. The design-tool interchange needs to keep ordered sets, alias edges,
theme choices and explicit unsupported values visible to teams using either
the free or paid Tokens Studio plugin or Penpot. The DTCG Resolver Module
uses a separate document to describe context selection and set order.

The Tokens Studio plugin type documentation, GitHub sync instructions, Penpot
2.20.0 editor and 2025.10 DTCG resolver are the compatibility references for
this contract. The Tokens Studio 2.13.5 plugin was opened in a disposable
Figma draft and its free single-file GitHub connection form was inspected.
The live two-way GitHub operation remains pending its repository-scoped
credential. Paid plugin features are outside the live verification scope.

## Ordered sets and modes

Use the platform's include/exclude/tier filters before building the interchange
model. Exclude retired tokens. Preserve a reference when its target is also
emitted; otherwise resolve that reference in each context. Resolve Airframe
color arithmetic in the same way for designer-facing formats.

| Airframe source | Set name | Activation |
| --- | --- | --- |
| Primitive base | `primitive` | Every theme, `source` |
| Semantic and component bases | `semantic` | Every theme, `enabled` |
| Widget base | `widgets/<widget>` | Every theme, `enabled` |
| Axis value override | `<axis>/<value>` | Matching theme, `enabled` |
| Combined override | `<axis>/<value>+<axis>/<value>` | Explicit selection; no automatic theme activates it |

Emit one JSON file per set, plus `$themes.json` and `$metadata.json`.
`tokenSetOrder` starts with primitive and semantic, then widget names in sorted
order, single-axis sets in configured axis/value order, and finally combined
sets sorted by number of pairs then canonical key. The same precedence is
used when resolving tokens for the equivalence proof. References use dotted
paths, and an Airframe name collision or invalid path is reported before files
are written. The set selection of a theme uses `source` for primitive and
`enabled` for semantic and widget bases. Each axis is one theme group and each
value, including the base, is one theme. Stable theme IDs are the first 40 hex
digits of SHA-256 of `airframe/tokens-studio/<axis>/<value>`.

Tokens Studio activates a set if any selected theme enables it. Airframe's
combined key applies only when every pair matches. Consequently, combined
sets are retained at the end of the export but left out of automatic theme
activation; the warning `emit-axis-fixed` names the affected values. Designers
may manually activate the set for the intended combined context. The import
proof must distinguish the selected tool context from Airframe's original
combined context; it must refuse to claim equivalence for an unrepresented
combination.

The free plugin uses `singleFile: true`, writing the same sets as top-level
keys of `tokens.json` and the metadata as `$themes` and `$metadata` members.
The free plan supports GitHub pull and push of that file and manual set
selection. Advanced themes, automatic theme-group combinations and multi-file
sync require paid plugin features. The stored theme metadata is retained for
subsequent Airframe import; live free-plan theme editing is not promised.

## Bidirectional type mapping

The table records supported values and explicit exclusions in both directions.
`—` indicates no Airframe type or current provider emission. Exact aliases
remain references. A named `import-unsupported-type` finding or a named
value/shape finding prevents an unsupported import from writing. An omitted
emitter type reports `emit-type-unsupported`; this can be deliberately scoped
out through the platform's token filter.

| Airframe type | Tokens Studio type(s) accepted on import | Emitted to Tokens Studio | Penpot handling |
| --- | --- | --- | --- |
| `color` | `color` | `color`, sRGB hex with optional alpha | Hex accepted; original OKLCH precision/gamut is not encoded |
| `dimension` | `dimension` | `dimension`, px/rem strings | px strings, rem converted at the current interchange root of 16px |
| `dimension` | `spacing` | canonical `dimension` | A scalar is importable; multi-value spacing is refused |
| `dimension` | `sizing` | canonical `dimension` | Scalar px |
| `dimension` | `borderRadius` | canonical `dimension` | Scalar px; per-corner array has no scalar equivalent |
| `dimension` | `borderWidth` | canonical `dimension` | Scalar px; Penpot's `strokeWidth` spelling requires an explicit adapter rule |
| `dimension` | `fontSizes`, `fontSize` | canonical `dimension` | Scalar px |
| `dimension` | `letterSpacing` | canonical `dimension` | Scalar px; unsupported units are named |
| `number` | `number` | `number` | Numeric strings normalize to numbers |
| `number` | `opacity`, `alpha` | canonical `number` | Fraction, or percentage converted to fraction |
| `number` | `lineHeights`, `lineHeight` | canonical `number` | Unitless multiplier; independent line-height application is limited; preserve references in typography |
| `fontFamily` | `fontFamilies`, `fontFamily` | `fontFamilies`, comma-separated family names | String or array; singleton `{alias}` must remain a whole-family alias; mixed alias/fallback arrays are refused |
| `fontWeight` | `fontWeights`, `fontWeight` | `fontWeights`, numeric weight | Normalize numeric strings or known named weights; pair with font family in typography |
| `typography` | `typography` | `typography`, family/size/weight/letterSpacing/lineHeight | Composite parts may be references; extra unsupported parts are named |
| `border` | `border` | `border`, color/width/style | Current Penpot profile omits the border composite and reports its name |
| `shadow` | `boxShadow`, `shadow` | `boxShadow`, one layer or ordered list | Normalize `x`/`y` and `offsetX`/`offsetY`, `type` and `inset`; preserve property references |
| `duration` | `duration` | — in current emitter | Numeric with ms/s; standalone motion application unverified |
| `cubicBezier` | `cubicBezier` | — in current emitter | Four finite curve coordinates; standalone curve application unverified |
| `strokeStyle` | `strokeStyle` | — as independent token; border style keyword inline | Independent Penpot support unverified |
| `transition` | `motion`, `transition` only if a documented, equivalent adapter is established | — in current emitter | Composite transition is not part of the current Penpot interchange |
| — | `paragraphSpacing` | — | Potential dimension mapping; current importer refuses because source property semantics are not modeled |
| — | `paragraphIndent` | — | Same limitation as paragraph spacing |
| — | `textCase` | — | No Airframe token type |
| — | `textDecoration` | — | No Airframe token type |
| — | `gradient`, a gradient encoded as a color value | — | No Airframe gradient type; refuse as unsupported color/value |
| — | `asset` | — | No Airframe image/blob type |
| — | `boolean` | — | No Airframe boolean type |
| — | `text`, `string` | — | No Airframe content token type |
| — | `other` | — | No arbitrary token type |
| — | `composition` (legacy) | — | No dynamically typed collection of unrelated properties |
| — | Penpot `rotation` | — | No angle type in the Airframe token vocabulary |

The 2.13.5 plugin UI also lists Duration, Cubic Bezier and Motion, although
its published legacy type table does not enumerate those three in the same
way. Import and export handling must match the tested value format, rather
than infer support from the label. The DTCG resolver uses the standard format's
native names and value structures for all Airframe-supported types, including
`duration`, `cubicBezier`, `strokeStyle` and `transition`. The designer-tool
profile's lossy hex and unit-string encodings are not used for that resolver.

## Expressions, modifiers, tiers and import proof

Resolve aliases after merging the active sets, so a change to a primitive in
one mode reaches each dependent semantic token. The existing importer supports
single-source `number`, `dimension` and `duration` arithmetic as an editable
Airframe recipe, replacing the reference with `value` inside the expression.
Arithmetic with multiple distinct sources, unsupported functions or incompatible
units must be refused until an independent transform proves equivalence in
every imported context. Multiplicative scale, addition/subtraction, `min`,
`max` and `clamp` use the existing typed calculation semantics.

A Tokens Studio color modifier can be mapped to Airframe's relative OKLCH
color only when its operation and color space produce the same channels and
alpha in every context. For example, alpha multiplication of the same color
can retain the source alias; mixed-space lighten/darken and color mixes require
an independent color transform and proof, or a named refusal. The current
importer refuses modifier extensions with a corrective message. When #156 adds
`--keep-expressions`, preserve the exact original expression and modifier
metadata in an Airframe-namespaced `$extensions` object, independent of the
normalized or resolved value used for proof. Source text never executes.

Import reads DTCG and legacy `value`/`type` keys, ordered multi-file bundles
or a single top-level set map. The first theme in each group establishes its
base unless `--base` selects another for a new project. The existing project
configuration is authoritative. Ungrouped themes map to `theme`. When metadata
is absent, retain declaration order for one file and use sorted relative paths
for a folder. Refuse collisions, malformed names, missing base values and more
than 4,096 context combinations. Enabled and source-selected sets participate
in resolution. The importer must compare each normalized source token in each
context against Airframe's generated token contract and name each mismatch.
Independent provider transforms and actual round-trip evidence supplement the
normalized source comparison.

Infer a primitive for literal-only tokens and a semantic tier for aliases or
computed values; report each decision. `--tier-map <file>` accepts a JSON
object of dotted token-path globs mapping to `primitive` or `semantic`.
Ambiguous mappings are refused, and component/widget ownership is explicit
source metadata, not invented on adoption. `--dry-run` displays the complete
plan and report. Invalid import has no writes; existing destination requires
`--force` and validation against other loaded source files. Reconcile tracks
emitted hashes and previews source changes, with conflict reporting and an
explicit deletion opt-in, then rebuilds and proves the result (#157).

## DTCG Resolver Module 2025.10

Use the [published resolver schema](https://www.designtokens.org/schemas/2025.10/resolver.json)
with a resolver document and local DTCG token set files. The set inventory uses
the same tier and mode partition. Each actual axis is one modifier, with one
context per value and `default` equal to its configured base. Base sets are
ordered first and the axis modifiers follow in configured precedence. Context
arrays contain references to the set for that value or an empty array for a
base value without overrides. Resolve aliases after applying the last-wins
order; first require Airframe to resolve its own overlapping keys without ambiguity. Refuse an unsafe set reference or unsupported foreign token shape before
writing an imported project.

There is no conditional predicate combining multiple independent modifier
inputs in the standard. A combined Airframe key can therefore be represented
by an additional explicit final modifier, reserved as `airframe-combined`,
only in a document that actually contains combined overrides. Its contexts
are complete canonical axis selections, each referring to all matching
combined sets in specificity order, or an empty array. Mark the convention
in that modifier's `uijig.com/airframe` extension and require an explicit
selection. Consumers must provide the derived combined-context value along
with the independent axes; Airframe validates their consistency on import
and resolution. Standard consumers can select the same context explicitly.
Refuse a reserved-name collision. When no combined keys exist, omit the extra
modifier entirely. Do not place combined sets unconditionally in resolution
order, which would change unrelated contexts.

Inside #158, use the schema and a separate reference implementation driven by
explicit context inputs. Test every `app-design` context, including the base,
against the exact neutral Airframe contract; use a separate combined-mode fixture
to verify complete and inconsistent selections. Keep the normalized
Airframe-specific data shape distinct from the externally standardized DTCG
set values.

## Real tool verification

### Penpot 2.20.0, self-hosted editor, 2026-12-19

A disposable loopback-only Penpot instance imported `app-design` in the
Penpot profile. The returned editor export was compared with the same ZIP
rather than a manufactured fixture. Results below are recorded directly from
the files and the corrected Airframe importer (#156).

| Check | Result |
| --- | --- |
| ZIP input SHA-256 | `66ffbe6162f5bda905912ce6582ada54e1a5887fed5e3c1a27c16435e9ebd3e1` |
| Actual JSON export SHA-256 | `a01b9425a3eaaea47a8300b6bc7da2be534260cf21ab3f64a73b55e9bc39aa` |
| Sets and themes | 13 sets, eight themes in four groups; identical set order and IDs |
| Token entries | 289 before and 289 after; zero added or removed |
| Raw values changed | Nine: five shadow entries and four font-family entries |
| Raw types changed | 11 `boxShadow` entries returned as `shadow` |
| Descriptions changed | Three; empty/default descriptions normalized |
| Theme/metadata differences | Every primitive state became `enabled`; export added empty `activeThemes` and `activeSets` arrays |
| Normalized source and returned export | 251 token names each; 4,016 equivalent token/context comparisons across 16 contexts |
| Imported source token contract | Corrected importer produced byte-identical normalized neutral contracts |

The returned font family arrays contained whole-reference values. The importer
regression on #156 preserves those aliases, instead of storing braces as a
literal font family. The source Airframe contract still retains information
that the design-tool format does not encode: 54 differing inferred tiers,
component/widget ownership and original OKLCH precision. Those differences are
reported and are not represented as an exact original-metadata round trip.
The captured editor screenshots and raw returned file are part of the #156
verification work. Hosted Penpot and a second Penpot release remain untested.

### Tokens Studio 2.13.5, free single-file GitHub sync, 2026-12-19

The disposable Figma draft was initialized with the community plugin and its
GitHub sync form set to a private scratch repository, default branch and
`tokens.json`. The seed is the Airframe `app-design` single-file output at
scratch commit `6d84f0fb8da85da3cdee829cb01327dc81414e89`, SHA-256
`68ca79b5b6f202f72b390ccddb21162d1a07355cae1a5abb5948d6c4e17b5e2d`.
The plugin explicitly identifies multi-file themes as paid features. The
credential must be scoped only to the scratch repository and supplied through
the plugin. The actual pull, one deliberate small token change, push and
committed diff are pending. This section must record the resulting set and
value diff before the live single-file acceptance is claimed.

## References

- [Tokens Studio type inventory](https://docs.tokens.studio/manage-tokens/token-types/)
- [Tokens Studio GitHub sync](https://docs.tokens.studio/token-storage/remote/sync-git-github)
- [Penpot design tokens](https://help.penpot.dev/user-guide/design-systems/design-tokens/)
- [DTCG Resolver Module 2025.10](https://www.designtokens.org/tr/2025.10/resolver/)
- [Tokens Studio and Penpot guide](../guides/tokens-studio.md)
