---
title: "type-unsupported"
description: "A token's $type is not one Airframe supports."
---

# type-unsupported

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A token's `$type` is not one Airframe supports.

## Why

Every emitter must be able to write every token, so Airframe accepts only the DTCG types it can emit on every platform: color, cubicBezier, dimension, duration, fontFamily, fontWeight, number and shadow. A token of another type is left out, never half-emitted.

## Fix

Use a supported type, or keep the value outside the token files until Airframe supports it.

## Example

```jsonc
{
  "fade": { "$type": "gradient", "$value": [] }   // type-unsupported
}
```
