# Figma native push plan

Related: #146. The aggregate planner validates explicit source collection bases
and the complete mode inventory, uses the previously reviewed per-collection
and variable-identity planners, and combines their decisions with metadata and
typed literal/alias cells. Existing file-scoped IDs are matched before names;
wrong file keys, stale IDs, ambiguous names, colliding renames and mode-capacity
violations are refused before writes. Existing orphan modes and variables are
reported for review.

The package tests cover the focused aggregate plan with 100% line, branch and
function coverage across the planning package. The native Figma write port,
style execution, private review session, actual plugin UI, and live Figma
push/pull are follow-up layers.

The current Plugin API supports motion easing and timing variable types, as
recorded in the [Figma Plugin API variable data types](https://developers.figma.com/docs/plugins/api/VariableResolvedDataType/).
