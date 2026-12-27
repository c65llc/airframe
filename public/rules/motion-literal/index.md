---
title: "motion-literal"
description: "Consumer code writes a duration or easing curve as a literal (200ms, cubic-bezier(…), .easeInOut(duration:), tween(200)) while a motion token consumers may read exists."
---

# motion-literal

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.27.0">Default severity: <strong>warn</strong> · since v0.27.0</p>

Consumer code writes a duration or easing curve as a literal (200ms, cubic-bezier(…), .easeInOut(duration:), tween(200)) while a motion token consumers may read exists.

## Why

A duration typed into a stylesheet or a view is a copy of a decision the tokens already make. When the design system retunes its motion, the copy keeps the old timing; when someone asks for reduced motion, the `motion:reduced` value never reaches it. Reading the token keeps both. The rule runs only once the project has a duration, cubicBezier or transition token that consumers may read, since until then there is nothing to read instead. The token must reach the file: its platform's tokens filter and the token's emit list must let it into one of the platform's formats, and a component's motion token counts everywhere only when the component is shared, otherwise just in the files its owners match.

It looks for each adapter's usual spellings: durations, `cubic-bezier()`, `linear()` and `steps()` in CSS `transition` and `animation` declarations (and their camelCase script properties), skipping quoted strings in stylesheets and `<style>` blocks; `.easeInOut(duration:)`, `.timingCurve(…)` and spring literals in Swift; `tween(…)`, `CubicBezierEasing(…)` and `spring(…)` with numbers in Kotlin; `Duration`, `BeginTime` and `KeySpline` literals in XAML and C#. A zero duration is the absence of motion, not a choice, and is not reported, nor is a `var()` fallback, which `fallback-literal` judges.

## Fix

Read the duration, curve or whole transition token instead: `var(--motion-standard)` in CSS, `DesignTokens.motionStandard.animation` in SwiftUI, `.spec()` in Compose, `{StaticResource …}` in XAML. If the literal is deliberate, mark it with `airframe-exempt motion-literal: <reason>` on its line or the line before.

## Example

```css
.sheet { transition: transform 250ms cubic-bezier(0.2, 0, 0, 1); }
```

Both the 250ms and the curve are reported. Write `transition: transform var(--motion-standard);` instead.
