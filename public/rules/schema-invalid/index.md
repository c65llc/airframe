---
title: "schema-invalid"
description: "A file does not match its schema: an unknown key, a missing field, or a value of the wrong shape. A shape error inside airframe.yaml's extends block is extends-invalid instead, with the same message and path."
---

# schema-invalid

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A file does not match its schema: an unknown key, a missing field, or a value of the wrong shape. A shape error inside `airframe.yaml`'s `extends` block is `extends-invalid` instead, with the same message and path.

## Why

Shape errors in the `extends` block are reported as [`extends-invalid`](/rules/extends-invalid/), with the rest of that block's findings. Airframe reads `airframe.yaml`, the token files, `invariants.yaml` and the `components/<id>.yaml` files strictly. An unknown key is usually a typo whose intent would otherwise be silently ignored. An invariant with a missing field is reported here rather than checked against zero values, and so is one whose selector picks no token (a min-dimension `match`, hue-reserved `only` globs, or a max-chroma `match` and `only`, naming nothing), since a typo'd absolute would otherwise read as not applicable. A component file is also checked against the tokens: every token it lists must exist, be component-tier and name it, and every component-tier token naming it must be listed. A file in `components/` that does not end in `.yaml` is reported rather than ignored. A colour literal's shape is checked here: an `oklch` colour's `[L, C, H]`, an `srgb` colour's `[R, G, B]` from 0 to 1 (or a `hex` alone), and a `hex` that is a CSS hex colour (see [Colours](/guides/colors/)). A relative colour (a colour `$value` with `"from"`; see [Relative colours](/guides/colors/#relative-colours)) is checked here too: its shape, no `hex`, and the syntax of each channel expression, with the column of the first mistake. A platform's `wrappers` are checked here too: one shape per entry, a unique dotted `root`, identifier `map` members, and `patterns` whose `match` compiles and whose `token` uses only the capture groups it has. A platform's `options` are checked by the formats it emits, not by its name: an option none of them reads (any option at all on a platform emitting only css, json or swift) is reported. So is a `{placeholder}` or stray brace in an `out` path that is not the platform's `fanOut` axis in a format that fans out (swift, colorsets, kotlin, xaml), since it would otherwise be written literally, as a file named `{x}.css`.

## Fix

Read the message and path: they name the key and what was expected. `airframe schema` prints the schemas.

## Example

```yaml
version: 1
content: design-system
colour: blue   # schema-invalid: unknown key "colour"
```
