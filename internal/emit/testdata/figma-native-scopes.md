# Native Figma scope fixture

Captured 2026-12-12 in [Airframe scope override verification](https://www.figma.com/design/NrMtxgQvet9DnmeMkb9Vel/Airframe-scope-override-verification?view=variables), using Figma’s native Import variables and Export modes controls. The input was emitted by this PR from 27 primitive variables: one for each allowed FLOAT, COLOR or STRING scope. Names encode the requested API scope; the file records the actual native export’s type, scopes and publishing flag.

All 27 scope arrays, scalar/color values (1e-6 tolerance for native float precision) descriptions and hidden-from-publishing flags matched the input. Variable IDs and values are left out of this compact scope fixture. STROKE_COLOR and FONT_WEIGHT use the observed native STROKE and FONT_STYLE spellings. FONT_VARIATIONS also round-tripped. This is generated test data, not an independently authored designer file. Native empty scopes remain the limitation recorded with PR185.
