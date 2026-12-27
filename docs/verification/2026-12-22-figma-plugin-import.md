# Native Figma plugin pull import verification

Related #146.

The actual app-design native mode files were exported with Airframe and read
by the plugin reader. The exact compiled variable-push session and native API
adapter were executed through the Figma Plugin API in a fresh private
Professional-plan scratch design file.

- The write-free preview listed five collections, 242 variables and
  174 alias cells. The approved push completed 768 operations successfully.
- The actual plugin pull returned five collections, 242 variables and the
  same 174 native variable alias cells, with file-scoped Figma identities.
- The offline Airframe CLI reviewed that pulled version 1 document against
  an isolated copy of app-design. Its report contained 271 mapped source
  cells, zero metadata findings, 251 checked tokens, 341 contextual cells
  and 330 native comparisons.
- Applying the reviewed plan version wrote the three affected canonical
  token files and the Figma identity lock. The generated neutral JSON
  contract was byte-identical to the original. The SHA-256 of both copies
  was `274404d84a236bc8365dc9248689ad036576d008a9d3412bebfe3f56194fe3bd`.
  `airframe build --check` then passed.

Tests cover source document version and duplicate identities, native alias
metadata, file-scoped identity, style record retention in the decoder, and
reviewed CLI application. The native file used the variable-only exporter.
Native style records remain available in the plugin's pulled JSON, and are
explicitly refused by this variable-only import pending a style proof.
No Figma Community publication or development-plugin installation was used.

## Native effect and text style proof

A subsequent review used the exact compiled neutral-contract and style planner
with the same private Figma draft. The write-free preview listed 11 new effect
styles and zero variable operations. Apply completed all 11 style operations
without errors and retained 242 existing native variables. The actual plugin
pull returned 242 variables and 11 effect styles together in a version 1 JSON
document.

Airframe reviewed that document against a fresh isolated copy of app-design.
The report showed 271 mappings, zero metadata findings, 11 equivalent effect
styles and zero unobserved canonical styles, with the same variable proof of
251 tokens, 341 contexts and 330 comparisons. Apply wrote the reviewed sources
and identity lock. The neutral JSON contract's SHA-256 was
`274404d84a236bc8365dc9248689ad036576d008a9d3412bebfe3f56194fe3bd`
before and after Apply, and the subsequent build check passed.

The app-design contract has no typography composites. Synthetic tests cover
native text size, weight, family, pixel letter spacing and percentage line
height, along with mode-aware effects, the float32 precision observed in Figma,
native ID sealing and refusal of mismatched or bound styles.

A separate typography verification extended the isolated app-design fixture
with a single Inter weight-600 text token (18 px size, 0.25 px tracking,
125% line height). The compiled plugin observed Inter Semi Bold availability,
previewed one text style and applied it without modifying variables. The real
pull included 242 variables, all 11 effects and one text style. The observed
native font variation was weight 600 with no slant, and its native geometry
matched the source.

Airframe subsequently reported all 12 styles equivalent, with no unobserved
canonical styles, zero metadata findings, 252 tokens, 342 contexts and 330
variable comparisons. Applying the reviewed plan required no source writes,
the build check passed and the extended fixture's contract retained SHA-256
`37326c9ed4ad791b192b1047305ff24d2c4057a853083790e3bd3dff037b3561`.

Changed-style source edits and additional native style metadata remain pending.
