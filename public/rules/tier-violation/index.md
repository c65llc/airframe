---
title: "tier-violation"
description: "A token aliases, or derives a colour from, a token its tier may not read. A composite's part aliases (typography, border) are read with the composite's tier."
---

# tier-violation

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A token aliases, or derives a colour from, a token its tier may not read. A composite's part aliases (`typography`, `border`) are read with the composite's tier.

## Why

Tiers keep one component's measurement from becoming a de facto foundation: primitives hold values, semantic tokens name roles, and component tokens size one component's box. So a primitive aliases nothing, a semantic token never reads a component token, and a component token reads semantic tokens, never primitives or another component's unshared tokens.

A derived colour (a relative colour, `"from"`; see [Relative colours](/guides/colors/)) reads its source as an alias does, with one difference: a primitive may derive from another primitive, since the result is a new colour and a palette's steps are built from its seed. A primitive that derives from a semantic or component token is still a violation, and the other tiers read sources as they read alias targets.

A composite's parts read with the composite's own tier, with the same exception for primitives: a primitive typography or border may build its parts from other primitives (the scale steps it is made of), but not from a semantic or component token.

## Fix

Alias a token from a tier this one may read, adding a semantic role if none fits. If two components need the same size, mark the component token `shared: true` or promote it to a semantic token.

## Example

```jsonc
"tabstrip-h": {
  "$type": "dimension",
  "$value": "{space.9}",   // tier-violation: a component reads a primitive
  "$extensions": { "com.c65llc.airframe": { "tier": "component", "component": "tabstrip" } }
}
```

A component composite's parts read semantic tokens, as any component token does:

```jsonc
"card-edge": { "$type": "border", "$value": {
  "color": "{border-subtle}", "style": "{stroke.solid}",   // tier-violation: a primitive
  "width": "{stroke.thin}" } }                             // tier-violation, likewise
```
