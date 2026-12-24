---
title: "Tokens Studio and Penpot: a token folder designers sync from git"
---

# Tokens Studio and Penpot: a token folder designers sync from git

The `tokens-studio` format writes your tokens as a **Tokens Studio
multi-file folder**: one JSON file per token set, `$themes.json` and
`$metadata.json`, in the W3C DTCG token format. The Tokens Studio plugin
for Figma syncs that folder from a branch of your repository, and Penpot
imports the same files, so designers see the tokens your apps build from,
with their references and modes intact. No step needs the network:
Airframe writes files, and the plugin reads them through git.

This guide is for teams that keep Airframe's token files as the source of
truth and want designers to work against them in Figma (through Tokens
Studio) or in Penpot. Output is byte-stable, so `airframe build --check`
and the `emitted-stale` rule guard it in CI like any other output. An
unfiltered build also records hashes of the generated files and individual
DTCG tokens in `airframe.lock.json`. Commit this receipt with the output;
it identifies the last generated designer token state.

## 1. Configure the platform

Add a platform that emits `tokens-studio` to `airframe.yaml`:

```yaml
platforms:
  design:
    emit: [tokens-studio]
    out: design-system/tokens-studio/
```

`out` is a folder (with or without the trailing `/`). Omitted, it is
`<content>/generated/tokens-studio/`. Run `airframe build`, and commit the
folder.

### Options

| Option | Values | What it does |
|---|---|---|
| `profile` | `tokens-studio` (default), `penpot` | `penpot` writes what Penpot reads: rem dimensions in px (at 16px to the rem) and numbers as strings, as Penpot's own export does, and leaves out the `border` tokens Penpot has no type for. |
| `singleFile` | `true`, `false` (default) | Writes every set, `$themes` and `$metadata` as keys of one JSON file at `out` (which must then name a file), for teams on Tokens Studio's free plan, which syncs a single file only. |

The platform's `tokens` filter (`include`, `exclude`, `tiers`) chooses
what goes into the folder, as on any platform.

## 2. What the folder holds

For a project with `appearance` (light, dark) and `density` (standard,
touch), both with a base value:

| Set file | Holds | Enabled by |
|---|---|---|
| `primitive.json` | Primitive tokens at their base values | Every theme, as `source` |
| `semantic.json` | Semantic and component tokens at their base values | Every theme |
| `widgets/<id>.json` | A widget's tokens | Every theme |
| `appearance/dark.json` | Values under `appearance:dark` | Theme `dark` in group `appearance` |
| `density/touch.json` | Values under `density:touch` | Theme `touch` in group `density` |
| `appearance/dark+density/touch.json` | Values under the combined key | No theme (see below) |

- **Themes.** Each axis is a theme group and each of its values a theme,
  in `airframe.yaml`'s order. The base value is a theme with no set of
  its own. Theme IDs are derived from the axis and value names, so a
  rebuild never shows Tokens Studio new themes.
- **Primitives are `source`.** Designers reference them, but they are
  not applied as styles or variables, as Airframe's tiers ask of app code.
- **References stay references.** A token that aliases another is written
  `"{blue.500}"`, so Tokens Studio resolves it through the active sets: a
  semantic token that aliases a primitive with a dark value needs no dark
  value of its own. A token whose value cannot stay a reference (a
  derived colour, or an alias to a token the platform does not write) is
  written resolved, under every mode key that changes it.
- **Set order.** `$metadata.json` lists primitives, semantics, widgets,
  then the mode sets, so a later set wins in Tokens Studio as the more
  specific mode key does in Airframe.
- **Retired tokens are not written.** A token that aliases one is written
  resolved.

### Types

| Airframe | Written as |
|---|---|
| `color` | `color`, hex (`#rrggbb`, or `#rrggbbaa` when not opaque), mapped into sRGB by CSS Color 4 |
| `dimension` | `dimension`, a unit string (`8px`, `0.5rem`; px only with `penpot`) |
| `number` | `number` (a string with `penpot`) |
| `fontFamily` | `fontFamilies`, the families joined by `, ` |
| `fontWeight` | `fontWeights`, a number |
| `shadow` | `boxShadow`: `color`, `type` (`dropShadow` or `innerShadow`), `x`, `y`, `blur`, `spread`; several layers as a list |
| `typography` | `typography`: `fontFamily`, `fontSize`, `fontWeight`, `letterSpacing`, `lineHeight`, each part a reference when it aliases |
| `border` | `border`: `color`, `width`, `style`; left out with `penpot` |
| `duration`, `cubicBezier`, `strokeStyle` | Left out: Tokens Studio and Penpot have no type for them |

