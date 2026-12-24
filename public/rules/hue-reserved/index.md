---
title: "hue-reserved"
description: "A colour within a reserved hue's tolerance belongs to a token the invariant does not allow."
---

# hue-reserved

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A colour within a reserved hue's tolerance belongs to a token the invariant does not allow.

## Why

Some hues carry meaning, such as danger red. If a brand or accent colour lands within a few degrees of it, it reads as an error. Here the reserved hue is declared data, not a hard-coded check.

A token that aliases an allowed token is allowed: when, in the context checked, it reaches through its aliases a token whose name matches `only`, it has that token's colour. With `only: [status-error]`, `color-error: {status-error}` passes.

A finding from a base's invariants (a project that `extends` a base reads the base's `invariants.yaml` too) is always an error: `lint.rules` in the app's `airframe.yaml` cannot lower it or turn it off. See [Extending a base project](/guides/extends/#the-bases-invariants-hold). An app may exempt its own tokens from a base's `hue-reserved` invariant, each with a reason, in [`extends.exempt`](/guides/extends/#the-apps-own-tokens-under-the-bases-rules).

## Fix

Move the colour's hue outside the tolerance, or, if the token really does mean what the hue means, add it to the invariant's `only` list or alias a token the list allows. `only` globs that select no colour token are reported as `schema-invalid`.

## Example

```yaml
- id: danger-hue-reserved
  kind: hue-reserved
  hue: 25
  tolerance: 8
  only: ["danger", "danger-*"]
```
