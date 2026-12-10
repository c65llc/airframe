# Relative colours: building a palette

A palette is mostly arithmetic. A ramp is one hue at a row of
lightnesses; a hover state is the accent a little darker; a selected row
is the accent at a sixth of its opacity. Written as literals, every one
of those colours is a number someone has to keep in step by hand, and
the first time the brand hue moves they drift apart.

A relative colour writes the arithmetic down instead. It names a source
colour token and says how each OKLCH channel follows from the source's,
the way CSS relative colour syntax does
(`oklch(from var(--accent) calc(l - 0.06) c h)`). Airframe resolves it
like an alias, in every mode, and writes the result to every platform as
a plain colour, so nothing that reads the outputs needs to know.

## The syntax

A relative colour is a colour token's `$value` (or a mode value) with
`from`:

```jsonc
{
  "colorSpace": "oklch",
  "from": "{accent}",                         // the source: any colour token
  "components": ["l - 0.06", "c * 1.1", "h"], // L, C, H
  "alpha": "alpha * 0.5"                      // optional; omitted keeps the source's
}
```

- **`from`** names the source as an alias does, `"{group.token}"`. The
  source may be a literal, an alias, or a relative colour itself.
- **`components`** are lightness (0 to 1), chroma and hue (degrees), and
  **`alpha`** is 0 to 1. Each is a number, which sets the channel, or an
  expression string over the source's channels `l`, `c`, `h` and
  `alpha`: numbers, `+ - * /`, unary minus, parentheses, and `min(a, b,
  …)`, `max(a, b, …)`, `clamp(lo, x, hi)` and `calc(x)`. `"c"` keeps the
  source's chroma; `0.98` sets the lightness whatever the source's is.
- `colorSpace` is `"oklch"`, as for every Airframe colour, and `hex` is
  not allowed: the colour depends on its source.

The result is clamped as CSS clamps it: lightness and alpha to 0 to 1,
chroma to 0 or more, and the hue wraps into 0 to 360 (`h + 180` is the
complement). Channels are rounded to six decimal places, finer than any
output writes.

## A neutral ramp from one seed

The ramp's 500 is the only literal; every other step sets its own
lightness and scales the seed's chroma, and keeps its hue. A cooler or
warmer grey is then one edit, to `neutral.500`. A primitive may derive
from another primitive, unlike an alias (see
[`tier-violation`](../rules/tier-violation.md)): the result is a new
colour, not a second name for one.

The examples here are one small web project:

```yaml
# airframe.yaml
version: 1
content: design-system
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
platforms:
  web: {emit: css}
```

Its tokens are written one per line so they fit here; `airframe fmt`
would spread them out.

**`design-system/tokens/primitive.tokens.json`**

```json
{
  "neutral": {
    "$type": "color",
    "500": {"$value": {"colorSpace": "oklch", "components": [0.55, 0.012, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "50": {"$value": {"colorSpace": "oklch", "from": "{neutral.500}", "components": [0.98, "c * 0.3", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "200": {"$value": {"colorSpace": "oklch", "from": "{neutral.500}", "components": [0.9, "c * 0.6", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "700": {"$value": {"colorSpace": "oklch", "from": "{neutral.500}", "components": ["l - 0.17", "c", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "900": {"$value": {"colorSpace": "oklch", "from": "{neutral.500}", "components": [0.2, "c", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "blue": {
    "$type": "color",
    "500": {"$value": {"colorSpace": "oklch", "components": [0.55, 0.15, 255]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "300": {"$value": {"colorSpace": "oklch", "from": "{blue.500}", "components": ["l + 0.17", "c * 0.8", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  }
}
```

## An accent and its states

The semantic tokens alias the ramps, and the accent's states derive from
the accent. `accent-hover` is darker on the light surface and lighter on
the dark one, so it gives its dark derivation as a mode value;
`accent-pressed` derives from the hover, and `accent-veil` is the accent
at 16% opacity:

**`design-system/tokens/semantic.tokens.json`**

```json
{
  "surface": {"$type": "color", "$value": "{neutral.50}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "modes": {"appearance:dark": "{neutral.900}"}}}},
  "ink": {"$type": "color", "$value": "{neutral.900}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "modes": {"appearance:dark": "{neutral.50}"}}}},
  "accent": {"$type": "color", "$value": "{blue.500}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "modes": {"appearance:dark": "{blue.300}"}}}},
  "accent-hover": {"$type": "color", "$value": {"colorSpace": "oklch", "from": "{accent}", "components": ["l - 0.06", "c", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "modes": {"appearance:dark": {"colorSpace": "oklch", "from": "{accent}", "components": ["l + 0.06", "c", "h"]}}}}},
  "accent-pressed": {"$type": "color", "$value": {"colorSpace": "oklch", "from": "{accent-hover}", "components": ["l - 0.04", "c * 1.1", "h"]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "accent-veil": {"$type": "color", "$value": {"colorSpace": "oklch", "from": "{accent}", "components": ["l", "c", "h"], "alpha": 0.16}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}
}
```

