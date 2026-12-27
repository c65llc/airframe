---
title: "motion-reduced-missing"
description: "With a motion axis declared, a semantic or component transition that moves is the same under motion:reduced, in some mode of the other axes."
---

# motion-reduced-missing

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.27.0">Default severity: <strong>warn</strong> · since v0.27.0</p>

With a motion axis declared, a semantic or component transition that moves is the same under motion:reduced, in some mode of the other axes.

## Why

People who turn on Reduce Motion (macOS and iOS), Remove animations (Android, Windows) or `prefers-reduced-motion` in a browser are asking for less movement: large slides, zooms and parallax can make them unwell. Airframe handles that as a mode axis, `motion: {values: [standard, reduced]}`, which the web binds to `prefers-reduced-motion` and the native platforms to their system setting, so each transition says what it does when motion is reduced. A transition that resolves to the same duration, delay and curve under `motion:reduced` as under the base has not said, and it will keep moving for those people. The comparison is made in every mode of the other axes that the transition, or a token it aliases, varies by, so a transition that moves only under `density:compact` still needs a reduced value there.

The rule runs only when the config declares a `motion` axis with a `reduced` value. A transition aliasing one that has a `motion:reduced` value inherits it, and one with a zero duration has nothing to reduce.

## Fix

Give the transition a `motion:reduced` value: a zero duration for movement, or keep a short fade (under 200 ms) where a change would otherwise be missed. If it must stay as it is, exempt it with a reason.

## Example

```json
"sheet-enter": {
  "$type": "transition",
  "$value": { "duration": "{motion.duration.medium}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.standard}" },
  "$extensions": { "com.c65llc.airframe": { "tier": "semantic",
    "modes": { "motion:reduced": { "duration": "{motion.duration.none}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.standard}" } } } }
}
```
