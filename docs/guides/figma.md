# Figma: variables for Figma's own import

The `figma` format writes your tokens as **Figma variables**, in the
folder Figma's native variables import reads: one collection per folder,
one `<mode>.tokens.json` file per mode, in the W3C DTCG token format with
Figma's own `com.figma.*` extensions. Import it into a Figma file and
designers get your colours, dimensions, durations, numbers and font
families as variables, with their modes, aliases, scopes and code syntax.
No step needs the network or a Figma token: Airframe writes files, and a
person drags them into Figma.

This guide is for teams that keep Airframe's token files as the source of
truth and want a Figma file to match them. Output is byte-stable, so
`airframe build --check` and the `emitted-stale` rule guard it in CI like
any other output. The mapping it follows, checked against a real Figma
file and Figma's own export, is in
[the Figma integration spec](../specs/2026-12-12-figma.md).

## 1. Configure the platform

Add a platform that emits `figma` to `airframe.yaml`. This small project
has one mode axis, `appearance`, and a CSS platform alongside, which gives
each variable its CSS name as code syntax:

```yaml
# airframe.yaml
version: 1
content: design-system
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-theme}}
platforms:
  web:
    emit: [css]
    out: web/tokens.css
  design:
    emit: [figma]
    out: design/figma/
```

**`design-system/tokens/primitive.tokens.json`**

```json
{
  "gray": {
    "$type": "color",
    "50": { "$value": { "colorSpace": "srgb", "components": [0.98, 0.98, 0.98] }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
    "900": { "$value": { "colorSpace": "srgb", "components": [0.1, 0.1, 0.1] }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
  },
  "radius": {
    "$type": "dimension",
    "md": { "$value": { "value": 0.375, "unit": "rem" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
  }
}
```

**`design-system/tokens/semantic.tokens.json`**

```json
{
  "surface": {
    "$type": "color",
    "$value": "{gray.50}",
    "$description": "Window background.",
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "appearance:dark": "{gray.900}" } } }
  },
  "label": {
    "$type": "color",
    "$value": "{gray.900}",
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "appearance:dark": "{gray.50}" } } }
  },
  "control-radius": {
    "$type": "dimension",
    "$value": "{radius.md}",
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } }
  }
}
```

`out` is a folder (with or without the trailing `/`). Omitted, it is
`<content>/generated/figma/`. Run `airframe build`, and commit the folder.

For a one-off export, use `airframe export figma`. It selects the only
configured Figma platform, or the default projection when none is configured.
When several exist, pass `--platform NAME`. `--out DIR` changes the export
folder for this run (relative to the project root or absolute), without editing
configuration or writing other formats. It reads a local or cached base and
never fetches one; run `airframe extends fetch` first if a pinned base is missing.
`--json` returns the same diagnostics and written paths in the versioned report.
It also includes `projections`: per-token reasons and actual native values for
unit/font/type changes, color formatting or gamut mapping, flattened references,
retired tokens and combined-axis placement. Text mode prints the same notes to
stderr alongside skipped-token diagnostics. These are informational conversions,
so they do not add lint warnings or fail strict lint. Check gamut-mapped colors
and chosen fonts in Figma before using them. The readonly MCP export returns the
same projection records.

For a machine-readable export report, run `airframe build --platform design --json`.
The versioned JSON lists written, removed and stale paths, errors, warnings
and operational failures, with the command's exit code. Each skipped token
keeps its name and reason in `warnings`, exactly as text mode reports it.
`--check --json` reports stale paths without writing; an unchanged build
has an empty `written` list. See the [build report contract](../specs/2026-12-12-build-json.md).

In the app (in the browser or the desktop app), **Export for Figma** in the
project menu writes the same folder without a platform: with the first
platform that emits `figma` and its options if there is one, otherwise at
the defaults into `<content>/generated/figma/`. Without a platform, build
does not keep the folder current, so export again after changing tokens.

### Options

| Option | Values | What it does |
|---|---|---|
| `modeLimit` | a whole number, default `10` | The most modes a collection may have: 10 on a Professional team (checked), more on Organization and Enterprise. A collection with more fails the format, naming the tokens that need it. |
| `remBase` | a number, default `16` | Pixels to the rem. Figma takes dimensions in px only. |
| `publishPrimitives` | `true`, `false` (default) | Primitives are hidden from publishing unless this is set. Set it in a base project whose primitives other files alias. |
| `fonts` | token name → family | The family Figma gets for a `fontFamily` token, in place of the first family of its list that is not a CSS keyword (`Segoe UI Variable Text` is no use on a Mac). A token named here drops its alias. |

