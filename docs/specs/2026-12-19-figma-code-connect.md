# Offline Figma Code Connect templates

- **Related:** #149, #142

A component may name its published Figma component or component set with a
`figma` HTTPS design/file node URL. The component schema checks the URL form;
loading also validates the file/branch key and exactly one numeric node ID.
No network access is needed to load a component. Keep the authored URL intact
for `show` and use the parsed file key and canonical colon-form node ID for
snapshot comparison. An extending project inherits the base mapping unless
it supplies its own URL or explicitly sets `figma: null`.

The CLI generates framework-agnostic `.figma.ts` templates for the component's
eligible implementation paths, using its runtime contract to map booleans,
string text and enum variants. Integer properties are documented for manual
mapping. Generated templates are deterministic and managed by the existing
emitted-output check. No remote component publishing, account access or
design changes occur during generation. Widgets drawn by Starboard will need
a separate component inventory or explicit mapping before they can use the
same generator.

Projects may enable `component-figma-unmapped` to require mappings. A committed
component-property snapshot makes property mismatches actionable; without one,
the rule explains why it cannot verify them. Official Code Connect tooling
validates generated fixtures offline without publishing.
