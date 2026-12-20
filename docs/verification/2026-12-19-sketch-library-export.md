# Sketch resource library export verification

- **Related:** #168
- **Status:** Generated documents and free CLI migration verified

The app-design golden fixtures contain separate light and dark libraries and
an explicit manifest. Repeated exports are byte-identical. Tests validate
all ZIP JSON documents against the pinned published format schema, compare
resource IDs across modes, exercise mode selection, filters, primitive
inclusion, typed styles, references and gamut diagnostics, and verify that
`build --check` reports a missing library.

On macOS the signed Sketch 2026.4.2 build 238559 free CLI migrated both actual
app-design documents from portable schema 146 to native schema 197. Both
contained 98 colour variables and nine shared layer styles after migration,
with matching resource IDs across the modes and no duplicate IDs reported.
The separate synthetic typography/shadow/border library also migrated and
retained its one colour variable, one text style, two layer styles, variable
font weight and swatch bindings. The app-design token inventory contains no
composite typography token, so the text-style case uses that synthetic fixture.

The user's chosen free CLI workflow does not exercise editor library swapping,
interactive font selection or document re-theming. These acceptance criteria
and editor screenshots remain open in #168.
