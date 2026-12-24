---
title: "emit-type-unsupported"
description: "A platform's format has no type for a token it would write, so it leaves the token out: a border on Swift, Kotlin or XAML; a duration, cubicBezier, strokeStyle or transition in tokens-studio, and a border there too with the penpot profile; a shadow, typography, border, strokeStyle, cubicBezier or transition in figma, whose variables hold single values only. XAML also reports a curve it had to change: a cubicBezier (or a transition's curve) whose y overshoots 0..1 is written as a KeySpline clamped to 0..1, and a curve with a spring is written as its fallback curve, since WinUI has no spring easing."
---

# emit-type-unsupported

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.23.0">Default severity: <strong>warn</strong> · since v0.23.0</p>

A platform's format has no type for a token it would write, so it leaves the token out: a `border` on Swift, Kotlin or XAML; a `duration`, `cubicBezier`, `strokeStyle` or `transition` in `tokens-studio`, and a `border` there too with the `penpot` profile; a `shadow`, `typography`, `border`, `strokeStyle`, `cubicBezier` or `transition` in `figma`, whose variables hold single values only. XAML also reports a curve it had to change: a `cubicBezier` (or a `transition`'s curve) whose y overshoots 0..1 is written as a `KeySpline` clamped to 0..1, and a curve with a `spring` is written as its fallback curve, since WinUI has no spring easing.

## Why

A border's colour is a colour like any other, and on the native platforms a colour lives somewhere of its own: a colorset in the asset catalog, a slot in Kotlin's colours, a brush in XAML's theme dictionaries. No native platform has a border value to hold one, so the format writes everything else and says what it left out. Tokens Studio and Penpot have no duration, cubic Bézier, stroke style or transition token, and Penpot no border token, so `tokens-studio` leaves those out the same way (a border's `style` that aliases a `strokeStyle` token is written as the keyword). A Figma variable is one colour, number, string or boolean; composites belong in styles, which `figma` does not write yet, so it leaves them out too. A WinUI `KeySpline` holds control points in 0..1 only, so an overshooting curve (a back or bounce ease) cannot overshoot on Windows; XAML writes the nearest curve that fits rather than fail the build. The finding is a warning, so the project still builds and lints clean; `--strict` makes it an error.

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
