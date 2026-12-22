# DTCG Resolver Module export and import

- **Related:** #158, #154, #152
- **Standard:** [DTCG Resolver Module 2025.10](https://www.designtokens.org/TR/2025.10/resolver/)

Generate one standard resolver document and referenced DTCG token set files.
Partition the selected token inventory into base tiers/widget sets and mode-key
sets, using the shared Tokens Studio partition helpers. Base and mode sets use
separate path namespaces to prevent an axis from colliding with a widget ID.
Preserve source token paths, aliases to emitted targets, all standard DTCG
literal types, and Airframe-owned tier/component/widget metadata in token
extensions. Resolve calculations and omitted dependencies under every mode key
that can alter them. Retired tokens are excluded from designer interchange. Referenced sets use ordinary .json filenames so they cannot be loaded as authored Airframe .tokens.json files.

The resolver uses one standard modifier per loaded multi-value axis, with the
configured base as its default. A one-value axis is a fixed set at the same
precedence position, since the published modifier schema requires at least two
contexts. The context arrays reference the matching override sets, or are
empty. Base sets precede axes. Within a specificity level, sets are ordered in reverse selector order so that the first matching Airframe selector wins. If combined overrides occur, the final modifier
`airframe-combined` contains each canonical complete axis selection and its
matching combined-key sets in specificity order. For an entirely fixed selection, append those sets directly. This additional explicit
input is required and derived from the independent selections; standard
consumers must supply the matching value. The resolver format has no conditional
predicate connecting these inputs. Airframe's import and proof must refuse
inconsistent combinations. Reject a collision with the reserved modifier name
and bound the number of represented combinations to 4,096 before expansion.

Resolve valid inputs with an independent test resolver: select sets in standard
resolution order, then follow aliases within the fully merged token graph.
Compare all effective values with the original project in every valid axis
combination. Validate the resolver and its actual referenced token files
against the exact published 2025.10 bundled JSON Schema, locally and without
runtime schema fetching. The separate import layer recreates source types,
tiers, mode keys and ownership and proves round-trip equality using the shared
importer and neutral JSON contract. File writes follow the existing staged and
previewed command behavior.
