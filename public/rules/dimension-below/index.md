---
title: "dimension-below"
description: "A dimension that a min-dimension invariant matches resolves below its minimum in some context. The contexts include the base one, the render with no attribute set, where the token is its $value. An invariant with densities (a list of the density axis's values, or one value) is checked only in those densities' contexts; all, or no densities, is every context. A listed value the density axis does not have is reported here too."
---

# dimension-below

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A dimension that a `min-dimension` invariant matches resolves below its minimum in some context. The contexts include the base one, the render with no attribute set, where the token is its `$value`. An invariant with `densities` (a list of the `density` axis's values, or one value) is checked only in those densities' contexts; `all`, or no `densities`, is every context. A listed value the `density` axis does not have is reported here too.

## Why

Touch targets have a floor that every density must respect. Here the floor is declared data, not a hard-coded check. The finding names the invariant, the token, the context and the measured size.

A finding from a base's invariants (a project that `extends` a base reads the base's `invariants.yaml` too) is always an error: `lint.rules` in the app's `airframe.yaml` cannot lower it or turn it off. See [Extending a base project](/guides/extends/#the-bases-invariants-hold). An app may exempt its own tokens from a base's `min-dimension` invariant, each with a reason, in [`extends.exempt`](/guides/extends/#the-apps-own-tokens-under-the-bases-rules).

## Fix

Raise the token's value (or its compact density value) to at least the minimum. If the token is not a target, rename it so the invariant's `match` pattern no longer covers it. A `match` that selects no dimension token is reported as `schema-invalid`.

## Example

```yaml
- id: touch-floor
  kind: min-dimension
  match: "*-target*"
  min: 44
  densities: all
```

A floor that only touch layouts must keep, so a compact desktop control may be smaller:

```yaml
- id: touch-floor
  kind: min-dimension
  match: "*-target"
  min: 44
  densities: [touch]
```
