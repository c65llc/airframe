# Figma plugin variable identity verification

- **Related:** #146
- **Status:** Pure identity planner

The failing-first plugin test found that the domain package exposed no variable
identity planning operation. The new planner consumes the existing collection
mode plan, preserves a selected native ID on rename and infers names only inside
the chosen collection. It distinguishes creates, identity matches and inferred
matches for review, refuses incompatible native types and conflicting rename
operations, and preserves retained variables. Variables outside owned
collections are outside the orphan report. Both source and native inventories
are bounded at 100,000 variables.

The tests cover cross-collection identical names, an identity-based rename,
ambiguous names, collisions, stale IDs, invalid names/types, duplicate claims,
empty collections, inventory limits and snapshot immutability. All 19 plugin
tests pass with 100% lines, branches and functions. The filtered production
build, typecheck and ESLint pass with the committed workspace lockfile.

Native types are aligned with the [Figma variable API](https://developers.figma.com/docs/plugins/api/VariableResolvedDataType/).
BOOLEAN has no source Airframe variable type; an existing native BOOLEAN is
retained as an orphan when it belongs to an owned collection.

The parser, value and alias planning, metadata, styles, actual native writes,
plugin UI and the live Figma round-trip remain to be verified in later layers.
