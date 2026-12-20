# The project format

An Airframe project is a handful of plain files: `airframe.yaml` at the
root, and under its content folder the token files, the component files,
`invariants.yaml` and `retired.yaml`. `airframe build` writes the
outputs from them. This page is the map: every file, every key, and a
small example of each, all from one project that builds and lints clean.
Where a topic has a guide of its own, this page links to it instead of
repeating it.

New to Airframe? `airframe init` writes a starting project, and the
[README's quick start](../../README.md#quick-start) walks through it.
The JSON Schemas Airframe validates every file with are in
[`internal/schema`](../../internal/schema), and on the site under
Reference.

## The layout

The example project, after `airframe build`:

```text
airframe.yaml
design-system/
  tokens/
    primitive.tokens.json
    semantic.tokens.json
    component.tokens.json
  themes/
    dark.tokens.json
  components/
    button.yaml
  invariants.yaml
  retired.yaml
web/src/
  app.css
  button/button.css
  generated/tokens.css
ios/
  Shared/Row.swift
  Shared/Button/Button.swift
  Shared/Generated/DesignTokens.swift
  App/Assets.xcassets/Tokens/
```

- **`airframe.yaml`** says where the design system lives, which modes
  its values vary by, and what each platform gets.
- **The content folder** (`content:`, here `design-system/`) holds the
  rest. Every `*.tokens.json` anywhere under it is a token file; the
  folder names (`tokens/`, `themes/`) are only a convention. Components
  are `components/<id>.yaml`, and `invariants.yaml` and `retired.yaml`
  sit at its top. Each of those three is optional.
- **The outputs** (`web/src/generated/`, `ios/Shared/Generated/`, the
  asset catalog) are written by `airframe build`, never by hand.
- **The consumers** (`web/src/**/*.css`, `ios/**/*.swift`) are your app's
  own code, which lint reads to check every token reference.

## `airframe.yaml`

The whole file:

**`airframe.yaml`**

```yaml
version: 1
content: design-system
tiers:
  primitive: {readableBy: [semantic]}
  semantic: {readableBy: [component, consumers, emitters]}
  component: {readableBy: [owner]}
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  web:
    emit: [css]
    out: {css: web/src/generated/tokens.css}
    consumers: ["web/src/**/*.css"]
    options:
      declarations:
        base: {color-scheme: light}
        "appearance:dark": {color-scheme: dark}
  apple:
    emit: [swift, colorsets]
    out: {swift: ios/Shared/Generated/DesignTokens.swift, colorsets: ios/App/Assets.xcassets/Tokens/}
    consumers: ["ios/**/*.swift"]
    wrappers:
      - root: Theme
        generated: true
lint:
  rules: {fallback-literal: error}
```

| Key | What it is |
|---|---|
| `version` | Always `1`. Required. |
| `content` | The content folder, from the project root. Default `design-system`. |
| `tiers` | Each tier's name and who may read its tokens (below). Omitted, the three tiers shown. |
| `modes` | The axes a value can vary by: appearance, density, an app, a brand (below). |
| `accentGroups` | `required: [...]`: the tokens every mode of an axis with `group: accent` must set ([`accent-group-partial`](../rules/accent-group-partial.md)). |
| `platforms` | What each platform gets and where its code is (below). |
| `naming` | Per emit format, the template of a token's spelling, such as `swift: "DesignTokens.{camel}"`. Only Swift reads it so far ([Apple](apple.md#1-configure-the-platform)). |
| `lint` | `rules: {<rule>: error \| warn \| off}`: a rule's severity for this project. |
| `gantry` | The Gantry project that `@ruling:` references resolve against. Default `gantry.yaml`, used when it exists ([Components](components.md#3-rulings-and-gantry)). |
| `comps` | Globs of HTML design comps lint reads for patterns no component models ([`comp-pattern-unmodelled`](../rules/comp-pattern-unmodelled.md)). |
| `figma` | Optional offline native variable snapshot (`snapshot`) and the Figma output platform (`platform`) to compare with it ([`figma-drift`](../rules/figma-drift.md)). |
| `extends` | A base project, pinned at a commit, that this one builds on ([Extending a base project](extends.md)). |

### Modes, axes and base values

Each key under `modes` is an **axis**, and `values` lists its values. A
token's `$value` is its value at each axis's **base value**; any other
value of an axis, or a combination of them, is a **mode key**, written
`axis:value` and joined with `+` (`appearance:dark`,
`appearance:dark+density:compact`), under which a token may give a value
of its own.

**From `airframe.yaml`**

```yaml
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}
```

- **The base value** is the one rendered when nothing selects another:
  the value whose only `web` selector is a bare `:root` (here `light`),
  or else the axis's `base:` (here `standard`). Every axis has exactly
  one, and a mode key never names it
  ([`mode-base-value`](../rules/mode-base-value.md)).
- **`binding`** is `runtime` (the default: the app switches it live, and
  every value ships in one output) or `build` (one build per value, such
  as one app target each; a platform's `fanOut` writes one output set per
  value of a `build` axis).
- **`web`** spells each value as CSS: a selector per value, or `attr`
  for `[data-density='compact']`-style attributes, with `also` adding a
  media query that applies while the attribute is unset.
- **`group: accent`** makes each value of the axis an accent group,
  which must set every token `accentGroups.required` lists, as a per-app
  accent does in the
  [design spec](../specs/2026-11-27-airframe-design.md#62-airframeyaml).

A token gives mode values either inline or in a file of their own (see
[Mode values](#mode-values-inline-or-in-a-theme-file) below).

### Platforms

Each key under `platforms` is a platform you name; what it gets is
`emit`, the formats it writes: `css`, `json`, `swift`, `colorsets`,
`kotlin`, `xaml`, `tokens-studio` (a folder Tokens Studio syncs and
Penpot imports; see [Tokens Studio and Penpot](tokens-studio.md)),
`figma` (a folder Figma's variables import reads; see [Figma](figma.md)), 
`resolver` ([DTCG Resolver Module](dtcg-resolver.md)), and `sketch`
(mode-specific resource libraries; see [Sketch](sketch.md)).

**From `airframe.yaml`**

```yaml
  web:
    emit: [css]
    out: {css: web/src/generated/tokens.css}
    consumers: ["web/src/**/*.css"]
    options:
      declarations:
        base: {color-scheme: light}
        "appearance:dark": {color-scheme: dark}
```

| Key | What it is |
|---|---|
| `emit` | The formats, one or a list. |
| `out` | Where each format is written, from the project root: a path, or a map of format to path. Omitted, a path under `<content>/generated/` per format; [`storybook`](storybook.md) defaults to `.storybook/airframe-modes.ts`. |
| `consumers` | Globs of the app code that reads the tokens. Lint checks every reference in them ([Consumers](consumers.md)). |
| `options` | Per-format settings. `css` reads `declarations` and `prefix`; `colorsets`, `kotlin`, `xaml`, `tokens-studio`, `figma` and `sketch` read their own ([Apple](apple.md), [Android](android.md), [Windows](windows.md), [Tokens Studio](tokens-studio.md), [Figma](figma.md), [Sketch](sketch.md)). An option no emitted format reads is `schema-invalid`. |
| `wrappers` | Hand-written layers over the generated code, so a read through one counts like a direct read ([Consumers](consumers.md#3-wrappers)). |
| `fanOut` | A `build` axis: one output set per value, with `{<axis>}` in `out` ([Apple](apple.md#1-configure-the-platform)). |
| `tokens` | `include`, `exclude` (globs over token names) and `tiers`: which tokens this platform writes ([Extending a base project](extends.md#which-tokens-a-platform-gets)). |
| `externalProperties` | For `css`: globs of custom properties a library defines (`--radix-*`), which are not tokens ([Consumers](consumers.md#third-party-css-properties)). |

**`declarations`** are plain CSS declarations that are not tokens, such
as `color-scheme`, keyed by `base` (the `:root` block) or a mode key.
The CSS emitter writes them at the top of that key's block, before the
custom properties; see the `color-scheme` lines in
[the CSS this project builds](#generated-outputs). A key that names a base
value, or a custom property (`--x`, a token's to declare), is
`schema-invalid`.

**`prefix`** puts a word in front of every custom property the CSS
emitter writes: with `prefix: site`, the token `accent` is
`--site-accent`, and an alias reads `var(--site-accent)`. Use it when the
tokens share a page with a framework's own properties (Starlight's
`--sl-*`, a page's `--accent`). Consumers then read the prefixed names,
and lint resolves them; an unprefixed `var(--accent)` is not a token. The
prefix is lowercase letters, digits and single hyphens, starting with a
letter. Figma's WEB code syntax follows the first css platform's prefix,
and `airframe import figma` takes it off again, so `var(--site-accent)`
maps back to `accent`. `airframe import css` does the same for a
stylesheet that already carries the prefix: `--site-accent` imports as
the token `accent`. `airframe extract` reads a board's
`var(--site-accent)` as the token `accent` too.

**`wrappers`** declare how app code reads tokens other than by the
generated name. Here `Theme` exposes the generated members unchanged
(`generated: true`), so `Theme.buttonBg` in Swift reads `button-bg`:

**From `airframe.yaml`**

```yaml
    wrappers:
      - root: Theme
        generated: true
```

**`ios/Shared/Button/Button.swift`**

```swift
import SwiftUI

struct PrimaryButton: View {
    var body: some View {
        Text("Save")
            .frame(minHeight: Theme.buttonH)
            .background(Theme.buttonBg)
    }
}
```

A wrapper can instead `map` members to tokens, or match them with
`patterns`; see [Consumers](consumers.md#3-wrappers).

### Tiers

A tier says who may read a token. `tiers` names each one and lists its
readers: other tier names, `owner` (the files of the component that owns
the token), `consumers` (app code) and `emitters` (the outputs). This
project writes out the defaults, which you get when `tiers` is omitted:

**From `airframe.yaml`**

```yaml
tiers:
  primitive: {readableBy: [semantic]}
  semantic: {readableBy: [component, consumers, emitters]}
  component: {readableBy: [owner]}
```

So a **primitive** is a raw value (a ramp step, a hue) that only
semantic tokens alias; a **semantic** token is a role (`surface`,
`ink`) that aliases a primitive and that app code reads; and a
**component** token belongs to one component and is read only by that
component's files. Lint holds the tiers:
[`tier-violation`](../rules/tier-violation.md),
[`literal-in-semantic`](../rules/literal-in-semantic.md),
[`primitive-read-by-consumer`](../rules/primitive-read-by-consumer.md)
and [`token-owner-violation`](../rules/token-owner-violation.md).

### Lint rules

`lint.rules` sets a rule's severity for the project: `error`, `warn` or
`off`. `airframe rules` lists every rule and its default, and each has a
page, such as [`fallback-literal`](../rules/fallback-literal.md). Here a `var()` fallback that restates a
token's value fails the build instead of warning:

**From `airframe.yaml`**

```yaml
lint:
  rules: {fallback-literal: error}
```

A rule that a base project's invariants report cannot be lowered or
turned off; see [Extending a base project](extends.md#the-bases-invariants-hold).

### `extends`

A project can build on a base project in another repository (or a folder
of this one), pinned at a full commit SHA: the base's tokens, components
and invariants join this project's, read-only, and `build` writes
`airframe.lock.json`. `airframe extends vendor` writes a copy of the base
into `.airframe/base/<name>/` for the web, desktop and VS Code apps, which
cannot fetch it. The keys (`name`, `repo`, `commit`, `path`,
`overrides`, `exempt`) and the whole workflow are in
[Extending a base project](extends.md).

## Token files

A token file is JSON in the [Design Tokens Community Group
format](https://www.designtokens.org/tr/drafts/format/): nested groups,
where a member with a `$value` is a token and any other member is a
group. A token's name is its path joined with `-`: `gray.500` is
`gray-500`, written `--gray-500` in CSS and `gray500` in Swift.

- **`$type`** is the token's type, set on the token or on a group for
  every token under it: `color`, `dimension`, `number`, `fontFamily`,
  `fontWeight`, `duration`, `cubicBezier`, `shadow`, `strokeStyle`, or
  one of the composites `typography`, `border` and `transition`.
- **`$value`** is a literal of that type, or an alias.
- **`$description`** says what the token is for. `airframe find`, `show`
  and the apps show it.
- **`$extensions["com.c65llc.airframe"]`** holds what DTCG has no word
  for: the token's `tier`, and the keys in
  [the table below](#airframe-extension-keys).

The example's tokens are written one per line so they fit here;
`airframe fmt` spreads them out, one key per line, and lint reports a
file that is not formatted ([`not-formatted`](../rules/not-formatted.md)).

### Literals, by type

The primitives give a literal of every type:

**`design-system/tokens/primitive.tokens.json`**

```json
{
  "gray": {
    "$type": "color",
    "50": {"$value": {"colorSpace": "oklch", "components": [0.98, 0.004, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "500": {"$value": {"colorSpace": "oklch", "components": [0.55, 0.01, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "900": {"$value": {"colorSpace": "oklch", "from": "{gray.500}", "components": [0.2, "c", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "blue": {
    "$type": "color",
    "500": {"$value": {"colorSpace": "srgb", "hex": "#2563eb"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "300": {"$value": {"colorSpace": "oklch", "from": "{blue.500}", "components": ["l + 0.2", "c * 0.6", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "red": {
    "$type": "color",
    "500": {"$value": {"colorSpace": "srgb", "components": [0.85, 0.176, 0.125]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "space": {
    "$type": "dimension",
    "1": {"$value": {"value": 4, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "2": {"$value": {"value": 8, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "3": {"$value": {"value": 0.75, "unit": "rem"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "font": {
    "sans": {"$type": "fontFamily", "$value": ["Inter", "system-ui"], "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "strong": {"$type": "fontWeight", "$value": "semi-bold", "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "leading": {"$type": "number", "$value": 1.5, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "motion": {
    "quick": {"$type": "duration", "$value": {"value": 120, "unit": "ms"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "ease": {"$type": "cubicBezier", "$value": [0.2, 0, 0, 1], "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "bouncy": {"$type": "cubicBezier", "$value": [0.35, 1.4, 0, 1], "$extensions": {"com.c65llc.airframe": {"tier": "primitive", "spring": {"mass": 1, "stiffness": 300, "damping": 20}}}},
    "fade": {"$type": "transition", "$value": {"duration": "{motion.quick}", "delay": {"value": 0, "unit": "ms"}, "timingFunction": "{motion.ease}"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "lift": {"$type": "shadow", "$value": {"color": {"colorSpace": "oklch", "components": [0, 0, 0], "alpha": 0.2}, "offsetX": {"value": 0, "unit": "px"}, "offsetY": {"value": 1, "unit": "px"}, "blur": {"value": 3, "unit": "px"}, "spread": {"value": 0, "unit": "px"}}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
  "body": {"$type": "typography", "$value": {"fontFamily": "{font.sans}", "fontSize": {"value": 1, "unit": "rem"}, "fontWeight": 400, "letterSpacing": {"value": 0, "unit": "px"}, "lineHeight": "{font.leading}"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
  "hairline": {"$type": "border", "$value": {"color": "{gray.500}", "width": {"value": 1, "unit": "px"}, "style": "solid"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive", "emit": ["css"]}}}
}
```

| `$type` | `$value` |
|---|---|
| `color` | An object with `colorSpace` (below). A bare string is never a colour: it is an alias. |
| `dimension` | `{"value": <number>, "unit": "px" \| "rem"}` |
| `number` | A number. |
| `fontFamily` | A name, or a list of names, first choice first. |
| `fontWeight` | 1 to 1000, or a DTCG name: `thin` (`hairline`), `extra-light` (`ultra-light`), `light`, `normal` (`regular`, `book`), `medium`, `semi-bold` (`demi-bold`), `bold`, `extra-bold` (`ultra-bold`), `black` (`heavy`) or `extra-black` (`ultra-black`). |
| `duration` | `{"value": <number>, "unit": "ms" \| "s"}` |
| `cubicBezier` | `[x1, y1, x2, y2]`, with x1 and x2 from 0 to 1. |
| `shadow` | A layer `{color, offsetX, offsetY, blur, spread, inset?}`, or a list of layers. Color and dimension properties may be literals or references to tokens of those types; inset is a literal boolean. |
| `strokeStyle` | A keyword: `solid`, `dashed`, `dotted`, `double`, `groove`, `ridge`, `outset` or `inset`. The DTCG object form (`dashArray`, `lineCap`) is not supported. |
| `typography` | `{fontFamily, fontSize, fontWeight, letterSpacing, lineHeight}`, every part given: a `fontFamily`, a `dimension`, a `fontWeight`, a `dimension` and a `number` (a multiple of the size). |
| `border` | `{color, width, style}`, every part given: a `color`, a `dimension` and a `strokeStyle`. |
| `transition` | `{duration, delay, timingFunction}`, every part given: a `duration`, a `duration` and a `cubicBezier`. |

### Composite types: typography, border and transition

`typography`, `border` and `transition` are composites: one token holds
a whole text style, border or animation timing, as a design tool's text
style, stroke or prototype transition does. Each part
is a literal of its type or an alias to a token of that type, so a
composite is usually built from the scale it belongs to:

**From `design-system/tokens/primitive.tokens.json`**

```json
  "body": {"$type": "typography", "$value": {"fontFamily": "{font.sans}", "fontSize": {"value": 1, "unit": "rem"}, "fontWeight": 400, "letterSpacing": {"value": 0, "unit": "px"}, "lineHeight": "{font.leading}"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
```

A whole composite may alias another of its type, too (`"$value":
"{body}"`). What lint checks:

- [`alias-type-mismatch`](../rules/alias-type-mismatch.md) checks each
  part's alias against the part's type: `fontSize` must name a
  `dimension`.
- Tiers apply to the composite: a semantic or component composite's
  parts read what the token may read
  ([`tier-violation`](../rules/tier-violation.md)), and a primitive
  composite's parts may alias other primitives, the scale steps it is
  made of.
- [`literal-in-semantic`](../rules/literal-in-semantic.md) applies to
  each part: a semantic typography aliases every part, or aliases a
  whole composite.

Shadow properties follow the same typed-reference rules. Each layer may
reference a color token and dimension tokens for its offsets, blur and spread.
A semantic shadow with property references must reference every such property;
`inset` remains literal metadata. References follow the effective mode, appear
in usages (for example `[0].color`), and move with `airframe rename`.

The outputs:

- **CSS** writes a custom property per part, `--body-font-family`,
  `--body-font-size`, `--body-font-weight`, `--body-letter-spacing` and
  `--body-line-height` (`--hairline-color`, `--hairline-width`,
  `--hairline-style` for a border; `--motion-fade-duration`,
  `--motion-fade-delay` and `--motion-fade-timing-function` for a
  transition), and the token's own property as the `font`, `border` or
  `transition` shorthand over them. A transition's shorthand names no
  property, so write `transition: var(--motion-fade)` for every property
  or `transition: opacity var(--motion-fade)` for one. `font` has no
  letter spacing, so set `letter-spacing: var(--body-letter-spacing)` beside
  `font: var(--body)`. A part property that another token already is
  fails the build.
- **JSON** writes the composite with every part resolved.
- **Swift** and **Kotlin** write a `Typography` value (`fontFamily`,
  `fontSize` and `letterSpacing` in points or dp, `fontWeight`,
  `lineHeight`); **XAML** writes `FontFamily`, `FontSize`, `FontWeight`,
  `CharacterSpacing` and `LineHeight` resources, the TextBlock
  properties they set. A `strokeStyle` is a string on all three.
- **Swift** and **Kotlin** write a transition as a `MotionTransition`
  value: duration and delay (a `TimeInterval` in Swift, a
  `kotlin.time.Duration` in Kotlin) and the curve (`Bezier`,
  `CubicBezierEasing`). Its `animation` (SwiftUI's
  `Animation.timingCurve(…).delay(…)`) and `spec()` (Compose's
  `tween(durationMillis, delayMillis, easing)`) are the animation to
  hand the framework. **XAML** writes `<Key>Duration` and
  `<Key>BeginTime`, TimeSpan strings (`00:00:00.12`) as WinUI's own
  animation resources are, and `<Key>KeySpline`.
- No native platform has a border type: Swift, Kotlin and XAML leave a
  border out with an
  [`emit-type-unsupported`](../rules/emit-type-unsupported.md) warning. Give the
  border an `emit` list (`hairline` above is `["css"]`) and read its
  parts' tokens on those platforms.
- Figma and Tokens Studio have no transition type, so `figma` and
  `tokens-studio` leave a transition out with the same warning.

### Springs

DTCG has no spring type, so a spring rides on a `cubicBezier` or
`transition` token as the `spring` extension key, and the token's
`$value` stays a real curve that every other tool reads:

**From `design-system/tokens/primitive.tokens.json`**

```json
    "bouncy": {"$type": "cubicBezier", "$value": [0.35, 1.4, 0, 1], "$extensions": {"com.c65llc.airframe": {"tier": "primitive", "spring": {"mass": 1, "stiffness": 300, "damping": 20}}}},
```

`mass` defaults to 1. The spring belongs to the token's `$value`: a mode
value is a plain curve. A transition whose `timingFunction` aliases a
sprung curve springs too, unless its duration resolves to zero (a
reduced-motion value), which is instant.

- **CSS** writes the curve as `linear()` stops sampled from the spring
  over its settle time, played over the transition's duration.
- **Swift** and **Kotlin** add a `MotionSpring` to the transition's
  `MotionTransition`, whose `animation` is SwiftUI's
  `interpolatingSpring(mass:stiffness:damping:)` and whose `spec()` is
  Compose's `spring(dampingRatio, stiffness)`. A spring runs until it
  settles, so it ignores the duration; Compose's spring has no delay.
- **XAML** has no spring easing: it writes the fallback curve with an
  [`emit-type-unsupported`](../rules/emit-type-unsupported.md) warning.
- [`spring-fallback-drift`](../rules/spring-fallback-drift.md) warns
  when the fallback curve strays more than 20% of the travel from the
  spring, since platforms without springs would then move differently.

### Reduced motion

Reduced motion is a mode axis, so each transition says what it does when
someone has asked for less movement. `airframe init` declares a
`motion` axis with the values `standard` (the base) and `reduced`,
bound at runtime.

On the web, `@media (prefers-reduced-motion: reduce)` selects `reduced`
unless the page sets `data-motion`. The native platforms read their own
setting (`accessibilityReduceMotion` in SwiftUI, the animator duration
scale on Android, `UISettings.AnimationsEnabled` on Windows) , and an app
selects `reduced` from it as it selects any other runtime mode. A transition's
`motion:reduced` value is usually a zero duration, or a short fade where
a change would otherwise be missed.
[`motion-reduced-missing`](../rules/motion-reduced-missing.md) warns
about a semantic or component transition that moves and has none, and
[`duration-above`](../rules/duration-above.md) about one longer than
500 ms.

### Colours

A colour is written in OKLCH or in sRGB, and either way is held in OKLCH
once read:

**From `design-system/tokens/primitive.tokens.json`**

```json
    "50": {"$value": {"colorSpace": "oklch", "components": [0.98, 0.004, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
```

- **OKLCH**: `{"colorSpace": "oklch", "components": [L, C, H]}`, with
  lightness 0 to 1, chroma 0 or more and hue in degrees, and an optional
  `alpha` from 0 to 1.
- **sRGB**: `{"colorSpace": "srgb", "components": [R, G, B]}`, each 0 to
  1 (`red.500`), or a hex alone, `{"colorSpace": "srgb", "hex":
  "#2563eb"}` (`blue.500`), as a design tool gives it. A `hex` beside
  `components` is checked against them
  ([`color-hex-mismatch`](../rules/color-hex-mismatch.md)).
- **Relative**: `from` names another colour token, and each channel is a
  number or an expression over the source's `l`, `c`, `h` and `alpha`,
  as CSS relative colour syntax writes them. `blue.300` is `blue.500`
  lighter and less chromatic; `gray.900` keeps `gray.500`'s chroma and
  hue at a lightness of its own.

[Colours: hex input and relative colours](colors.md) covers all three,
the expression syntax and what lint checks.

### Aliases and semantic tokens

An alias is a string naming another token by its path in braces,
`"{gray.50}"`. It takes that token's value in every mode, and the CSS
output writes it as a `var()`, so it follows the cascade. The semantic
tokens are roles, and each aliases a primitive (a literal there is
[`literal-in-semantic`](../rules/literal-in-semantic.md)):

**`design-system/tokens/semantic.tokens.json`**

```json
{
  "surface": {"$type": "color", "$value": "{gray.50}", "$description": "The page background.", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "ink": {"$type": "color", "$value": "{gray.900}", "$description": "Body text.", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "ink-muted": {"$type": "color", "$value": "{gray.500}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "modes": {"appearance:dark": "{gray.50}"}}}},
  "accent": {"$type": "color", "$value": "{blue.500}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "modes": {"appearance:dark": "{blue.300}"}}}},
  "accent-veil": {"$type": "color", "$value": {"colorSpace": "oklch", "from": "{accent}", "components": ["l", "c", "h"], "alpha": 0.16}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "danger": {"$type": "color", "$value": "{red.500}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "gap": {"$type": "dimension", "$value": "{space.2}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "names": {"swift": "spacing"}}}},
  "text-font": {"$type": "fontFamily", "$value": "{font.sans}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "emit": ["css"]}}},
  "legacy-ink": {"$type": "color", "$value": "{gray.900}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "retired": true}}}
}
```

`accent-veil` is a relative colour of a semantic token: the accent at 16%
opacity, in whatever the accent is in each mode.

### Mode values: inline or in a theme file

A token gives a value for a mode key in one of two places, and lint
reports the same key set in both
([`mode-override-conflict`](../rules/mode-override-conflict.md)).

**Inline**, under `modes` in the token's extension, keyed by mode key.
`ink-muted` and `accent` above do this:

**From `design-system/tokens/semantic.tokens.json`**

```json
  "accent": {"$type": "color", "$value": "{blue.500}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "modes": {"appearance:dark": "{blue.300}"}}}},
```

**In a theme file**: a token file whose root extension names one mode
key, `"mode": "appearance:dark"`. Every token in it is a value under that
key for a token declared elsewhere, so it needs no `$type` or tier:

**`design-system/themes/dark.tokens.json`**

```json
{
  "$extensions": {"com.c65llc.airframe": {"mode": "appearance:dark"}},
  "surface": {"$value": "{gray.900}"},
  "ink": {"$value": "{gray.50}"}
}
```

**Mode values alone**, inline with no `$value`, for a token declared
elsewhere: a base token the app overrides (see
[Extending a design system](extends.md)) or a token another file
declares, such as
`{"surface": {"$extensions": {"com.c65llc.airframe": {"modes": {"appearance:dark": "{gray.900}"}}}}}`.
Without a declaration elsewhere it is `schema-invalid`, and so is one in
a theme file, which gives each token's `$value` for its mode. They sit at
the declaration's path (`gray.50`, not `gray-50`, for a token declared
at `gray.50`), in a file other than the declaration's.

A theme file keeps a whole appearance or brand together; inline values
keep a token's values together. `airframe show` prints a token's value
under every key, however it was written:

```text
$ airframe show ink-muted
ink-muted
tier: semantic
component: -
type: color
description: -
values:
  default: var(--gray-500)
    chain: ink-muted → gray-500 → oklch(55% 0.01 250)
  appearance:dark: var(--gray-50)
    chain: ink-muted → gray-50 → oklch(98% 0.004 250)
```

### Density values

`density` is shorthand for the mode values of the `density` axis: a map
of density value to value, where a bare number takes the `$value`'s
unit. The button is 36px tall at the base density, `standard`, and 28px
when compact:

**`design-system/tokens/component.tokens.json`**

```json
{
  "button": {
    "bg": {"$type": "color", "$value": "{accent}", "$extensions": {"com.c65llc.airframe": {"tier": "component", "component": "button"}}},
    "ink": {"$type": "color", "$value": "{surface}", "$extensions": {"com.c65llc.airframe": {"tier": "component", "component": "button"}}},
    "h": {"$type": "dimension", "$value": {"value": 36, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {"tier": "component", "component": "button", "density": {"compact": 28}}}}
  }
}
```

A component dimension without a value for every density (the base one
is its `$value`) is [`density-missing`](../rules/density-missing.md),
unless its `densityReason` says why it is the same at every density.

```text
$ airframe show button-h
button-h
tier: component
component: button
type: dimension
description: -
values:
  default: 36px
  density:compact: 28px
```

### Per-token `emit` and `names`

A token goes to every format its platforms emit, unless its `emit` lists
the only formats it goes to: `text-font` is for the web alone
(`"emit": ["css"]`), so the Swift file has no `textFont`.

`names` gives a token its own spelling in one format, winning over
`naming`. It is one token with a platform spelling, not a second name:
`gap` is `--gap` in CSS and `spacing` in Swift.

**From `ios/Shared/Generated/DesignTokens.swift`**

```swift
    public static let spacing: CGFloat = 8.0
```

**`ios/Shared/Row.swift`**

```swift
import SwiftUI

struct Row: View {
    var body: some View {
        Text("Row").padding(DesignTokens.spacing)
    }
}
```

Only Swift reads `names` so far; for `css`, `json` and `colorsets` any
spelling but the default is `schema-invalid`.

### Retired tokens

`"retired": true` keeps a token in the outputs, so code that reads it
still compiles, but any read of it, or a direct alias to it, is
[`retired-used`](../rules/retired-used.md). `legacy-ink` above is
retired. `airframe retire <token>` sets it and lists what lint will then
report ([The reference commands](reference.md)).

### Airframe extension keys

Every key `$extensions["com.c65llc.airframe"]` takes on a token:

| Key | What it is |
|---|---|
| `tier` | The token's tier, one of `tiers` ([`token-unclassified`](../rules/token-unclassified.md) when missing). |
| `component` | For a component token, the component that owns it. |
| `shared` | A component token any component's files may read. |
| `modes` | Mode key to value. |
| `density` | Density value to value, shorthand for `modes` on the `density` axis. |
| `densityReason` | Why a component dimension is the same at every density (`chrome` is its older name). |
| `emit` | The only formats the token goes to. |
| `names` | Format to the token's spelling there. |
| `retired` | `true`: emitted, but no longer read. |
| `exempt` | Rule ID to the reason the token is exempt from it; the reason is required ([`exemption-without-reason`](../rules/exemption-without-reason.md)). |
| `xaml` | `thickness` or `cornerRadius`: the XAML type of a dimension ([Windows](windows.md#thickness-and-cornerradius)). |
| `spring` | `{mass?, stiffness, damping}` on a `cubicBezier` or `transition`: the spring its curve stands for, with `$value` as the fallback ([Springs](#springs)). |
| `overridable` | In a base project, lets an app that extends it restate the token ([Extending a base project](extends.md#overriding-a-base-token)). |
| `widget` | The widget whose token picks the token was declared for, by `airframe widget declare` ([Widgets](widgets.md)). |

At a token file's root, the extension takes `mode` (a theme file, above)
and `widget`.

### Scalar calculations

A `number`, `dimension` or `duration` token can calculate from another token
of the same type with an Airframe recipe (this is not DTCG syntax):

`{"$type":"dimension","$value":{"from":"{space.unit}","expression":"value * 2"}}`

`value` is the source in the effective mode. Use arithmetic operators,
parentheses, unary signs, `min`, `max`, `clamp` and `calc`. Dimensions and
durations retain their unit; coefficients are unitless. Addition and function
arguments need matching units, with unitless zero allowed. Invalid unit powers,
division by zero and nonfinite intermediates fail validation. Expressions are
limited to 1024 characters, 64 nested parentheses and 4096 reachable mode
contexts. Composite properties can alias a calculated token.

Source inspection and editing preserve the recipe. Outputs contain resolved
literals for each mode; the source stays an alias edge for rename and usages.
Tier rules remain in force: semantic recipes should reference primitives.

## Component files

Each `<content>/components/<id>.yaml` is one component of the inventory:
what it is, the ruling it answers to, the component tokens it owns and
the files that may read them, and where each platform builds it.

**`design-system/components/button.yaml`**

```yaml
id: button
noun: Button
description: The primary action of a form or a dialog.
ruling: ["@ruling:button", "@ruling:focus-ring"]
tokens: [button-bg, button-ink, button-h]
variants:
  - id: primary
    description: Filled with the accent.
    tokens: [button-bg, button-ink]
owners: [web/src/button/**, ios/Shared/Button/**]
implementations:
  web: web/src/button/button.css
  apple: ios/Shared/Button/Button.swift
```

| Key | What it is |
|---|---|
| `id` | The file's name without `.yaml`. Required. |
| `noun` | Its name in prose. |
| `description` | What it is and when to use it, for `show`, `find` and the apps. |
| `figma` | Optional HTTPS Figma component or component-set URL containing its `node-id`. `show` prints the link. An extending app may inherit it, replace it, or clear it with `null`. |
| `storybook` | Optional local Storybook mapping (`framework`, `component`, `stories`). The framework is `react`, `web-components`, `vue3` or `svelte`. The component names the exported symbol (or registered custom-element tag) and stories is a repository-relative CSF path. Each extending app supplies its own mapping for its own implementation. |
| `ruling` | The Gantry ruling it answers to, `"@ruling:<id>"`, or a list when more than one governs it ([`component-unruled`](../rules/component-unruled.md)). |
| `tokens` | The component tokens it owns. |
| `contract` | Optional typed runtime `properties`, named state presets and event payload references; see [runtime contracts](components.md#runtime-contracts). |
| `variants` | Its named forms, each an `id` (kebab-case), a `description` and the owned `tokens` it reads. |
| `owners` | Globs of the files that may read the owned tokens ([`token-owner-violation`](../rules/token-owner-violation.md)). Required unless `shared: true`. |
| `shared` | `true`: any file may read its tokens. |
| `hostedBy` | The component it lives inside, or `null`. |
| `implementations` | Platform to the file that builds it there, or `"n/a: <reason>"`; every platform with `consumers` needs one ([`component-incomplete`](../rules/component-incomplete.md)). |

`airframe show <component>` prints the inventory entry with what lint
found:

```text
$ airframe show button
button
noun: Button
description: The primary action of a form or a dialog.
ruling: @ruling:button (not checked: no gantry.yaml), @ruling:focus-ring (not checked: no gantry.yaml)
shared: false
hostedBy: -
hosts: -
tokens:
  button-bg: component
  button-h: component
  button-ink: component
variants:
  primary: Filled with the accent.
    tokens: button-bg, button-ink
owners:
  ios/Shared/Button/**
  web/src/button/**
implementations:
  apple: ios/Shared/Button/Button.swift
  web: web/src/button/button.css
consumers:
  apple:
    ios/Shared/Button/Button.swift: 2 references
  web:
    web/src/button/button.css: 3 references
```

[Components and retired treatments](components.md) covers rulings and
Gantry, `n/a`, `hostedBy` and the rules.

## `invariants.yaml`

`<content>/invariants.yaml` is a list of the rules your design holds in
every mode, each an `id`, a `kind` and that kind's fields. Lint checks
each in every context it applies to, the base one included.

**`design-system/invariants.yaml`**

```yaml
- id: body-text
  kind: contrast
  fg: ink
  bg: surface
  min: 4.5
  forEach: [appearance]
- id: selected-row-text
  kind: contrast
  fg: ink
  bg: [surface, accent-veil]
  min: 4.5
  forEach: [appearance]
- id: button-label
  kind: contrast
  fg: button-ink
  bg: button-bg
  min: 4.5
  forEach: [appearance]
- id: accent-hue
  kind: same-hue-across-appearances
  tokens: [accent]
- id: danger-hue
  kind: hue-reserved
  hue: 29
  tolerance: 8
  only: [danger, red-*]
- id: neutral-gray
  kind: max-chroma
  match: "gray-*"
  max: 0.02
- id: touch-target
  kind: min-dimension
  match: "button-h"
  min: 28
  densities: all
```

| `kind` | Fields | Fails as |
|---|---|---|
| `contrast` | `fg`, `bg`, `min` (WCAG 2 ratio), `forEach` (the axes to check every value of) | [`contrast-below`](../rules/contrast-below.md) |
| `same-hue-across-appearances` | `tokens`, `forEach` | [`accent-flip`](../rules/accent-flip.md) |
| `hue-reserved` | `hue`, `tolerance` (degrees), `only` (the token globs that may have it) | [`hue-reserved`](../rules/hue-reserved.md) |
| `max-chroma` | `match` and/or `only` (token globs), `max` (OKLCH chroma; 0 is no hue) | [`chroma-above`](../rules/chroma-above.md) |
| `min-dimension` | `match` (a token glob), `min`, `densities` (`all`, the default, or the density values it holds in, such as `[touch]`: a compact desktop control may then be smaller) | [`dimension-below`](../rules/dimension-below.md) |

**A stacked background.** `bg` may list layers, bottom first, each
composited over the one below in sRGB; the bottom one must be opaque.
`selected-row-text` checks body text on a selected row: the translucent
`accent-veil` over `surface`. `airframe contrast` prints every pair, and
for a stack the colour it composites to:

```text
$ airframe contrast
body-text: ink on surface (min 4.5:1)
  appearance:light  17.09:1  pass
  appearance:dark   17.09:1  pass

selected-row-text: ink on accent-veil over surface (min 4.5:1)
  appearance:light  13.72:1  pass  on #d5e1f8
  appearance:dark   12.85:1  pass  on #242e3f

button-label: button-ink on button-bg (min 4.5:1)
  appearance:light  4.88:1  pass
  appearance:dark   7.95:1  pass

6 cells, 0 failing
```

A selector that picks no token is `schema-invalid`, so an invariant
cannot pass by checking nothing.

## `retired.yaml`

`<content>/retired.yaml` holds treatments that have no token to retire,
by their spellings on each platform: RE2 patterns matched one line at a
time in that platform's consumer files, each a
[`retired-used`](../rules/retired-used.md) finding unless the line
carries the treatment's `marker` and a reason.

**`design-system/retired.yaml`**

```yaml
- id: hairline-underline
  ruling: "@ruling:link-style"
  spellings:
    css: ["border-bottom: 1px solid var\\(--accent"]
  marker: audited-underline
```

The `spellings` keys are consumer adapters: `css`, `swift`, `kotlin`,
`xaml` and `cs`. See [Components and retired
treatments](components.md#8-retired-treatments-retiredyaml).

## Consumer files

The consumers are the app's own files, under each platform's `consumers`
globs; lint reads every token reference in them. The stylesheet reads
semantic tokens, and the button's own stylesheet, one of its `owners`,
reads its component tokens:

**`web/src/app.css`**

```css
.app {
  background: var(--surface);
  color: var(--ink);
  font-family: var(--text-font);
  gap: var(--gap);
}
```

**`web/src/button/button.css`**

```css
.button {
  background: var(--button-bg);
  color: var(--button-ink);
  min-height: var(--button-h);
}
```

[Consumers](consumers.md) covers what each adapter matches, wrappers,
owners and exemptions.

## Generated outputs

`airframe build` writes every platform's outputs where `out` says, each
opening with a do-not-edit line. Commit them: lint reports an output
that no longer matches its sources
([`emitted-stale`](../rules/emitted-stale.md)), and `airframe build
--check` exits non-zero without writing. The web platform's CSS:

**Written: `web/src/generated/tokens.css`**

```css
/* GENERATED by airframe from design-system/ — do not edit. Regenerate with `airframe build`. */

:root {
  color-scheme: light;
  --accent: var(--blue-500);
  --accent-veil: oklch(54.615% 0.2152 262.8809 / 0.16);
  --blue-300: oklch(74.615% 0.1291 262.8809);
  --blue-500: oklch(54.615% 0.2152 262.8809);
  --body-font-family: var(--font-sans);
  --body-font-size: 1rem;
  --body-font-weight: 400;
  --body-letter-spacing: 0px;
  --body-line-height: var(--font-leading);
  --body: var(--body-font-weight) var(--body-font-size)/var(--body-line-height) var(--body-font-family);
  --button-bg: var(--accent);
  --button-h: 36px;
  --button-ink: var(--surface);
  --danger: var(--red-500);
  --font-leading: 1.5;
  --font-sans: "Inter", system-ui;
  --font-strong: 600;
  --gap: var(--space-2);
  --gray-50: oklch(98% 0.004 250);
  --gray-500: oklch(55% 0.01 250);
  --gray-900: oklch(20% 0.01 250);
  --hairline-color: var(--gray-500);
  --hairline-width: 1px;
  --hairline-style: solid;
  --hairline: var(--hairline-width) var(--hairline-style) var(--hairline-color);
  --ink: var(--gray-900);
  --ink-muted: var(--gray-500);
  --legacy-ink: var(--gray-900);
  --lift: 0 1px 3px 0 oklch(0% 0 0 / 0.2);
  --motion-bouncy: linear(0, 0.007 0.98%, 0.0304 2.1%, 0.0729 3.37%, 0.1289 4.63%, 0.2514 6.87%, 0.6691 13.74%, 0.7794 15.85%, 0.8739 17.95%, 0.9512 20.06%, 1.0114 22.16%, 1.0577 24.4%, 1.0876 26.65%, 1.1066 29.73%, 1.1049 33.38%, 1.0165 48.53%, 0.9909 57.5%, 1);
  --motion-ease: cubic-bezier(0.2, 0, 0, 1);
  --motion-fade-duration: var(--motion-quick);
  --motion-fade-delay: 0ms;
  --motion-fade-timing-function: var(--motion-ease);
  --motion-fade: var(--motion-fade-duration) var(--motion-fade-timing-function) var(--motion-fade-delay);
  --motion-quick: 120ms;
  --red-500: oklch(57.5288% 0.2087 29.4866);
  --space-1: 4px;
  --space-2: 8px;
  --space-3: 0.75rem;
  --surface: var(--gray-50);
  --text-font: var(--font-sans);
}

:root[data-theme='dark'] {
  color-scheme: dark;
  --accent: var(--blue-300);
  --accent-veil: oklch(74.615% 0.1291 262.8809 / 0.16);
  --ink: var(--gray-50);
  --ink-muted: var(--gray-50);
  --surface: var(--gray-900);
}

:root[data-density='compact'] {
  --button-h: 28px;
}
```

The base values are the `:root` block; each mode key that sets anything
has a block of its own, spelt as `modes.<axis>.web` says. Aliases stay
`var()`s, and a relative colour is written as the colour it resolves to
in each mode. The Apple platform writes `DesignTokens.swift` and one
colorset per colour in the asset catalog; the platform guides show each
format: [Apple](apple.md), [Android](android.md),
[Windows](windows.md).

### The lock file

A project that `extends` a base also gets `airframe.lock.json` at its
root, which `build` writes and lint keeps current: the base's pin and the
name, type and tier of every base token, with no values, for tools that
read Airframe's files but cannot see the base. A project with no
`extends`, like this one, has none. Its shape is in
[Extending a base project](extends.md#what-build-writes-the-lock-file).
