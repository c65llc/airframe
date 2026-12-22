# Storybook mode toolbar and decorator

- **Status:** Implementation
- **Date:** 2026-12-19
- **Related:** #163, c65llc/gantry#111

## Contract

The optional platform format `storybook` writes one generated, deterministic
TypeScript preview module at the configured `out.storybook` path, defaulting to
`.storybook/airframe-modes.ts` at the project root. It is covered by the existing
build and emitted-stale checks. It has no runtime dependency on a Storybook
framework adapter. The module exports `globalTypes` and `initialGlobals` using
the Storybook 10 preview shape, an `applyAirframeModes(root, globals)` helper,
a `withAirframeModes(Story, context)` decorator and readable `limitations`.
Each loaded axis is one toolbar whose options preserve configuration order and
whose initial global is the configured base. A deferred axis with no known
values is explicitly reported until a build loads it.

Use Airframe's existing CSS selector expansion. Positive root data-attribute
selectors and class compounds are translated into DOM operations. A bare
`:root` base uses no positive selector; an explicit base attribute is applied
where necessary to suppress Airframe's `web.also` media fallback or an explicit
media selector guarded by `:not([attr='base'])`. A media-only value whose
selector cannot be applied without changing the browser's media environment
is listed as a limitation. An unguarded media query can still affect another
choice; use browser capture media emulation for that context. Arbitrary CSS
selectors, event/style attributes, descendant selectors and unsupported
negation are never interpreted as executable code or DOM attribute names.

The decorator applies only the selected values on the preview's document root.
Clear every class and attribute value that belongs to a configured choice and
is not selected, including one the root started with. Track the other attribute
values it replaces for that root, restore them on mode changes where they have
not been externally changed, and leave unrelated attributes/classes alone. Invalid or missing globals fall
back to the axis base. Conflicting assignments from multiple axes are rejected
before touching the root; changing globals triggers the usual Storybook story
rerender. The framework-agnostic decorator calls the provided Story function
after applying its globals and remains safe when no document exists.

## Verification

Generate and compare a golden module from `app-design`; test pure selector,
base fallback, unsupported media and conflict handling. Run the emitted module
inside a real Storybook 10.6.10 fixture, switch the toolbar and compare computed
CSS custom properties as appearance and density change. Preserve unrelated
root attributes and classes through successive switches. The ordinary Airframe
build and emitted-stale paths must observe exactly this generated file.

- [Storybook 10 toolbar globals](https://storybook.js.org/docs/10/essentials/toolbars-and-globals)
- [Storybook 10 decorators](https://storybook.js.org/docs/10/writing-stories/decorators)
- [Shared Storybook compatibility spec](https://github.com/c65llc/gantry/blob/main/docs/specs/2026-12-13-storybook.md)
