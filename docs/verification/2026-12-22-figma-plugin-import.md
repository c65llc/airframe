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
