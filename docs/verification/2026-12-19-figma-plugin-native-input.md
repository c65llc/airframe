# Figma plugin native mode input

- **Related:** #146
- **Status:** Offline native input parsing layer

The failing-first parser tests found that the plugin domain exposed no native
mode reader. The new reader preserves source order, collection and mode names,
inherited types, grouped variable paths and native extensions including stored
identities and alias metadata. It distinguishes $root records, rejects duplicate
JSON keys before accepting the parsed object, rejects non-finite numbers, and
bounds files, exact UTF-8 bytes, nesting, expanded variable paths and mode cells.
No filesystem or Figma writes occur.

All 26 domain tests pass with 100% line, branch and function coverage. Package
typecheck, production build and ESLint pass. In a disposable copy of the actual
app-design project, the CLI's default native Figma export was parsed as eight
mode documents across Appearance, Density, Primitives, Titlebar and Tokens.
The parser retained 272 variable/mode records and 160 explicit cross-variable
alias metadata records. The CLI's existing unsupported composite diagnostics
remain visible.

Value projection (including type and alias validation), neutral contract input,
styles, the native adapter, plugin UI and actual Figma round-trip remain in
subsequent layers.

## Native value and alias projection

The next failing-first tests map native color, number, dimension, font family,
font weight, duration and cubic Bézier inputs to the Plugin API's COLOR, FLOAT,
STRING, TIMING and EASING shapes. They check sRGB and HSL, alpha, rem-to-pixel
and millisecond-to-second conversion, finite numeric bounds and unsupported
input types. Same-collection paths and explicit cross-collection alias metadata
are resolved against the full selected source inventory. Published alias IDs
remain in metadata; they cannot authorize writes against native local IDs.
Every mode in a collection must carry the same variable names and Figma types.
Ambiguous paths, missing targets, malformed alias data and incompatible target
types are rejected before any mutation.

The committed native `app-design` golden fixture contains eight mode files and
272 variable-mode cells. Projection preserves all of them, including 160
cross-collection aliases and 14 same-collection aliases (174 total). The
plugin typecheck, production build and all 31 tests pass at 100% line, branch
and function coverage. Official API shapes were checked against the
[Figma VariableValue documentation](https://developers.figma.com/docs/plugins/api/VariableValue/)
and [Motion easing definitions](https://developers.figma.com/docs/plugins/api/Motion/).
Metadata consistency, alias-cycle preflight, identity application, neutral
contract and styles, actual native writes and review UI remain subsequent layers.
