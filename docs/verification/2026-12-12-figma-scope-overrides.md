# Figma scope override verification

Part of #144. The parser and emitter tests were written first and failed on the missing token field and rejected metadata. They now check absent versus empty scopes, explicit values over inferred roles and primitive defaults, alias fallback, source-to-native scope spelling, and unchanged publishing visibility. Parser/schema tests cover invalid shapes, names, duplicates, exclusive scope combinations, variable-type applicability and rejected metadata on mode declarations.

The new readFigmaScopes and figmaNativeScopes functions and the emitter scope selection have 100% statement coverage in the package test run. The full token/emitter packages remain below that figure; no whole-package coverage claim is made. Full gate commands and exact commit evidence belong in the PR.

## Native verification

A separate [Figma scratch file](https://www.figma.com/design/NrMtxgQvet9DnmeMkb9Vel/Airframe-scope-override-verification?view=variables) imported all 27 probe variables through native Import variables, then exported the collection with Export modes. All 27 scope arrays matched the emitted input, including native STROKE/FONT_STYLE and FONT_VARIATIONS. All 27 scalar/color values (float tolerance 1e-6), descriptions and hidden-from-publishing flags matched too. The compact recorded fixture and provenance are in internal/emit/testdata/figma-native-scopes.json and its adjacent Markdown file; a regression exercises those observed scopes through the parser and emitter.

This fixture was generated for testing, not independently authored by a designer. It does not test every multi-scope combination or actual property bindings. Empty native scope lists still widen to all supported properties, as verified for PR185; no local-picker hiding is promised. Plugin/REST scope behavior remains unverified.

Current-main integration: merge 63cb0c804112bd4a6ee5ac5c81eb1896ab3ee06f includes main a05ac2d (#195), changing only web/app/test/unit/cli-prompt.test.ts. CI=1 make web-test passed on this merge: full web lint, build, embed build and workspace unit tests. The reviewed Go implementation is unchanged; prior Go/race/vet/build/WASM evidence above applies to that implementation. Remote checks and refreshed automated review remain required on the pushed head.
