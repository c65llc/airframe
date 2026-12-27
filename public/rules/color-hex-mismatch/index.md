---
title: "color-hex-mismatch"
description: "A colour's hex fallback does not say the colour its components give, rounded to 8 bits per channel."
---

# color-hex-mismatch

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.21.0">Default severity: <strong>warn</strong> · since v0.21.0</p>

A colour's `hex` fallback does not say the colour its components give, rounded to 8 bits per channel.

## Why

A DTCG colour may carry a `hex` beside its `colorSpace` and `components`, for tools that read no colour space. Airframe never reads it: the colour is always the components'. So when someone edits the components and not the hex, nothing breaks in the outputs, but every reader that trusts the hex (a design tool, a diff, a person skimming the file) sees a colour Airframe never writes.

The hex is compared with the components each channel rounded to 8 bits: an `srgb` colour's components as written, an `oklch` colour's in sRGB, gamut-mapped by CSS Color 4 as every sRGB output maps it (the hex `airframe show` and `airframe diff` print). Alpha is compared only when the hex has one (`#rrggbbaa`); a six-digit hex says nothing about alpha. An `srgb` colour given by its hex alone has nothing to disagree with, unless it also gives an `alpha` that its eight-digit hex contradicts. The hex of a shadow layer's colour is checked too.

## Fix

Correct the hex to the one the finding gives, or remove it: Airframe needs only the components. To keep a pasted hex as the source of truth instead, write the colour as `{"colorSpace": "srgb", "hex": "#3366ff"}` with no components. See [Colours](/guides/colors/#srgb-and-hex-input).

## Example

```json
{
  "brand": {
    "$type": "color",
    "$value": {"colorSpace": "srgb", "components": [0.2, 0.4, 1], "hex": "#3366fe"}
  }
}
```

The components give `#3366ff`, so the hex has drifted by one step of blue.
