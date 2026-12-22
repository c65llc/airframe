# Component contract Storybook stories

- **Related:** #162, #163, #164, c65llc/gantry#110

A component may opt into story generation with a `storybook` mapping containing
`framework`, `component` and `stories`. The framework chooses React,
web-components, Vue 3 or Svelte; the component identifies an exported source
symbol (including `default`) or custom-element tag; stories is a clean project
relative CSF source path. Implementation and story source paths are local to
their repository. An extending project must supply its own mapping alongside
its own implementation, even when it inherits a shared contract. The component
report, browser and embedded editor display this path.

The generator uses the mapped web implementation and effective runtime contract.
Defaults become `args`, Boolean/enum/integer/string types become appropriate
controls, integer minima become bounds, states become named stories, and event
handlers are mapped to Storybook actions. CSF 3 is the default; Storybook 10
factories are explicit. Match each framework's import and rendering conventions
and use the declared component symbol rather than inventing a second component.

Generated stories are deterministic and marked as Airframe-managed. The
existing stale-output machinery checks the selected paths. If an owned generated
story has changed by hand, preserve the edited file and stage the proposed
replacement beside it, reporting both. Never overwrite a handwritten story or
an authored component implementation. Apply no network operation or publishing
when generating. The opt-in `component-story-missing` rule identifies unmapped
components with eligible web implementations. Web and editor use the shared
component report rather than duplicating path parsing.

Acceptance includes React and web-component fixtures from the actual shared
app-design inventory, a real Storybook build with its Vitest integration, and
coverage of unknown mappings, edited generation outputs and stale checks.
