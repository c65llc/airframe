---
title: "override-undeclared"
description: "An app token file restates an overridable base token that the app does not list under extends.overrides."
---

# override-undeclared

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

An app token file restates an `overridable` base token that the app does not list under `extends.overrides`.

## Why

The base marking a token `overridable` only says an app may change it. Whether this app does is the app's decision, and it should be visible in one place, with a reason, rather than found by diffing token files against the base. Without the declaration, an override could arrive by accident: a copied file, or a token named the same as a base one. The app's declaration is dropped and the base's value stands. Mode files follow the same rule.

## Fix

List the token under `extends.overrides` in `airframe.yaml` with the reason the app needs its own value. If the restatement was an accident, delete it. A declared override replaces only the mode keys it gives; the rest keep the base's values.

## Example

```yaml
# airframe.yaml
extends:
  name: reef-ui
  repo: https://github.com/dalbrecht/reef-ui.git
  commit: 254d15f0123456789abcdef0123456789abcdef0
  overrides:
    - token: page-inset
      reason: The narrow layout needs a smaller inset.
```
