---
severity: warn
since: v0.23.0
---

# emit-type-unsupported

A platform's format has no type for a token it would write, so it leaves the token out: a `border` on Swift, Kotlin or XAML, and (until those emitters write one) a `transition`; a `duration`, `cubicBezier`, `strokeStyle` or `transition` in `tokens-studio`, and a `border` there too with the `penpot` profile; a `shadow`, `typography`, `border`, `strokeStyle`, `cubicBezier` or `transition` in `figma`, whose variables hold single values only.

## Why

A border's colour is a colour like any other, and on the native platforms a colour lives somewhere of its own: a colorset in the asset catalog, a slot in Kotlin's colours, a brush in XAML's theme dictionaries. No native platform has a border value to hold one, so the format writes everything else and says what it left out. Swift, Kotlin and XAML do not write a transition yet, so they leave one out the same way. Tokens Studio and Penpot have no duration, cubic Bézier, stroke style or transition token, and Penpot no border token, so `tokens-studio` leaves those out the same way (a border's `style` that aliases a `strokeStyle` token is written as the keyword). A Figma variable is one colour, number, string or boolean; composites belong in styles, which `figma` does not write yet, so it leaves them out too. The finding is a warning, so the project still builds and lints clean; `--strict` makes it an error.

## Fix

Give the token an `emit` list naming the formats that write it, usually `["css", "json"]`, and on the native platforms read its parts' tokens (its colour, width and stroke style) instead. For motion tokens on a `tokens-studio` platform, an `emit` list without `tokens-studio`, or the platform's `tokens: {exclude: [...]}`, keeps them off it. A token whose `emit` list leaves a format out is never sent to it, so nothing is reported.

## Example

```json
"hairline": {
  "$type": "border",
  "$value": { "color": "{gray.500}", "width": "{stroke.thin}", "style": "{stroke.solid}" },
  "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "emit": ["css", "json"] } }
}
```
