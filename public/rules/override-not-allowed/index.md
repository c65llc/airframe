---
title: "override-not-allowed"
description: "An extends.overrides entry names a base token that the base does not mark overridable."
---

# override-not-allowed

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

An `extends.overrides` entry names a base token that the base does not mark `overridable`.

## Why

Overriding takes consent from both sides: the base marks a token `overridable`, and the app lists it under `extends.overrides`. This entry has the app's side only. The base keeps some tokens locked because its invariants or its other apps depend on their values, and an app declaring an override does not change that. Any app token file that restates the token is reported as `token-base-collision` and dropped, so the base's value stands either way.

## Fix

Delete the entry and use the base's value, or add a token of the app's own under a new name. If the app really needs a different value, ask the base to mark the token `overridable` and pin the commit that does.

## Example

```yaml
# airframe.yaml
extends:
  name: reef-ui
  overrides:
    - token: ink                # override-not-allowed: the base locks ink
      reason: Darker body text.
```
