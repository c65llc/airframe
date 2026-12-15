# Website: deploy to the `airframe` Worker, as Starboard and Gantry do

- **Date:** 2026-12-15
- **Related:** the failed "Workers Builds: airframe" check on `live` d18daaf (v0.25.1)

Cloudflare deploys `live` with Workers Builds to a Worker named `airframe`,
but `live` held the Pages-era tree (the site at its root, `_worker.js/`,
`_routes.json`, no `wrangler.jsonc`), which Workers Builds cannot deploy.
`live` is now the Wrangler project Starboard's and Gantry's `live` branches
are: `website/deploy/` (`wrangler.jsonc`, wrangler 4.167.0 pinned by
`pnpm-lock.yaml`) and `.nvmrc` at the root, the site in `public/`, the
agent-markdown Worker in `worker/` (`scripts/agent-worker.mjs`, from
`@uijig/site-kit/agent-worker`, replacing `pages-worker.mjs`).

Checked locally (Node 24, `bin/airframe`, `airframe.wasm` and the PWA built
from this branch):

- `pnpm build` writes `dist-worker/` (index.js plus two sagegrouse modules)
  and checks `run_worker_first` against the site; `pnpm test:unit` 18 pass;
  `site-check.mjs`, `check-links.mjs` and `test-csp-postbuild.sh` pass.
- `test-live-tree.sh`: 43 pass.
- `live-tree.sh website <out>` assembled the tree; in it, `pnpm install
  --frozen-lockfile` (CI=1) and `npx --no wrangler deploy --dry-run` read
  the assets from `./public` with the `ASSETS` binding.
- `wrangler dev --local` in that tree: `/`, `/start/` and `/rules/` answer
  HTML, and markdown with `Vary: Accept`, `Content-Signal` and the CSP when
  asked for `text/markdown`; `/app/` stays HTML; a missing page is 404.
- The publish job's tree checks, run against that tree: pass; a stray
  `node_modules/` at the root or a `scripts` field in `package.json` fails.
