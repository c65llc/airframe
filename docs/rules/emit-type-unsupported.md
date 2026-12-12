---
severity: warn
since: v0.23.0
---

# emit-type-unsupported

A platform's format has no type for a token it would write, so it leaves the token out: a `border` on Swift, Kotlin or XAML.

## Why

A border's colour is a colour like any other, and on the native platforms a colour lives somewhere of its own: a colorset in the asset catalog, a slot in Kotlin's colours, a brush in XAML's theme dictionaries. No native platform has a border value to hold one, so the format writes everything else and says what it left out. The finding is a warning, so the project still builds and lints clean; `--strict` makes it an error.

## Fix

Give the token an `emit` list naming the formats that write it, usually `["css", "json"]`, and on the native platforms read its parts' tokens (its colour, width and stroke style) instead. A token whose `emit` list leaves a format out is never sent to it, so nothing is reported.

## Example

```json
"hairline": {
  "$type": "border",
  "$value": { "color": "{gray.500}", "width": "{stroke.thin}", "style": "{stroke.solid}" },
  "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "emit": ["css", "json"] } }
}
```
