---
severity: error
since: v0.1.0
---

# alias-type-mismatch

A token aliases a token of a different `$type`, a composite's part aliases a token that is not the part's type (a `typography`'s `fontSize` must name a `dimension`), or a relative colour derives (`"from"`) from a token that is not a colour.

## Why

A dimension that aliases a colour has no meaningful value, and each emitter would fail in its own way. The finding names both types and where the aliased token is declared.

## Fix

Alias a token of the same type, or correct the `$type` of one of the two tokens.

## Example

```json
{
  "ink": { "$type": "color", "$value": { "colorSpace": "oklch", "components": [0.2, 0.01, 250] } },
  "gap": { "$type": "dimension", "$value": "{ink}" }
}
```

A part is checked against the part's type:

```jsonc
"edge": {
  "$type": "border",
  "$value": {
    "color": "{ink}",
    "width": "{ink}",   // alias-type-mismatch: width is a dimension, ink a color
    "style": "solid"
  }
}
```
