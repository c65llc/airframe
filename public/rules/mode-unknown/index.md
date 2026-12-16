---
title: "mode-unknown"
description: "A mode key names an axis or a value that airframe.yaml does not declare."
---

# mode-unknown

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A mode key names an axis or a value that `airframe.yaml` does not declare.

## Why

A value for a mode nobody can select is dead, and usually a typo (`appearance:drak`) of one that matters, which then silently keeps its default.

## Fix

Correct the key to a declared `axis:value`, or declare the value under `modes` in `airframe.yaml`. Combined keys join pairs with `+`.

## Example

```jsonc
"modes": {
  "appearance:sepia": 2
}
// mode key "appearance:sepia": unknown value "sepia" for axis appearance
```
