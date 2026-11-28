# Airframe 8b · The website — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `airframe.c65llc.com` should serve:
- the landing page;
- the guides and the spec as docs;
- one page per lint rule at `/rules/<id>/`, the URL every finding links to;
- the JSON schemas;
- the PWA at `/app/`.

All of it is built from the repository, checked in CI, and published on release.

**Architecture: port, don't reinvent.** Starboard ships this in `c65llc/starboard`, under the same org and licence. It is an Astro Starlight site in `website/`, built by `scripts/sync-content.sh`, with these checks:
- `site-check.mjs` checks rule pages against `rules --json`, the schemas byte for byte, `/app/` without `.vite`, and `_headers`.
- `check-links.mjs` checks internal links, plus GitHub links into the repo.
- `csp-postbuild.mjs` writes a hash-based CSP into `_headers`.
- There are Playwright site tests.
- The `site` workflow runs as a `ci.yml` job filtered by paths.
- `publish.yml` pushes the built site to an orphan `live` branch, and Cloudflare deploys that branch without building anything.

Port all of it with its tests. Change only what is Starboard-specific: Starboard has examples galleries and a blog, and Airframe has neither.

**Hosting today.** Airframe's Cloudflare **Pages** project `airframe` is git-connected and serves `airframe.c65llc.com` from `main`'s buildless `site/`. Starboard's project is a Worker. The `live` branch tree must therefore be what a Pages project with **no build command** serves: the built site at the branch root, with `_headers` and `404.html`.

Switching the project's production branch from `main` to `live` is a dashboard change, and it is the user's to make. `docs/releasing.md` states that change exactly. Until the switch, `site/` stays on `main` untouched, so the live landing page keeps working. Removing `site/index.html` is a follow-up once the switch is made. `site/assets` stays as the brand source.

**Tech Stack:** pin exactly Starboard's `website/package.json` versions: Astro, Starlight, fontsource, sharp, yaml, Playwright and axe. Do not take `starlight-blog` or `mermaid`, because Airframe has no blog and its docs use no diagrams. Use Node 24 and corepack pnpm.

**Spec:** `docs/specs/2026-11-27-airframe-design.md` §6.4 says "each [rule] has a page at `https://airframe.c65llc.com/rules/<rule>/`". Also §6.6 and issue c65llc/airframe#33.

## Global Constraints

- **Headers:** SPDX headers on every source file.
- **Generated content:** everything published is generated from the repo at build time and never committed. The schemas are byte-equal to the embedded ones.
- **Rule pages:** `/rules/<id>/` must equal `airframe rules --json`'s IDs. Retired IDs keep their page, marked retired, because IDs are addresses.
- **Checks:** the CSP is enforced by `_headers`; axe-clean pages; no horizontal scroll at 375px; no external requests apart from GitHub links.
- **Public repo:** no private names, paths or emails, and no Starboard names on Airframe's pages.

## Decisions

**Content map** (`sync-content.sh`):

| Source | Published at |
|---|---|
| `docs/guides/*.md` | `/guides/<name>/` |
| `docs/rules/*.md` | `/rules/<id>/` (its front matter gives severity, `since`, `retired`) |
| `docs/specs/2026-11-27-airframe-design.md` | `/spec/` |
| `docs/releasing.md` | `/releasing/` |
| `internal/schema/*.schema.json` | `/schema/v1/<name>.json` |
| `web/app/dist` | `/app/` |
| `LICENSE` | `/license/` |
| `site/assets` | the brand: logo, mark, favicons, fonts |

- **Landing page:** an Astro page that reproduces the current `site/index.html`'s design and copy, kept current where it states versions or features.
- **Rule index:** `/rules/` lists every rule by group, with severity and `since`.
- **Docs sidebar:** Start (the README's install and quick start), Guides, Rules, Reference (the spec and the schemas), Project (releasing, license).

**Build:**
- `make site` builds `bin/airframe`, the wasm and the PWA, then `website/` and its checks.
- `ci.yml` gains a `site` job: it calls `site.yml` filtered by paths, and the CI gate accepts it being skipped, as in Starboard.

**Publish:**
- `publish.yml`, called from `release.yml` after a stable release and also runnable by hand, builds with every check, then force-pushes one orphan commit to `live`. That commit holds the built site at its root, plus a `README.md` saying it is generated.
- It uses `GITHUB_TOKEN` with `contents: write` and runs only on `c65llc/airframe`.

**Docs:** `docs/releasing.md` gains a "Publishing the website" section covering:
- the Pages project settings: production branch `live`, build command none, output directory `/`;
- what `live` holds;
- how to publish by hand;
- the one-time switch.

## Review Focus

1. **Rule pages:** every `rules --json` ID has a page, retired `emit-unsupported` included, and every page title and severity matches. → `site-check`.
2. **Finding links:** the URL a finding prints, `diag.DocsURL`, resolves to a built page for every ID. → `site-check` runs `airframe rules --json` and compares the URLs.
3. **The PWA at `/app/`:** its service worker scope is `/app/`, the CSP from `_headers` applies, and it works offline. → the ported `site-app.spec`.
4. **Links:** internal links and GitHub links into the repo all resolve, including links from guides to other guides and to rule pages. → `check-links`.
5. **`live` contents:** the tree is exactly what Pages serves, with `_headers` and `404.html` at the root and no `website/` paths. → `publish.yml`'s own dry-run job, which builds the tree and lists it without pushing, plus a unit check.

---

### Task 1: The site

**Files:**
- `website/` (ported: package.json, astro config, content config, styles, Footer and credit, landing, scripts, e2e)
- `website/.nvmrc`
- Makefile `site`

- [ ] Port and adapt, writing tests first wherever Starboard has them (csp-postbuild, check-links).
- [ ] Run `make site`. The build passes and `site-check`, `check-links` and the Playwright site tests are green.
- [ ] Commit `feat(site): airframe.c65llc.com as a Starlight site`.

### Task 2: CI and publish

**Files:**
- `.github/workflows/{site.yml,publish.yml}`
- `ci.yml` (the `site` job and the gate)
- `release.yml` (call publish after a stable release)
- `docs/releasing.md`

- [ ] Run actionlint and see it clean. Check the publish dry-run job's tree listing.
- [ ] Commit `ci: build, check and publish the website`.

### Task 3: Docs and wrap-up

- README: the "Docs" links point at the site, and the planned list no longer names the site.
- Spec: §6.6 gets a line saying the site is built.
- `docs_test`: updated to match.
- Comment on issue #33 with what remains: the dashboard switch.

- [ ] Run Go test, vet and gofmt, `make site`, and `make web-test`. All green.
- [ ] Commit `docs: the website`.
