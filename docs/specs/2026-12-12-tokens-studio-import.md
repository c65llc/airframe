# Tokens Studio import mapping

- **Status:** Implementing
- **Date:** 2026-12-12
- **Related:** #152, #154, #156; exporter #180

## Context

Airframe now exports Tokens Studio sets and themes. Import must preserve source
precedence and references, report every unsupported value, and prove that the
normalized source and generated Airframe modes resolve equally before writing.

Source inspection on 2026-12-12:

- Tokens Studio `figma-plugin`, `packages/tokens-studio-for-figma/cypress/fixtures/sample_tokens.json`:
  top-level sets, `$themes`, `$metadata`; legacy types and composite typography.
- The same repository's `benchmark/mocks/twoThemeTokens.json`: ungrouped
  LightMode/DarkMode themes and Foundations/Light/Dark sets.
- Penpot `common/test/common_tests/types/data/tokens-multi-set-example.json`
  and `tokens-shadow-example.json`: DTCG keys with numeric strings, arithmetic,
  multi-value spacing, mixed inset representations and boxShadow properties.

These were read from the public repositories. Live Figma/Penpot import and GitHub
sync were not exercised. The importer must report unsupported examples rather
than claim those complete fixtures are losslessly supported.

## Decision

Accept multi-file folders and single files with top-level sets. Both `$value` /
`$type` and `value` / `type` are recognized. Set order comes from metadata, then
source declaration order (single file) or sorted relative paths (folder).
Selected enabled and source sets participate in resolution; disabled sets do
not. Across theme groups an enabled/source selection includes a set. Later
sets win, as Tokens Studio's ordered sets do.

Theme groups map to independent axes (ungrouped themes use `theme`). Group and
option identifiers must already be legal Airframe identifiers; ambiguous name
conversion is refused. The first option is the base unless explicitly selected.
The importer materializes concrete contexts with bounded fan-out (4096), then
writes default values plus complete non-base context overrides. References stay
references. A token missing from the base context is reported, not invented.

| Source types | Airframe / handling |
| --- | --- |
| color | color; CSS color strings normalized through the existing CSS parser |
| dimension, spacing, sizing, borderRadius, borderWidth, fontSizes, letterSpacing | dimension; px/rem and unitless numeric input (px) |
| number, opacity, alpha, lineHeights | number; numeric strings accepted, percentages normalized for opacity/line height |
| fontFamilies, fontFamily | fontFamily; string or family list |
| fontWeights, fontWeight | fontWeight |
| typography | typography with typed, referenced properties; unsupported extra properties reported |
| border | border with color, width and style |
| boxShadow, shadow | shadow with x/y mapped to offsetX/offsetY; inset/type normalized |
| duration, cubicBezier, strokeStyle | same DTCG type |
| gradient, asset, boolean, text, textCase, textDecoration, composition, multi-value spacing | unsupported; named finding and no writes |
| arithmetic and color modifiers | evaluated only when the corresponding restricted evaluator supports them; otherwise a named finding, never ignored |

Tier inference is reported: references imply semantic; literal-only tokens imply
primitive. A tier map can supply deliberate assignments. Imported component
ownership is not invented. Descriptions and original expression provenance are
preserved when supported. Figma IDs and plugin storage metadata are not token
source or credentials and are not copied into Airframe configuration.

Import builds a complete in-memory plan and resolves all normalized tokens in
all active theme combinations. Any parse, reference, type or equivalence error
returns no files. Existing destination files require `--force`; `--dry-run`
predicts the same refusal. Writes use the existing confined staged-write helper.
An existing project keeps its configuration and must have compatible axes.

## Consequences

The initial import is deterministic and reviewable. It can use more mode
entries than the author would write manually; simplification can follow later.
No screenshot, live plugin round trip or unsupported transform is implied by
the equivalence report. Resolver-module exchange and reconciliation remain the
separate tracked features #158 and #157.
