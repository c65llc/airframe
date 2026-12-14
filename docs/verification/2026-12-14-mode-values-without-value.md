# Verification: mode values without a $value (2026-12-14)

Change: a token entry with no `$value`, no child tokens, and an Airframe
extension giving `modes` or `density` is a declaration of mode values for
a token declared elsewhere (a base token it overrides, or a token another
file declares). It is merged after the declarations with defaults, like a
theme file. With no declaration elsewhere it is `schema-invalid`. The
extends guide's own example (`surface` overriding only its dark value)
used this shape and was rejected before.

- `go test ./...`: pass, including new tests:
  - `internal/tokens`: an override giving only its dark value keeps the
    base default; it still needs `extends.overrides`; a new token with only
    mode values is refused; mode values for an app token declared in
    another file; the extension on a group with tokens stays an error.
  - `internal/rename`: renaming the token moves the mode-values entry and
    rewrites aliases inside it (failed before the change).
  - `internal/format`: reserved keys are ordered on the entry (failed before).
  - `internal/schema`: `tokens.schema.json` accepts the entry and still
    refuses other keys on it and the extension on a group (failed before).
- `go test ./internal/schema` (full, not `-short`): pass. The `-short` run
  fails on main too (the `maximum` shape is not reached in 10 samples).
- By hand, on a copy of `website/`: `site-accent` overriding only
  `appearance:light` inline shows `default` from the base and the light
  value from the override in `airframe show site-accent`.

## Review follow-up: editing a value given alone

- `airframe_token_set` (and the WASM editing bridge, which shares
  `tokenEdit`) now finds a token's mode value given alone in another base
  file and sets or removes it there, instead of writing a second value
  beside the declaration (`mode-override-conflict`) or doing nothing on
  removal. `TestTokenSetModeGivenAloneInAnotherFile` failed before the
  change (the set was refused with `mode-override-conflict`) and passes
  after.
- The project format guide's inline example moved out of a fenced block:
  the guide test checks every fenced JSON block against a named file.
  `TestGuideProjectFormat` failed in CI on 4b9b843 and passes now.
- `go test ./...` passes.
- Second follow-up: the scan of other base files uses a lookup that
  treats a different token at a group on the path (another file's `gray`
  above `gray.50`) as no match, so the edit goes on to the mode file.
  `TestTokenSetModeLooksPastATokenAtItsGroupInAnotherFile` failed before
  ("gray is a token, so it cannot hold gray-50") and passes after.
- Third follow-up: the lookup matches the token's name as the parser
  joins it, not the declaration's path, so a value given alone at
  `gray-50` beside a declaration at `gray.50` (in any base file,
  the declaration's own included) is set or removed where it is.
  `TestTokenSetModeGivenAloneUnderAnotherPath` failed before
  (`mode-override-conflict`) and passes after.
- Fourth follow-up: `find` lists every node in a file that gives the
  token's values alone, and the edit takes the one that holds the key
  (`TestTokenSetModeGivenAloneTwiceInOneFile`); the `density.<value>`
  key goes through the same lookup before the declaration's own
  `density` (`TestTokenSetDensityGivenAloneInAnotherFile`). Both failed
  before with `mode-override-conflict` and pass after.
- Fifth follow-up: mode values given alone in a theme file (a file with a
  root `mode`) are `schema-invalid`: a theme file gives each token's
  `$value` for its mode, and accepting them there would have made
  compound keys (`appearance:dark+density:compact`) that no edit could
  reach. `TestModeValuesAloneInAModeFileAreAnError` failed before (the
  file loaded clean) and passes after.
- Sixth follow-up: a file gives a token once. Mode values alone in the
  declaration's own file, or twice in one file under paths that join to
  the same name, are `schema-invalid`, so rename, format and the editor
  each find one node per file. `TestModeValuesAloneTwiceInOneFileAreAnError`
  failed before (both layouts loaded clean) and passes after;
  `TestTokenSetModeGivenAloneTwiceInOneFile` is gone with the layout.
- Seventh follow-up, replacing the sixth: mode values alone must sit at
  the declaration's path. A different path that joins to the same name
  (`gray-50` for a token declared at `gray.50`) is `schema-invalid`, so
  record versions, rename, format and the editor, which all read a token
  at its path, see the values alone too. That also rules out a second
  node in the declaration's file. `TestModeValuesAloneAtAnotherPathAreAnError`
  failed before (the layout loaded clean) and passes after; the tests for
  the other-path layouts are gone with them.
