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
