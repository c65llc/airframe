# Code Connect implementation plan

- **Related:** #149
- **Spec:** [Offline Figma Code Connect templates](../specs/2026-12-19-figma-code-connect.md)

1. Write failing-first component-load, inheritance and `show` regressions, add
   the validated optional Figma node URL and expose it through shared reports.
2. Add opt-in mapping lint, component-property snapshot and deterministic
   template generation for declared implementations. Reuse the generated-output
   check and verify formatting leaves the generated files alone.
3. Validate authored component fixtures against the current Code Connect parser
   without publication. Add usage and plan requirements to the guide and
   record the exact local and protected CI results.
