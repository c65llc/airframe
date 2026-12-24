---
title: "token-base-collision"
description: "An app token file declares a token the extended base already declares, and the base does not mark it overridable."
---

# token-base-collision

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

An app token file declares a token the extended base already declares, and the base does not mark it `overridable`.

## Why

A project that `extends` a base reads the base's tokens as its own, read-only. If an app could quietly restate one, two apps built on the same base would disagree about what the base means, and the base's invariants would no longer hold for what ships. Overriding takes consent from both sides: the base marks the token `overridable`, and the app lists it under `extends.overrides`. This finding is the base's side missing. It applies to mode files too: a `themes/dark.tokens.json` that sets a base token is a declaration of it. The app's declaration is dropped and the base's value stands. The finding names both files: the base's under its virtual path `extends/<name>/…`, and the app's.

## Fix

Rename the app token if it was meant to be a new one. If the app really needs a different value, ask the base to mark the token `overridable` and pin the commit that does, then list it under `extends.overrides` with a reason.

## Example

```jsonc
// extends/reef-ui/design-system/tokens/semantic.tokens.json (the base)
{ "ink": { "$type": "color", "$value": "{gray-900}" } }

// design-system/tokens/semantic.tokens.json (the app)
{ "ink": { "$type": "color", "$value": "{gray-800}" } }  // token-base-collision
```
