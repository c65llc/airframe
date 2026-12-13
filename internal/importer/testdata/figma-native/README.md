# Native Figma export fixture

Subset of the native Tokens mode export captured during PR #185 verification
on 2026-12-12. Values, types, alias names, descriptions and other metadata are
unchanged. Opaque local IDs and publish keys are replaced with stable example
IDs. The source is the public app-design example imported into a scratch file,
then exported by Figma. This proves native output parsing, not an independently
authored design-system import or the later equivalence checker.

Value.json is deliberately not named *.tokens.json: this is external native
input, not an Airframe token source for the repository's schema corpus.
