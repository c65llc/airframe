---
title: "spring-fallback-drift"
description: "A cubicBezier or transition token's spring and its $value curve, the fallback for platforms with no spring, part by more than 20% of the travel."
---

# spring-fallback-drift

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.27.0">Default severity: <strong>warn</strong> · since v0.27.0</p>

A `cubicBezier` or `transition` token's `spring` and its `$value` curve, the fallback for platforms with no spring, part by more than 20% of the travel.

## Why

DTCG has no spring type, so a spring is an Airframe extension on a curve token, and the token's `$value` stays a real cubic Bézier. SwiftUI, Compose and CSS (`linear()`) run the spring; WinUI, Figma variables and every other DTCG reader use the curve. When the two disagree, the same token moves one way on iOS and another on Windows. The rule scales the spring's time to its settle time and the curve's to 0..1, samples both, and warns when the largest gap is over 20% of the distance travelled. A transition's curve is its `timingFunction`, aliases followed, at the base modes.

## Fix

Fit the `$value` curve to the spring: an ease-out such as `[0.2, 0, 0, 1]` follows a critically damped spring closely; an overshooting spring wants a curve whose first control point's y is above 1 (`[0.35, 1.4, 0, 1]` for a stiffness of 300 and damping of 20). Or change the spring to match the curve. If the difference is intended, exempt the token with a reason.

## Example

```json
"settle": {
  "$type": "cubicBezier",
  "$value": [0, 0, 0.58, 1],
  "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "spring": { "stiffness": 170, "damping": 26 } } }
}
```

The spring is critically damped and fast out of the gate; the ease-in curve starts slowly, 32% of the travel behind at about a third of the way.
