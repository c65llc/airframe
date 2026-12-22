# Suite motion and interaction

- **Status:** Live; remaining implementation tracked in #183
- **Related:** c65llc/starboard#267, c65llc/gantry#175, #336

The [shared motion epic](https://github.com/c65llc/airframe/issues/183) settles
the suite responsibilities. Airframe owns the motion vocabulary, Starboard
owns checked changes between screen states and the Play prototype, and Gantry
owns the assertions, traces, clips and timing gate. Recording a trace requires
a running implementation; a design drawing alone cannot establish timing.

## Token vocabulary

Duration and cubic-bezier tokens follow DTCG 2025.10. A transition contains
duration, delay and a timing function, each permitting a typed token alias.
The spring extension supplies mass, stiffness and damping alongside a
portable cubic-bezier fallback. CSS provides duration, delay and curve
properties plus the transition shorthand. SwiftUI and Compose expose
MotionTransition values and XAML exposes duration, begin time and KeySpline.
The motion runtime axis has standard and reduced values; web binds reduction
to prefers-reduced-motion and native hosts use their accessibility settings.
The reduced value can be instant or an appropriate short crossfade. Literal
duration and curve reads, absent reduction, excessive duration and spring
fallback drift have lint diagnostics.

## Component contract state transitions

A component maps declared states (or the wildcard `*`) to its own transition
tokens. An authored map uses canonical `from -> to` keys and `@token:`
citations. Each named endpoint must already exist in contract.states.
The empty runtime state denotes the component's default values and matches
only a wildcard. The transition for a change is the exact pair when present,
then the wildcard-origin rule for the destination, then the wildcard-destination
rule for the origin, then the all-wildcard fallback. Wildcards do not animate
an unchanged state; an explicit same-state rule may do so. A state outside
the declared presets is refused. Missing rules return no transition.

The component token inventory and type are checked at load. A transition
must resolve to a transition token owned by that component. Invalid named
states and missing or inappropriate tokens produce transition-unknown as a
correctness error. An extending app inherits the entire contract until it
declares a replacement, including its transition map. Native contract helpers
use the same matching order and resolve the referenced MotionTransition in
the caller's current token context. A filtered-out transition returns no value even if a less-specific transition is available. The helper is generated when the native output includes transition tokens and the component has named states and transition rules.

## Screen and evidence boundaries

Starboard uses checked screen states, region visibility and interactions,
named transition tokens, state citations and a clickable Play mode with
reduced-motion toggling. Gantry records measured web timings and clips,
validates motion rulings and state citations, and provides a motion gate plus
interaction coverage and defect classes. For non-web targets, the remaining
native helpers and capture verification are tracked in the shared epic.
Gesture alternatives and pause behavior for auto-advancing content must
remain reviewable.

Figma, Tokens Studio, Penpot, Storybook and Sketch integrations project or
report motion values according to their own documented capabilities.
Keyframe timelines, loaders and Lottie are follow-up #336. Video clips are
review evidence; the timing gate compares measured values.

## Further work

The existing [motion guide](../guides/motion.md) and
[tutorial](../tutorials/motion.md) document released token and prototype
workflows. The component transition contract, native trace helpers,
cross-provider behavior and native acceptance require verification before
the shared epic closes.
