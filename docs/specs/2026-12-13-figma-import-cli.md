# Native Figma import CLI (#145)

Expose the proven shared native import planner and root-confined writer through
`import figma <export-directory>`. A dry run prints the review version and mapping,
metadata and equivalence evidence. Apply requires that version plus explicit
`--force` for existing canonical sources. File key and platform are explicit.
A bounded JSON mapping file selects names, modes, tiers and canonical types.
`--tier-map` accepts the same explicit tier choices in a separate JSON file;
duplicate mappings must produce a diagnostic before writing.
No plugin or REST payload support is claimed by this native-only command.

Write a failing end-to-end CLI preview/apply/stale test, then wire flags and
shared adapters. Verify invalid options, mapping records and native input, preserve
CSS behavior, and run the complete Go race/build/WASM gate before publication.
