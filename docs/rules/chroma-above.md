---
severity: error
since: v0.17.0
---

# chroma-above

A colour that a `max-chroma` invariant selects resolves above its maximum OKLCH chroma in some context. The contexts include the base one, the render with no attribute set, where the token is its `$value`.

## Why

Some colours must carry no hue, or very little: window chrome, dividers and disabled states that read as neutral in every appearance and accent. A `max-chroma` invariant states that directly, as data, instead of relying on each colour being written grey. Chroma is OKLCH's `C`, so `max: 0` means achromatic and a small value such as `0.02` allows a faint tint. The finding names the invariant, the token, the context and the measured chroma.

The invariant selects colour tokens by name: `match`, one glob, and `only`, a list of globs, as `min-dimension` and `hue-reserved` select (`path.Match` over token names); a token either picks is checked. It needs at least one of them and a `max` of 0 or more. A selector that picks no colour token is reported as `schema-invalid`.

A finding from a base's invariants (a project that `extends` a base reads the base's `invariants.yaml` too) is always an error: `lint.rules` in the app's `airframe.yaml` cannot lower it or turn it off. See [Extending a base project](../guides/extends.md#the-bases-invariants-hold).

## Fix

Lower the token's chroma (or that of the primitive it aliases) in the context the finding names, or alias a neutral primitive. If the token is not meant to be neutral, rename it so the invariant's selectors no longer cover it.

## Example

```yaml
- id: chrome-neutral
  kind: max-chroma
  match: "chrome-*"
  only: [divider, "titlebar-*"]
  max: 0
```