The platform's `tokens` filter (`include`, `exclude`, `tiers`) chooses
what goes into the folder, as on any platform.

## 2. What the folder holds

| Collection | Holds | Modes |
|---|---|---|
| `Primitives` | Primitive tokens whose values do not vary | `Value` |
| `Appearance` | Tokens whose own values vary on `appearance` | One per value, base first: `light`, `dark` |
| `Appearance × Density` | Tokens whose own values vary on both axes | One per combination: `light + standard`, … |
| `Tokens` | Every other token | `Value` |

- **Collections by axis.** A token goes in the collection of the axes its
  own values vary on, compared one alias step deep. A token that is the
  same alias in every mode goes in `Tokens`, and Figma resolves it through
  its target's collection. A derived colour or an alias whose target is
  excluded is written resolved and follows its sources' varying axes, so
  flattening cannot lose a mode. A `build`-bound or deferred axis makes no modes.
- **Aliases.** An alias to a variable in the same collection stays a
  reference, `"{gray.50}"`. An alias across collections is written as the
  value it resolves to, with `com.figma.aliasData` naming the target, as
  Figma's own export writes it; the import turns it back into an alias. An
  alias to a token this platform does not write, or a derived colour, is
  written resolved.
- **Values.** Colours are gamut-mapped into sRGB (CSS Color 4) and written
  as channels with a hex. Dimensions are px, durations seconds, font
  weights numbers. Retired tokens are not written.
- **Scopes** come from a whole `-`-separated segment of the token's name:
  `surface`, `bg` and `fill` are fills, `label` and `text` text fills,
  `border` and `stroke` strokes, `radius` corner radius, `gap` and
  `padding` gaps. A name with no role takes its alias target's; failing
  that, a colour is offered for fills and strokes, a dimension for gaps,
  sizes and radii, and a number or duration everywhere. The native file
  uses `STROKE` for stroke colours and `FONT_STYLE` for font weights; these differ from the
  Plugin API names. Figma imports an empty scope list as all supported
  properties, so primitives remain available in local pickers. They are
  still hidden from library publishing by default.
- **Descriptions** carry the token's own, with its tier, owner or widget
  on the last line.
- **Code syntax.** `WEB`, `iOS` and `ANDROID` hold the names the project's
  `css`, `swift` and `kotlin` platforms give the token, for those it has.

When the name does not describe a variable's intended picker, set an explicit
list on its first declaration:

```json
"$extensions": {
  "com.c65llc.airframe": {
    "figma": { "scopes": ["TEXT_FILL"] }
  }
}
```

