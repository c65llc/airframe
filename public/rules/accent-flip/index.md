---
title: "accent-flip"
description: "A token's hue moves more than 1° between appearances, which a same-hue-across-appearances invariant forbids."
---

# accent-flip

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A token's hue moves more than 1° between appearances, which a `same-hue-across-appearances` invariant forbids.

The rule compares the values of the axis named `appearance`, so it needs one with at least two values loaded; an invariant of this kind in a config without it is `schema-invalid`.

## Why

An accent is one hue in every theme; only lightness and chroma move. Without this check an accent ramp can drift between light and dark, because nothing asserts that both themes are one accent. The finding names the invariant, the token, both appearances and the hue distance.

A finding from a base's invariants (a project that `extends` a base reads the base's `invariants.yaml` too) is always an error: `lint.rules` in the app's `airframe.yaml` cannot lower it or turn it off. See [Extending a base project](/guides/extends/#the-bases-invariants-hold).

## Fix

Give the dark value the light value's hue, and adjust only L and C. If the token really should change hue, take it out of the invariant's `tokens` list.

## Example

```yaml
# invariants.yaml
- id: accent-hue-stable
  kind: same-hue-across-appearances
  tokens: [accent, accent-ink]

# accent: hue 75 in light, 200 in dark -> accent-flip
```
