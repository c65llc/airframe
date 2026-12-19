# Storybook mode toolbar implementation

- **Related:** #163
- **Spec:** [Storybook modes](../specs/2026-12-19-storybook-modes.md)

1. Register `storybook` in the existing emitter and output-path contracts;
   failing-first tests cover the normal build, configurable output and golden.
2. Compile Airframe's root selector plans into the framework-neutral preview
   runtime, including selector and media limitations and ownership of root state.
3. Exercise the generated module in the pinned real Storybook browser fixture,
   document preview wiring, and verify emitted-stale through the normal build.
