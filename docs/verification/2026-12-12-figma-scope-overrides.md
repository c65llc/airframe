# Figma scope override verification

Part of #144. The parser and emitter tests were written first and failed on the missing token field and rejected metadata. They now check absent versus empty scopes, explicit values over inferred roles and primitive defaults, alias fallback, source-to-native scope spelling, and unchanged publishing visibility. Parser/schema tests cover invalid shapes, names, duplicates, exclusive scope combinations, variable-type applicability and rejected metadata on mode declarations.

The new readFigmaScopes and figmaNativeScopes functions and the emitter scope selection have 100% statement coverage in the package test run. The full token/emitter packages remain below that figure; no whole-package coverage claim is made. Full gate commands and exact commit evidence belong in the PR.

Native import previously verified STROKE and FONT_STYLE, documented in the PR #185 native verification record. This slice tests that explicit overrides use the same wire encoding. A new live Figma import of every API scope, plugin/REST scope behavior, and native hiding of empty scopes have not been verified. Native empty lists are a documented limitation, not a promise to hide local picker entries.
