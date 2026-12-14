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
