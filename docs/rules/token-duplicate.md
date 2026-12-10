---
severity: error
since: v0.17.0
---

# token-duplicate

Two token declarations in files with no `mode` join to the same name.

## Why

A token's name is its path joined with `-`, so `toolbar` › `h` and `toolbar-h` are one name. Only a mode file may declare a token again. The first declaration in path order is kept and the second dropped, and this one finding, naming both, replaces the mode-override-conflict, schema-invalid and alias-cycle findings the second would cause. An app restating a base token is [`token-base-collision`](token-base-collision.md).

## Fix

Rename one of the two, such as `toolbar-height` for the component token.

## Example

```jsonc
// tokens/component.tokens.json
{ "toolbar": { "h": { "$type": "dimension", "$value": "{toolbar-h}" } } }
// tokens/semantic.tokens.json
{ "toolbar-h": { "$type": "dimension", "$value": { "value": 40, "unit": "px" } } }
```
