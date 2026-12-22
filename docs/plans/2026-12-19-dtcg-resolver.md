# DTCG resolver plan

- **Related:** #158
- **Spec:** [DTCG Resolver Module export and import](../specs/2026-12-19-dtcg-resolver.md)

1. Write failing-first source partition and independent reference-resolution
   tests, using the actual bundled schema and app-design across all contexts.
2. Implement the pure standard resolver/set generator and literal/alias mapping.
3. Register `emit: resolver`, the output folder and platform filters; integrate
   generated-output checks and user-facing documentation.
4. Parse approved local set references and context selection, build an Airframe
   import preview, prove every contextual value and validate the round trip.
