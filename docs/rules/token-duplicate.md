---
severity: error
since: v0.17.0
---

# token-duplicate

Two token declarations, in files with no `mode`, join to the same name.

## Why

A token's name is its DTCG path joined with `-`, so `toolbar` › `h` in one file and `toolbar-h` in another are the same token twice. Only a mode file (one with a file-level `mode`) may declare a token again, to give it that mode's value. Two plain declarations are two tokens fighting over one name: which value, tier and owner win would be an accident of file order. The first declaration in path order is kept and the second dropped, so lint reports this once instead of the conflicts the second would cause (a second `$value`, descriptive fields on what looks like an override, or a self-alias when one twin aliases the other). An app restating a token of an extended base is [`token-base-collision`](token-base-collision.md) instead.

## Fix

Rename one of the two. The finding names both declarations as `file:line`. If one twin aliased the other (a component `toolbar.h` reading a semantic `toolbar-h`), give the component token its own name, such as `toolbar-height`, or move the semantic one.

## Example

```jsonc
// tokens/component.tokens.json
{ "toolbar": { "h": { "$type": "dimension", "$value": "{toolbar-h}" } } }

// tokens/semantic.tokens.json
{ "toolbar-h": { "$type": "dimension", "$value": { "value": 40, "unit": "px" } } }  // token-duplicate
```
