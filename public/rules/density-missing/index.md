---
title: "density-missing"
description: "A component dimension lacks a value for every density and gives no densityReason."
---

# density-missing

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A component dimension lacks a value for every density and gives no `densityReason`.

## Why

A component box that is sized for one density is wrong in the others, usually cramped on touch. So a tier-3 dimension says what it is at every density, or says why it doesn't vary.

A component dimension whose value is an alias needs no table of its own for a density its target already gives a value for: an alias to a semantic `row-h` that sets every density follows it. The target may be further down an alias chain, and a target with a `densityReason` covers every density. An alias to a token that is the same at every density still needs a table or a reason.

## Fix

Add a `density` value for every value of the density axis, alias a token that has one for every density, or set `densityReason` to the reason the size is fixed, such as a title bar the operating system draws. `chrome` is the field's older name and is still read; a token may give one or the other, not both.

## Example

```json
"tabstrip-h": {
  "$type": "dimension",
  "$value": { "value": 36, "unit": "px" },
  "$extensions": { "com.c65llc.airframe": { "tier": "component", "component": "tabstrip",
    "density": { "compact": 32, "standard": 36, "relaxed": 40 } } }
}
```

A size that is the same at every density says why:

```json
"titlebar-h": {
  "$type": "dimension",
  "$value": { "value": 28, "unit": "px" },
  "$extensions": { "com.c65llc.airframe": { "tier": "component", "component": "titlebar",
    "densityReason": "the window title bar is drawn by the OS at a fixed height" } }
}
```
