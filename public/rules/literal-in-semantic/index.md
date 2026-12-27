---
title: "literal-in-semantic"
description: "A semantic token, or one of its mode values, is a literal instead of an alias to a primitive. A composite (typography, border) is checked part by part: each part that is a literal is a finding."
---

# literal-in-semantic

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A semantic token, or one of its mode values, is a literal instead of an alias to a primitive. A composite (`typography`, `border`) is checked part by part: each part that is a literal is a finding.

## Why

Tier 2 names roles and tier 1 holds values. A literal in a semantic token is a second source for a value, and two sources drift apart.

## Fix

Alias a primitive. If no primitive has the value, add one to the primitive tier and alias it. For a composite, alias each part, or alias a whole primitive composite.

## Example

```json
"ink": {
  "$type": "color",
  "$value": "{gray.900}",
  "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } }
}
```

A semantic typography aliases each part:

```jsonc
"text-body": { "$type": "typography", "$value": {
  "fontFamily": "{font.sans}", "fontWeight": "{font.weight.regular}",
  "fontSize": { "value": 1, "unit": "rem" },   // literal-in-semantic
  "letterSpacing": "{font.tracking.none}", "lineHeight": "{font.leading.body}" } }
```
