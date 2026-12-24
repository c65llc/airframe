---
title: "extends-mode-mismatch"
description: "A mode axis the base declares is declared differently in this project's modes: (different values, in a different order, or a different base value), or is missing when the base's takes its values from a file."
---

# extends-mode-mismatch

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

A mode axis the base declares is declared differently in this project's `modes:` (different values, in a different order, or a different base value), or is missing when the base's takes its values from a file.

## Why

A base token's mode values are keyed by the base's axes (`appearance:dark`). If the app did not declare the same axes alike, those keys would name contexts the app never renders, or the app's base value would pick a different `$value` than the base's own builds do. The base's invariants hold only over the contexts it was checked in. So an axis the app leaves out is the base's, as the base declares it, web spellings and binding included; and one the app declares must have the same values in the same order and the same `base`, while its web selectors and attributes may be the app's own. The app may add axes of its own. An axis the base reads from a file (`values: from <file>`) is not inherited, since the file is the base's: the app declares it. Loading stops.

## Fix

Remove the axis from the app's `modes:` to take the base's, or declare it with the base's values and base value and only the web spellings changed. For a base axis that reads its values from a file, declare it in the app. If the app needs a value the base lacks, ask the base to add it and pin the commit that does.

## Example

```yaml
# extends/reef-ui/airframe.yaml (the base)
modes:
  appearance: {values: [light, dark], base: light}

# airframe.yaml (the app): extends-mode-mismatch, dim is not dark
modes:
  appearance: {values: [light, dim], base: light}
```
