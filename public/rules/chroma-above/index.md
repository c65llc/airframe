---
title: "chroma-above"
description: "A colour that a max-chroma invariant selects resolves above its maximum OKLCH chroma in some context, the base one included."
---

# chroma-above

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.17.0">Default severity: <strong>error</strong> · since v0.17.0</p>

A colour that a `max-chroma` invariant selects resolves above its maximum OKLCH chroma in some context, the base one included.

## Why

Some colours must stay neutral in every appearance and accent: window chrome, dividers, disabled states. `max-chroma` states that as data. Chroma is OKLCH's `C`: `max: 0` means no hue, a small value such as `0.02` allows a faint tint. The invariant selects colour tokens with `match` (one glob) and `only` (a list of globs), over token names; it needs one of them and a `max` of 0 or more. A selector that picks no token is `schema-invalid`. A base's invariant is always an error (see [Extending a base project](/guides/extends/#the-bases-invariants-hold)).

## Fix

Lower the token's chroma, or that of the primitive it aliases, in the context the finding names. If the token is not meant to be neutral, rename it out of the selector.

## Example

```yaml
- id: chrome-neutral
  kind: max-chroma
  match: "chrome-*"
  only: [divider]
  max: 0
```
