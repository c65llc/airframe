# Verification: markdown negotiation on the Pages site (2026-12-14)

Change: `website/scripts/pages-worker.mjs` writes `dist/_worker.js/` (an
advanced-mode Pages worker calling `serveAgentMarkdown` from
`@sagegrouse/astro/worker`, copied in as plain modules) and
`dist/_routes.json`; `live-tree.sh` requires both.

- `node --test scripts/pages-worker.test.mjs`: 3 pass. The generated worker
  is imported from a temporary folder with no `node_modules`, so it runs on
  its own; with `Accept: text/markdown` it answers the `.md` copy with
  `Content-Type: text/markdown`, `Vary: Accept` and the asset response's
  CSP; with `Accept: text/html` it answers the HTML, also with `Vary` and CSP.
- `bash scripts/test-live-tree.sh`: 25 pass with the fixture's worker files.
- `_headers` on Pages: the asset server (workers-sdk
  `pages-shared/asset-server/handler.ts`) attaches header rules to every
  response it serves, including through `env.ASSETS`, so the CSP stays.
- `wrangler pages dev dist` (wrangler 4.167.0) on the full build: `GET /start/` with `Accept: text/markdown` answered 200, `text/markdown; charset=utf-8`, `Vary: Accept`, `Content-Signal` and the full CSP from `_headers`; without it, the HTML with `Vary: Accept` and the CSP.
- Not verified here: a real Pages deploy. After the next publish, check
  `curl -sI -H 'Accept: text/markdown' https://airframe.uijig.com/start/`
  shows `content-type: text/markdown` and the CSP header.
