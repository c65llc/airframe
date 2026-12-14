# Website: release history, landing markdown and llms.txt check from the site kit

- **Date:** 2026-12-14
- **Related:** c65llc/ui-jig#34

The site's own copies of `releases.mjs` (and its test and fixture),
`llms-check.mjs` and the landing-markdown builder are gone; thin wrappers
call `@uijig/site-kit` (pinned at ui-jig `181d60b`), as the Starboard and
Gantry sites do. The Pages worker (`pages-worker.mjs`) that serves agents
markdown is unchanged.

Checked locally (Node 24, `bin/airframe` built from this branch):
`pnpm build` (including `pages-worker.mjs`), `pnpm test:unit` (22 pass),
`airframe lint` (no errors). `dist/index.md` keeps its Next list, with
`/start/` first. `site-check.mjs` reports only the PWA checks (the PWA was
not built locally). Playwright: 127 pass; the `site-app` specs need the PWA
and the release specs need `GITHUB_TOKEN` at build, both of which CI has.