Use [Figma API scope names](https://developers.figma.com/docs/plugins/api/VariableScope/)
in source, including `STROKE_COLOR` and `FONT_WEIGHT`; the native file uses
the spellings described above. Scopes must fit the variable's type. An
explicit list wins over role inference, including a primitive's empty
default, and an alias without its own role can inherit a target's explicit
list. `[]` requests no scopes but native import widens it to all supported
properties. This metadata never changes the publishing flag. A mode or
app override may change values, but may not replace this list.

For the project above, `airframe build` writes:

```text
$ airframe build
wrote design/figma/Appearance/dark.tokens.json
wrote design/figma/Appearance/light.tokens.json
wrote design/figma/IMPORT.md
wrote design/figma/Primitives/Value.tokens.json
wrote design/figma/Tokens/Value.tokens.json
wrote web/tokens.css
```

To export only the native files into a review folder, the written-file listing
on stdout is:

```text
$ airframe export figma --platform design --out review/figma
wrote review/figma/Appearance/dark.tokens.json
wrote review/figma/Appearance/light.tokens.json
wrote review/figma/IMPORT.md
wrote review/figma/Primitives/Value.tokens.json
wrote review/figma/Tokens/Value.tokens.json
```

`surface` and `label` change with appearance, so they are in
`Appearance`; `control-radius` is the same alias in every mode, so it is
in `Tokens`. Its value is `radius.md` in px, with the alias kept:

**Written: `design/figma/Tokens/Value.tokens.json`**

```json
{
  "control-radius": {
    "$type": "dimension",
    "$value": {
      "value": 6,
      "unit": "px"
    },
    "$description": "tier: semantic",
    "$extensions": {
      "com.figma.aliasData": {
        "targetVariableName": "radius/md",
        "targetVariableSetName": "Primitives"
      },
      "com.figma.scopes": [
        "CORNER_RADIUS"
      ],
      "com.figma.codeSyntax": {
        "WEB": "var(--control-radius)"
      }
    }
  },
  "$extensions": {
    "com.figma.modeName": "Value"
  }
}
```

## 3. Import it into Figma

Figma's variables import needs a Professional plan or above. The folder's
`IMPORT.md` lists the collections in the order to import them, so every
alias points at a variable that already exists:

**Written: `design/figma/IMPORT.md`**

```markdown
<!-- GENERATED by airframe from design-system/ — do not edit. Regenerate with `airframe build`. -->

# Import into Figma

Figma's variables import needs a Professional plan or above. Import the collections in this order, so every alias points at a variable that already exists. For each one, create a collection with exactly the name given (aliases between collections find their target by it), then drag in its files. Each file becomes a mode; rename the first mode if Figma does not take its name from the file.

1. **Primitives** (3 variables): `Primitives/Value.tokens.json`
2. **Appearance** (2 variables): `Appearance/light.tokens.json`, `Appearance/dark.tokens.json`
3. **Tokens** (1 variable): `Tokens/Value.tokens.json`
```

In the Figma file, open the Variables panel. For each collection in turn,
create a collection with exactly the name given (an alias across
collections finds its target by it), click **Import** in the empty
collection, and select its mode files together, base first. Each file
becomes a mode; its `com.figma.modeName` supplies the mode name.

When the tokens change, run `airframe build`. In each existing collection,
right-click the mode column header and choose **Import mode**, then select
the matching file. This updates matching variables in that mode without
adding a mode or duplicating variables. Checked on 2026-12-12: changing a
value and importing it again preserved all 101 variable IDs in `Tokens`,
including aliases. Renames, removals and type changes were not checked;
compare those in a scratch file before updating a shared library. See
[the native import verification](../verification/2026-12-12-figma-native-import.md).

## 4. What it leaves out

A Figma variable is one colour, number, string or boolean, so `shadow`,
`typography`, `border`, `strokeStyle` and `cubicBezier` tokens are left
out with an [`emit-type-unsupported`](../rules/emit-type-unsupported.md)
warning naming each one; `--json` reports the same. An `emit` list on the
token without `figma`, or the platform's `tokens: {exclude: [...]}`,
keeps them off it. Styles for them are planned, through the Figma plugin.


The shared token editor accepts `figma.scopes` through `airframe_token_set`: a canonical scope-name array sets an override, `[]` keeps it explicitly empty, and `null` restores inference. Preview first and use the source `recordVersion` as `baseVersion` for a write, as with other token edits. Unknown or type-incompatible scopes are refused by the canonical parser.

## 5. Check a committed snapshot for drift

Export the design's variables from Figma as native DTCG mode files. Commit the
export under the project root, preferably in a separate review folder, and
configure the comparison:

```yaml
figma:
  snapshot: review/figma
  platform: design
```

The platform is optional when only one configured platform emits Figma. Without
one, Airframe compares its default Figma export. Every lint run compares the
native snapshot with Airframe's emitted variables and modes, using the same
value and color tolerances as its native import proof. The
[`figma-drift`](../rules/figma-drift.md) rule reports changed, missing and extra
variables and the relevant mode context. It names the snapshot in the scan tally
and has warning severity by default. A strict lint run treats drift as an error.

For a one-off comparison, run `airframe figma diff --snapshot review/figma`.
The snapshot path is relative to the project root. Without `--snapshot`, the
command uses the configured path. `--platform NAME` overrides the platform
selection, and `--format json` or `--format md` writes a versioned machine-readable
report or Markdown job summary. The command exits 0 when the values agree, 1
when there are differences, and 2 for invalid input. Comparing snapshots works
offline and leaves the project and native export files untouched.

## 6. Import native variables back into Airframe

Export variables from Figma and place the collection/mode JSON files beneath one
directory. From an existing, lint-clean Airframe project, review a proposal:

```sh
airframe import figma ./native-export --dry-run --json
```

The report includes `PlanVersion`, mappings, metadata findings, lint and value
proof. Review those choices, then pass that exact version to apply:

```sh
airframe import figma ./native-export --plan-version 'sha256:REVIEWED_VERSION' --force
```

`--force` authorizes replacement of existing canonical token files. A changed
source, export, mapping choice, identity lock or target root invalidates the
preview; review a fresh dry run before retrying. Canonical changes are staged
before renaming, followed by generated outputs. An output failure names committed
files and asks you to rebuild. Multiple filesystem renames can complete
partway, and the report names the paths already committed.

Use `--file-key KEY` when the export's owning Figma file is known. Airframe reads
and updates root `figma.lock.json`, preserving other files' identities. The key
is your explicit assertion of the source file’s identity. Use
`--platform NAME` to select among configured Figma platforms.

For ambiguous names, modes or types, pass `--mapping choices.json`. Arrays keep
collection names distinct from slash-group variable names:

```json
{
  "names": [{"collection": "Theme", "name": "color/bg", "value": "surface"}],
  "modes": [{"collection": "Theme", "name": "Night", "value": "appearance:dark"}],
  "tiers": [{"collection": "Theme", "name": "color/bg", "value": "semantic"}],
  "types": {"surface": {"Type": "color"}}
}
```

When only tier choices are needed, `--tier-map tiers.json` accepts the same JSON
object with its `tiers` array alone. It can accompany a mapping file with other
choices. The report flags inferred tiers for review.

Configure the named axes and values in `airframe.yaml` first. Unknown modes are
refused with their source location; mapping does not silently invent an axis.
The mapping file is limited to 1 MiB. The same command also accepts a local
`uijig.figma` version 1 plugin pull JSON file containing native variables
and styles. The observed file key populates the identity lock; an explicit
conflicting `--file-key` is refused. Preview and apply use the same variable
proof and exact plan version as a native directory import.

The style proof compares each observed effect or text style's represented
properties with the resolved canonical token, including mode combinations,
color projection and Figma's geometry precision. Equivalent styles retain
their authored declarations, aliases and units. The report counts effect,
text and unobserved canonical styles. An unrecognized or changed native style
currently requires reviewing the corresponding canonical token before retrying
the import. Native style identities and observed properties are part of the
approved plan version.

## 7. Generate component Code Connect templates

Copy the component or component set's Figma node URL into its inventory entry.
Declare the repository-relative source file for each platform, and use contract
property names and enum values as the exact Figma property names and options.

```yaml
id: button
shared: true
figma: https://www.figma.com/design/ExampleFile/Button?node-id=1-2
implementations:
  web: src/Button.tsx
contract:
  properties:
    label: {type: string, default: Save}
    disabled: {type: boolean, default: false}
    variant: {type: enum, values: [primary, plain], default: primary}
```

Run `airframe figma connect` (or a full `airframe build`). The template lives at
`<content>/generated/figma-connect/web/button.figma.ts`. The command works
with cached bases offline, and `--check` reports missing, changed or obsolete
templates without writing. `fmt` leaves the generated templates alone. Use the
ordinary `emitted-stale` rule to check the outputs in a full lint run.

Airframe supports JSX/TSX, Swift, Kotlin and XAML declarations. The code name
comes from the implementation filename (or the Pascal-case inventory ID when
the basename is not a code identifier). Snippets assume the named component
accepts the contract's properties; review the real signature before publishing.
String, Boolean and enum properties read the corresponding Figma instance
properties. Integer properties are recorded as manual mapping comments. Source
files declared as unavailable, style-only files and inherited base entries with
no local implementations do not produce templates. Widgets require their own
component mapping inventory and are deferred.

Use a separate Code Connect configuration per platform when publishing so that
Figma receives the appropriate language and label. For the example above, save
this configuration at your project root:

```json
{
  "codeConnect": {
    "include": ["design-system/generated/figma-connect/web/**/*.figma.ts"],
    "label": "React",
    "language": "jsx"
  }
}
```

Adjust `include` to your content root; for SwiftUI use `swift`, for Compose use
`kotlin`, and for WinUI markup use `xml`. Install the official CLI and use its
`figma connect parse --config figma.config.json --exit-on-unreadable-files`
command to validate locally. After checking the source links and property
mappings, an authorized Figma user can run `figma connect publish --config
figma.config.json` with the required seat and library permissions. See Figma's
[CLI guide](https://developers.figma.com/docs/code-connect/cli-reference/) and
[template guide](https://developers.figma.com/docs/code-connect/template-files/).
Airframe generates files only. Publishing remains an explicit Figma CLI action.
