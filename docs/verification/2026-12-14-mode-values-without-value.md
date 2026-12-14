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