A token left out because of its type is reported as
[`emit-type-unsupported`](/rules/emit-type-unsupported/), a warning.
Give it an `emit` list without `tokens-studio` to keep it off the platform
quietly. A border's `style` that aliases a `strokeStyle` token is written
as the keyword.

### Combined mode keys

Tokens Studio turns a set on when any active theme enables it, so no theme
can enable a set only when two themes are both active. Values under a
combined key such as `appearance:dark+density:touch` are written to their
own set, listed last, but no theme enables it, and the build reports it
as [`emit-axis-fixed`](/rules/emit-axis-fixed/), a warning. Designers
see each axis's values on its own.

## 3. Sync it in Tokens Studio

1. In Tokens Studio's settings, set **Token Format** to **W3C DTCG**.
2. Add a sync provider for your git host (GitHub, GitLab, Bitbucket or
   Azure DevOps), pointing at the repository, a branch such as
   `design/tokens`, and the folder from `out` as the file path. Multi-file
   sync and themes are Tokens Studio Pro features; on the free plan use
   `singleFile: true` and point the provider at the file.
3. Pull. The sets and theme groups appear as the tables above describe.

A developer's change rebuilds the folder; designers pull it. A designer's
push changes files under the folder, and `airframe lint` then reports the
folder as `emitted-stale` until the change is brought back into the token
source.

## 4. Import it in Penpot

Build with `profile: penpot`, then in Penpot open the tokens panel and
import the folder (or a zip of it). Penpot reads the sets, `$themes.json`
and `$metadata.json` alongside them.

Shadow color and dimension-property references are retained in the exported
boxShadow properties. The Penpot 2.20.0 editor exports shadow properties in
DTCG form and may wrap a whole-family font reference in a singleton array;
Airframe normalizes both forms during import. A dependency excluded by the platform filter is resolved
using the same mode-aware policy as other composite references.

## 5. Import an existing export

Run `airframe import tokens-studio <folder-or-file> --dry-run` with the export
inside the project folder. Both a multi-file folder and a single JSON file
with top-level token sets are accepted, using legacy or DTCG property names.
The preview lists every inferred tier and the files it would write. Remove
`--dry-run` after reviewing the plan, then run `airframe build` and
`airframe lint` to review the adopted system's policy findings.

When no `airframe.yaml` exists, import prepares one with independent theme
axes and a neutral JSON output. An existing configuration is kept and must
have compatible axes and options. The group's first option is the base by
default; `--base appearance:light,density:standard` chooses explicitly for a
new project. An existing project's configured bases are authoritative.

References and descriptions are retained. Set order comes from metadata, or
source order for a single file and sorted paths for a folder. Enabled and
source sets participate in resolution. The importer merges active source sets
independently for each theme combination, then checks that every normalized
token resolves equally in the generated Airframe modes. This checks normalized
values, not a live Figma/Penpot rendering. At most 4096 combinations are accepted.

Existing import output requires `--force`. Use `--force --dry-run` to preview
an update first. Other source files are included in validation, so `--force`
cannot hide token collisions in them. No files are written when validation or
the equivalence check fails; writes are staged inside the chosen project.

`--tier-map tiers.json` reads a JSON object mapping dotted token-path globs to
`primitive` or `semantic`. Otherwise literal-only tokens are inferred primitive,
and tokens with references semantic; every inference is printed. Component
ownership is not invented. Imported tokens go to
`<content>/tokens/imported.tokens.json`.

Supported inputs include hex/CSS colors, px/rem or unitless dimensions (px),
numeric strings, font families and weights, typography, borders and shadows.
Unsupported token types, extra composite properties, multi-value spacing,
unsupported arithmetic and color modifiers produce named errors.
Single-source scalar arithmetic such as `{space.unit} * 2` becomes an editable
Airframe calculation recipe, checked and resolved in every imported theme.
Repeated references to that same source are supported. Multiple sources, unit
conversion and unit-bearing coefficients are rejected; export resolved values
for those cases. Descriptions must be shared across themes. Token, group
and option names must already satisfy Airframe's lowercase identifier rules.
Tokens missing in some active theme combinations are reported rather than
assigned invented fallback values. Designer-tool IDs are not copied into the
Airframe configuration.
