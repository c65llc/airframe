---
title: "extends-tier-mismatch"
description: "A tier the base declares is missing from this project's tiers:, or may be read by different tiers."
---

# extends-tier-mismatch

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

A tier the base declares is missing from this project's `tiers:`, or may be read by different tiers.

## Why

Tier rules apply across the layers unchanged: an app semantic token may alias a base primitive, and app consumers may not read a primitive of either layer. That only means what the base meant when the tiers are the same on both sides. A base whose `semantic` tier consumers may read, under an app where they may not, would make the base's own tokens fail the app's rules, or the other way around. So every tier the base has must exist in the app, readable by the same tiers. A base and an app that both use the default tiers agree. Loading stops.

## Fix

Declare the base's tiers in the app's `airframe.yaml` as the base does, or remove the app's custom `tiers:` if the base uses the defaults. The app may add tiers of its own.

## Example

```yaml
# extends/reef-ui/airframe.yaml (the base)
tiers:
  primitive: {readableBy: [semantic]}
  semantic: {readableBy: [consumers]}

# airframe.yaml (the app): no tiers, so the defaults
# extends-tier-mismatch: semantic is readable by [component, consumers, emitters] here
```
