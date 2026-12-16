# Site tutorials verification

The site gains a **Tutorials** section: one GUI tutorial per major feature of
the app (browsing and finding tokens, the colour picker, mode axes, contrast,
lint, components, usages, specimens), each with screenshots of the redesigned
app replayed from `website/tours/<slug>/tour.yaml` against Greenhouse, the
uijig.com example, pinned by commit. Tutorials, six guides and the launch
post carry a header graphic and a thumbnail drawn by the shared site kit; the
tutorial overview lists them as thumbnail cards, and each page's `og:image` is
its card. `prepare-docs.mjs` publishes `docs/tutorials/` (a tutorial is titled
in its front matter) and lists them flat in the sidebar.

## Automated checks (run on the branch head)

- `pnpm build` in `website/` (the prebuild runs `content-art.mjs --check`,
  which needs no browser), then `pnpm run check` (site-check and
  check-links), `test:unit` (with a new `pageTitle` test), `test:csp`,
  `test:links`, `test:live`: all pass.
- `go test ./docs/ ./cmd/airframe/`: pass.
- `pnpm run tours` recaptures every screenshot from the built web app
  (`web/app/dist`); `pnpm run content-art` redraws the art from them.

## Checked by eye

`/tutorials/`, `/tutorials/lint/` and `/guides/agent-panel/` in a desktop
browser: art, screenshots (none broken), code blocks and the sidebar.

## Not verified

- `pnpm exec playwright test` (Chromium): all pass except the two release-history specs, which fail locally because this sandbox's GitHub API call returns 401 and the build writes an empty history; CI has a token.
- Phone widths and the dark theme were not checked by eye.
- The Cloudflare build itself; it runs `content-art.mjs --check` against the
  committed art, which passes locally.
