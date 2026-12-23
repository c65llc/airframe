# Storybook toolbar verification

- **Related:** #163
- **Status:** Emitter and generated preview module

Failing-first tests add `storybook` to an actual `app-design` platform and
exercise the normal emitter registry, default/custom output paths, the golden
module and all four axis defaults. The generated module explicitly applies
`data-theme=light`, `data-density=standard` and `data-motion=standard` to
suppress existing CSS media fallbacks. Additional tests cover safe root class
and data-attribute selectors, guard conflicts, deferred or native-only axes,
unsupported media and selectors, output isolation and emitted-stale.

The complete configuration, token parsing and lint packages pass, including the
schema format inventory. The generated app-design module passes TypeScript
5.9.3 strict typechecking and builds into a real Storybook 10.6.10 static preview
using the existing Gantry compatibility fixture's pinned package/lock inputs.
The generated preview module is byte-identical to the golden module in the
rebased branch. In the actual Storybook 10.6.10 manager with Chromium and a
dark operating-system preference, initial light/standard globals gave an
opaque light control background and 28 px control height. The Appearance
menu changed to dark, Density changed to touch and the height became 36 px.
Returning to light/standard restored the original background and height.
The unrelated root class and data attribute were retained in every state and
no page errors were reported. The probe lives at
`web/app/test/probe/storybook-modes.mjs` and takes the static build directory.

The rebased token authoring contract also required the fixed Storybook name
field; its existing schema regression failed before the field was added, and
all 29 edit-form tests passed after the correction.
