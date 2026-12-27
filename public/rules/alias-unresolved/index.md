---
title: "alias-unresolved"
description: "A token aliases, or derives a colour from (\"from\", a relative colour), a token that is not defined."
---

# alias-unresolved

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A token aliases, or derives a colour from (`"from"`, a relative colour), a token that is not defined.

## Why

A dangling alias would turn into a dangling reference in every emitted platform, such as a `var(--x)` with nothing behind it. Dangling custom properties are a common way for a theme to break silently; this catches the token-file half of that.

## Fix

Correct the alias's spelling (an alias names a token by its path, as in `{gray.900}`), or define the token it names.

## Example

```json
{
  "gap": { "$type": "number", "$value": "{missing}" }
}
```
