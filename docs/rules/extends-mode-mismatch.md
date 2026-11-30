---
severity: error
since: v0.16.0
---

# extends-mode-mismatch

A mode axis the base declares is missing from this project's `modes:`, or has different values or a different base value.

## Why

A base token's mode values are keyed by the base's axes (`appearance:dark`). If the app did not declare the same axes alike, those keys would name contexts the app never renders, or the app's base value would pick a different `$value` than the base's own builds do. The base's invariants hold only over the contexts it was checked in. So every axis the base declares must appear in the app with the same name, the same values in the same order and the same `base`. The app may add axes of its own, and its selectors, attributes, binding and platforms stay its own. Loading stops.

## Fix

Copy the axis from the base's `airframe.yaml` into the app's `modes:`, keeping its values and base value; the web selectors may differ. If the app needs a value the base lacks, ask the base to add it and pin the commit that does.

## Example

```yaml
# extends/reef-ui/airframe.yaml (the base)
modes:
  appearance: {values: [light, dark], base: light}

# airframe.yaml (the app): extends-mode-mismatch, dim is not dark
modes:
  appearance: {values: [light, dim], base: light}
```
