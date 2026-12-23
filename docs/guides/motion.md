---
art:
  image: /tutorials/motion/token.webp
  tools: [airframe]
  alt: "The Tokens view with the sheet-enter transition selected: its standard and reduced values and the name each platform writes."
---

# Motion: transitions, springs and reduced motion

How things move is a design decision, as much as colour and spacing are, so
Airframe keeps it in tokens. A `transition` token says how long a change
takes, how long it waits, and the curve it follows. Your design system
decides those values once, and every platform reads them: CSS, SwiftUI,
Compose, WinUI and the JSON contract that
[Starboard](https://starboard.uijig.com/) and
[Gantry](https://gantry.uijig.com/) read. Starboard uses the contract to
say which token each change on a screen plays. Gantry uses it to check
that the running app plays it.

This guide starts a motion scale from nothing. Its examples come from
Lull, a breathing timer on uijig.com: open the
[running app](https://uijig.com/example/lull/), or
[download the project](https://uijig.com/lull-example.tar.gz). The
[motion tutorial](../tutorials/motion.md) shows the same tokens in the
Airframe app.

You need Airframe v0.27.0 or later.

## 1. Durations and curves

Motion starts as two primitive scales: durations, and the easing curves
that shape them. Lull's sit under `motion` in
`design-system/tokens/primitive.tokens.json`:

```json
"motion": {
  "duration": {
    "$type": "duration",
    "none": {"$value": {"value": 0, "unit": "ms"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "instant": {"$value": {"value": 100, "unit": "ms"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "quick": {"$value": {"value": 160, "unit": "ms"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "medium": {"$value": {"value": 280, "unit": "ms"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "ease": {
    "$type": "cubicBezier",
    "standard": {"$value": [0.2, 0, 0, 1], "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "exit": {"$value": [0.4, 0, 1, 1], "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  }
}
```

A `duration` is milliseconds or seconds. A `cubicBezier` is the four
control points CSS's `cubic-bezier()` takes. x1 and x2 run from 0 to 1. y1
and y2 may go past 0 and 1, which makes a curve overshoot. As a rule of
thumb, things that arrive decelerate (`standard`) and things that leave
accelerate (`exit`).

## 2. Transition tokens

A `transition` is a composite. It bundles a duration, a delay and a timing
function into one token named for what it does. Semantic transitions alias
the primitives:

```json
"sheet-enter": {
  "$type": "transition",
  "$value": {"duration": "{motion.duration.medium}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.settle}"},
  "$description": "A sheet rising from the bottom edge.",
  "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}
},
"sheet-exit": {
  "$type": "transition",
  "$value": {"duration": "{motion.duration.quick}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.exit}"},
  "$description": "A sheet sinking back out of sight.",
  "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}
}
```

Every part must be given. A semantic transition aliases every part, as any
semantic composite does
([`literal-in-semantic`](../rules/literal-in-semantic.md)). Name a
transition for the change it carries, such as `sheet-enter`, `push-in`,
`reveal` or `toast-in`, not for its numbers. Lull has nine.

`airframe build` writes each one to every platform:

**CSS** writes the three parts, and the transition itself as their shorthand:

```css
--sheet-enter-duration: var(--motion-duration-medium);
--sheet-enter-delay: var(--motion-duration-none);
--sheet-enter-timing-function: var(--motion-ease-settle);
--sheet-enter: var(--sheet-enter-duration) var(--sheet-enter-timing-function) var(--sheet-enter-delay);
```

The shorthand names no property, so name the properties it moves:

```css
.sheet { transition: transform var(--sheet-enter), opacity var(--sheet-enter); }
```

**Swift** and **Kotlin** write a `MotionTransition`, whose `animation`
(SwiftUI) and `spec()` (Compose) you hand to the framework:

```swift
withAnimation(tokens.sheetEnter.animation) { isSheetOpen = true }
```

```kotlin
val offset by animateDpAsState(target, animationSpec = tokens.sheetEnter.spec())
```

**XAML** writes `SheetEnterDuration`, `SheetEnterBeginTime` and
`SheetEnterKeySpline` resources. **JSON** writes each transition with every
part resolved, which is what Starboard and Gantry read.

## 3. Springs

DTCG has no spring type, so a spring is an Airframe extension on a curve
token. The token's `$value` stays a real curve, which is the fallback for
platforms that have no springs:

```json
"settle": {
  "$value": [0.2, 0, 0, 1],
  "$description": "A critically damped spring: fast out of the gate, no overshoot.",
  "$extensions": {"com.c65llc.airframe": {"tier": "primitive", "spring": {"mass": 1, "stiffness": 170, "damping": 26}}}
},
"pop": {
  "$value": [0.35, 1.4, 0, 1],
  "$description": "A bouncy spring that overshoots a little, for small things that appear.",
  "$extensions": {"com.c65llc.airframe": {"tier": "primitive", "spring": {"mass": 1, "stiffness": 300, "damping": 20}}}
}
```

SwiftUI plays the spring as `interpolatingSpring`, and Compose as `spring()`.
CSS plays it as a `linear()` easing sampled from the spring, so a browser
shows the same motion over the transition's duration. WinUI, Figma
variables and every other DTCG reader use the curve.
[`spring-fallback-drift`](../rules/spring-fallback-drift.md) warns when the
curve strays more than 20% of the travel from the spring, so that a Windows
build doesn't move differently from an iPhone. An ease-out such as
`[0.2, 0, 0, 1]` follows a critically damped spring closely. An overshooting
spring needs a curve whose y1 is above 1.

## 4. Reduced motion

Some people turn on Reduce Motion (macOS and iOS), Remove animations
(Android and Windows) or `prefers-reduced-motion` in their browser, because
large slides, zooms and bounces can make them unwell. In Airframe, reduced
motion is a mode axis. `airframe init` declares it for you. To add it to an
existing project, put this in `airframe.yaml`:

```yaml
modes:
  motion: {values: [standard, reduced], base: standard, binding: runtime, web: {attr: data-motion, also: {reduced: "@media (prefers-reduced-motion: reduce)"}}}
```

On the web, `prefers-reduced-motion` selects `reduced`, and so does
`data-motion="reduced"` on the root, so an app's own setting can turn motion
down too. On native platforms, construct the tokens with the mode the system
setting asks for:

```swift
@Environment(\.accessibilityReduceMotion) private var reduceMotion
var tokens: DesignTokens { DesignTokens(motion: reduceMotion ? .reduced : .standard) }
```

Then give each transition a reduced value. Lull keeps all of them together
in a theme file, `design-system/themes/reduced.tokens.json`:

```json
{
  "$extensions": {"com.c65llc.airframe": {"mode": "motion:reduced"}},
  "sheet-enter": {"$value": {"duration": "{motion.duration.instant}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.standard}"}},
  "push-in": {"$value": {"duration": "{motion.duration.none}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.standard}"}},
  "reveal": {"$value": {"duration": "{motion.duration.none}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.standard}"}}
}
```

A token can also carry its own value under `modes` in its extension, as any
mode value can. Use a zero duration for movement, or keep a short fade
(under 200 ms) where a change would otherwise be missed, as Lull's sheet
does. The CSS output answers with a block for the mode:

```css
:root[data-motion='reduced'] {
  --sheet-enter-duration: var(--motion-duration-instant);
  /* … */
}
```

A token stays the same, so the app's CSS doesn't change. Lull also
multiplies every distance by a `--travel` variable that is 0 under reduced
motion, so its sheet fades in place instead of sliding.

## 5. Lint

Four rules, all warnings, keep a motion scale honest:

| Rule | Warns when |
| --- | --- |
| [`motion-reduced-missing`](../rules/motion-reduced-missing.md) | A semantic or component transition that moves has no `motion:reduced` value of its own, and doesn't alias one that has. |
| [`duration-above`](../rules/duration-above.md) | A semantic transition is longer than 500 ms. |
| [`spring-fallback-drift`](../rules/spring-fallback-drift.md) | A spring and its fallback curve differ by more than 20% of the travel. |
| [`motion-literal`](../rules/motion-literal.md) | A consumer file writes a duration or curve by hand (`200ms`, `cubic-bezier(…)`, `.easeOut`, `tween(200)`) where a motion token could reach it. |

When a token is right to break a rule, exempt it with a reason. Lull's orb
paces each breath, so its two transitions last four seconds on purpose, and
they keep their pacing under reduced motion:

```json
"breath-in": {
  "$type": "transition",
  "$value": {"duration": "{motion.duration.breath}", "delay": "{motion.duration.none}", "timingFunction": "{motion.ease.breath}"},
  "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "exempt": {
    "duration-above": "The orb paces the breath, so it moves over a whole four-second inhale or exhale on purpose.",
    "motion-reduced-missing": "The pacing is the content. Under reduced motion the orb keeps its size and the app cross-fades its glow over the same four seconds instead."
  }}}
}
```

```console
$ airframe lint --strict
…
duration-above: examined 9 tokens, findings 0
motion-literal: examined 5 files, findings 0
motion-reduced-missing: examined 9 tokens, findings 0
spring-fallback-drift: examined 2 tokens, findings 0
…
```

## Where next

- [Motion tutorial](../tutorials/motion.md): the same tokens in the
  Airframe app.
- [Add motion to an app with all three tools](https://uijig.com/walkthroughs/motion/):
  Lull from tokens to screens to a gate.
- Starboard's [motion guide](https://starboard.uijig.com/guides/motion/) says
  which token each change on a screen plays. Gantry's
  [motion guide](https://gantry.uijig.com/guides/motion/) checks that the
  running app plays it.
- The [project format](project-format.md#composite-types-typography-border-and-transition)
  has every field.
