# Component Storybook story generation plan

- **Related:** #162
- **Spec:** [Component contract Storybook stories](../specs/2026-12-19-storybook-stories.md)

1. Test and implement the repository-local mapping in schema, component loader,
   canonical formatting, shared report and component page.
2. Generate deterministic CSF 3 stories with framework-specific source imports,
   default arguments, controls, presets and event actions. Add factories after
   the pinned Storybook fixture validates them.
3. Integrate the generation command, edited-file staging and stale checks;
   add the opt-in mapping rule.
4. Build and test real Storybook React and web-component fixtures and publish
   exact local and protected CI results.
