---
title: "override-unknown"
description: "An extends.overrides entry names a token the base does not have."
---

# override-unknown

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

An `extends.overrides` entry names a token the base does not have.

## Why

An override replaces a base token's value. If the base has no such token, the entry overrides nothing: the name is misspelled, the base renamed or removed the token at the pinned commit, or the app means a token of its own, which needs no declaration. Leaving the entry would make the list of what the app changes about the base wrong, and it is the one place a reader looks for that.

## Fix

Correct the token name to the base's, or delete the entry. After moving the pin, check the base's changes for a rename and follow it.

## Example

```yaml
# airframe.yaml
extends:
  name: reef-ui
  overrides:
    - token: page-insett        # override-unknown: the base has page-inset
      reason: The narrow layout needs a smaller inset.
```
