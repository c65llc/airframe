---
title: "duration-above"
description: "A semantic or component duration, or a transition's duration, is longer than 500 ms in some mode its value or an alias it reads varies by."
---

# duration-above

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.27.0">Default severity: <strong>warn</strong> · since v0.27.0</p>

A semantic or component duration, or a transition's duration, is longer than 500 ms in some mode its value or an alias it reads varies by.

## Why

Interface motion should confirm what happened, not hold the person up. Past about half a second, a sheet sliding in or a list reordering reads as the app being slow, and on every interaction it adds up. Semantic and component tokens are the durations people see, so the rule checks those, each resolved through its aliases in every mode it can vary by: its own modes and those of the tokens it aliases, so a primitive that is longer under `density:compact` is caught where a semantic token reads it. A primitive is a step on a scale, judged where it is used, so a long primitive no semantic token reads is not reported.

Some motion is meant to be slow: an onboarding illustration, a progress shimmer. Those are the exception, and an exemption with a reason says so where the next reader will see it.

## Fix

Shorten the duration, usually by aliasing a shorter step of the scale. If the length is deliberate, exempt the token with a reason.

## Example

```json
"sheet-enter": {
  "$type": "transition",
  "$value": { "duration": "{motion.duration.slow}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.standard}" },
  "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } }
}
```

With `motion.duration.slow` at 600 ms, the sheet takes longer to arrive than the tap that opened it. Alias `motion.duration.medium` (250 ms) instead.
