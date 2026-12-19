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
The browser-toolbar acceptance and repeatable fixture test remain subsequent
verification work; no live toolbar switching result is claimed here.