And one invariant, which checks the resolved colours, derived or not:

```yaml
# design-system/invariants.yaml
- id: body-text
  kind: contrast
  fg: ink
  bg: surface
  min: 7
  forEach: [appearance]
```

## How it follows dark mode

A relative colour resolves its source in the same context first, then
applies its channels. `accent` is `blue.300` in dark, so `accent-pressed`
and `accent-veil` have dark values of their own without a mode value:
they follow their source. `accent-hover` has one only because its
arithmetic, not just its source, differs in dark.

`airframe show` prints a token's values as written, in CSS relative
colour syntax, with the chain to the literal and what it resolves to:

```text
$ airframe show accent-hover
accent-hover
tier: semantic
component: -
type: color
description: -
values:
  default: oklch(from var(--accent) calc(l - 0.06) c h)
    chain: accent-hover → accent → blue-500 → oklch(49% 0.15 255)
  appearance:dark: oklch(from var(--accent) calc(l + 0.06) c h)
    chain: accent-hover → accent → blue-300 → blue-500 → oklch(78% 0.12 255)
```

`airframe build` writes each relative colour as the colour it resolves
to, again in every mode its sources vary by. An alias is still written
as `var()`, so it cascades; a derived colour is a literal in each block:

```css
/* design-system/generated/css/tokens.css */
/* GENERATED by airframe from design-system/ — do not edit. Regenerate with `airframe build`. */

:root {
  --accent: var(--blue-500);
  --accent-hover: oklch(49% 0.15 255);
  --accent-pressed: oklch(45% 0.165 255);
  --accent-veil: oklch(55% 0.15 255 / 0.16);
  --blue-300: oklch(72% 0.12 255);
  --blue-500: oklch(55% 0.15 255);
  --ink: var(--neutral-900);
  --neutral-200: oklch(90% 0.0072 250);
  --neutral-50: oklch(98% 0.0036 250);
  --neutral-500: oklch(55% 0.012 250);
  --neutral-700: oklch(38% 0.012 250);
  --neutral-900: oklch(20% 0.012 250);
  --surface: var(--neutral-50);
}

:root[data-theme='dark'] {
  --accent: var(--blue-300);
  --accent-hover: oklch(78% 0.12 255);
  --accent-pressed: oklch(74% 0.132 255);
  --accent-veil: oklch(72% 0.12 255 / 0.16);
  --ink: var(--neutral-50);
  --surface: var(--neutral-900);
}
```

The other platforms read the same resolved colours: a Swift or Kotlin
member, a colorset's light and dark appearances and a XAML brush per
theme, each a plain colour. The JSON contract (`emit: [json]`) writes the
resolved values too, and under `derived` the token's own `$value` as
written, so a reader can see how it was made.

The same holds for any axis, not only appearance: a source that differs
by `density`, an accent group or an app gives a derived colour per value
of that axis.

## What lint checks

A relative colour is checked as an alias is, under the same rule IDs:

- **[`schema-invalid`](../rules/schema-invalid.md)**: the object's shape
  (`colorSpace`, three components, no `hex`) and each expression's
  syntax, with the column of the first mistake: `expression "c ** 0.2":
  unexpected "*" at column 4`. A relative colour is a token's own value
  (or mode value), never part of a shadow.
- **[`alias-unresolved`](../rules/alias-unresolved.md)**: `from` names no
  token (`token "x" derives from "y", which is not defined`).
- **[`alias-type-mismatch`](../rules/alias-type-mismatch.md)**: `from`
  names a token that is not a colour.
- **[`alias-cycle`](../rules/alias-cycle.md)**: a chain of aliases and
  `from`s that leads back to itself, in any context.
- **[`tier-violation`](../rules/tier-violation.md)**: the source is one
  the token's tier may not read, as for an alias, except that a
  primitive may derive from a primitive.

The invariants (`contrast`, `max-chroma`, `hue-reserved` and
`same-hue-across-appearances`) see the resolved colour in every context,
as they see an alias's.

## Limits

- Only OKLCH: the channels are OKLCH's, whatever the source was written
  as, and there is no `from` for other colour spaces.
- `airframe import css` does not read CSS relative colour syntax; an
  imported `oklch(from …)` is reported as `import-unsupported-value`.
- The web app's and the desktop app's token editor show a relative
  colour's value as written and what it resolves to; its colour picker
  starts from the resolved colour, and using the picker replaces the
  relative colour with a literal.
