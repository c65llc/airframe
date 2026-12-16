---
title: "override-without-reason"
description: "An extends.overrides entry gives no reason, or a blank one."
---

# override-without-reason

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

An `extends.overrides` entry gives no reason, or a blank one.

## Why

An override is a decision to depart from the base, and the reason is the record of it. When the base changes the token later, the reason is what tells whoever updates the pin whether the app's value should still win. It follows the rule for exemptions, which `exemption-without-reason` enforces.

## Fix

Write the reason: why this app needs its own value, ideally with the issue or ruling behind it.

## Example

```yaml
# airframe.yaml
extends:
  name: reef-ui
  overrides:
    - token: page-inset
      reason: ""                # override-without-reason
```
