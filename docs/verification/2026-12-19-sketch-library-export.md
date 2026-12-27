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

The portable archive implementation raised the rebased Go WASM build to
12,545,820 bytes with the earlier configuration-only inlining restriction.
Restricting the existing emitter and archive packages in isolation produced
12,204,714 bytes. The WASM-only internal package inlining setting produces
11,985,424 raw bytes and 2,131,981 Brotli bytes with the existing Go
toolchain. After rebasing onto the accepted DTCG resolver and Storybook emitters, that
compiler policy produced 12,135,528 raw bytes. Additional archive/compress
compiler restrictions produced 12,122,821 bytes; disabling inlining for all
packages produced 12,526,398 bytes. Restoring individual internal package
inlining did not recover the budget.

The same Binaryen 132.0.0 optimizer already used by Gantry produced
11,734,288 raw bytes with its existing `-O1` pass and supported Go Wasm
features. This build-only dependency was published on 2026-08-13, more than
72 hours before use, and has no transitive packages. The raw 12 MB and
compressed 2.3 MB budgets remain in effect. The full existing browser and
performance gate remains required before merge.

After rebasing onto the accepted app-design changes, the light golden and
manifest reflect the current black-alpha token. Both libraries again migrated
to format 197 with 98 swatches, nine layer styles, and matching resource IDs.
The optimized current module measures 11,828,870 raw bytes and 2,171,409
Brotli bytes using the same Node compression operation as the budget test.
The affected Go, WASM vet, web typecheck and 33 edit-form tests passed.
The host suspended during the combined Vitest size case on the rebased
head. Its other 37 tests passed, and the separate size measurement passed.
