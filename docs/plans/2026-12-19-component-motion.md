# Component motion contract

- **Related:** #183
- **Spec:** [Suite motion and interaction](../specs/2026-12-19-motion-interaction.md)

1. Extend the canonical contract schema and model with deterministic transition
   matching and test raw parsing, inheritance, replacement and invalid states.
2. Add load-time transition-unknown diagnostics with token type and ownership
   checks, located source evidence, rule docs and an embedded self-test.
3. Generate Swift and Kotlin transition(from:to:) methods that read the current
   token context. Verify actual native compilation and matching behavior across
   default, named, wildcard and reduced motion states.
4. Expose the contract field in inspection and existing previewed authoring;
   verify preservation, input refusal and native consumers. Link shared spec
   from the Starboard and Gantry motion docs.
