---
title: "transition-unknown"
description: "A component contract transition refers to an undeclared state or a token that is not a component-owned transition."
---

# transition-unknown

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.28.0">Default severity: <strong>error</strong> · since v0.28.0</p>

A component contract transition refers to an undeclared state or a token that is not a component-owned transition.

## Why

Contract changes must agree with the runtime state presets and the
component's declared token ownership. The native helpers need a valid
MotionTransition in the caller's current token context. A missing or
inappropriate reference makes that behavior undefined.

## Fix

Use declared state names or the wildcard `*` in a canonical `from -> to`
key. Cite an existing `transition` token listed in this component's token
inventory and owned by it. The rule is a load-time correctness error.

## Example

```yaml
id: disclosure
shared: true
tokens: [disclosure-open, disclosure-close]
contract:
  properties:
    open: {type: boolean, default: false}
  states:
    expanded: {open: true}
  transitions:
    "* -> expanded": "@token:disclosure-open"
    "expanded -> *": "@token:disclosure-close"
```
