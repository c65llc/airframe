# css prefix option: verification

Site dogfood gap 1: the uijig site-design base had to nest its semantic
tokens under a `site` group so `--accent` and `--gray-1` would not collide
with Starlight's and the pages' own custom properties.

- New tests `TestCSSPrefix` (config: valid and refused values; emit: every
  declared property and every var() is `--site-…`, and ReferenceNames, which
  the consumer scan and lint read, lists only prefixed names) failed first,
  then pass. `TestOptionsByEmittedFormat` now lists `declarations, prefix`.
- `go test ./...` passes; gofmt and `go vet` clean.
- Unchanged without the option: every existing CSS golden still matches.
- Codex P2 follow-up: `airframe import figma` strips the first css platform's prefix from WEB code syntax (`config.WebCSSPrefix`, shared with the emitter), so `var(--site-accent)` maps back to `accent` (new `TestFigmaValueDraftResolvesPrefixedWebNames`, failed before). `go test ./...` passes.

## Review follow-up: importing a prefixed stylesheet

- `airframe import css` takes the first css platform's prefix off each
  custom property and `var()` target, so `--site-accent: var(--site-blue)`
  imports as tokens `accent` and `blue`, and the equivalence check
  compares the emitter's `--site-accent` with the original instead of
  `--site-site-accent`. Import messages name the properties as the CSS
  writes them.
- `TestCheckPrefixedStylesheet` failed before the change (the import
  made `site-blue`, and the check reported `--site-site-*` as
  not equivalent) and passes after.
- `go test ./...` passes.

## Review follow-up: extract on a prefixed board

- `airframe extract` and `comp-pattern-unmodelled` resolve a board's
  custom properties through `lint.CSSTokenOf`, which takes the first css
  platform's prefix off before looking the token up, and the report names
  the token (`token accent` for `var(--site-accent)`). `extract.Board`
  now takes a `TokenOf` resolver instead of a yes/no predicate.
- `TestExtractPrefixedTokens` failed before the change (`not a token:
  --site-accent`, and `var(--accent)` counted as a token) and passes
  after.
- `go test ./...` passes.
