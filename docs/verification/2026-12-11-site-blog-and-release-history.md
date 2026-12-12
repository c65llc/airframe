# Verification: the site's blog, release history and their feeds

- **Date:** 2026-12-11
- **Change:** airframe.uijig.com gets a blog (`website/blog/`, published by starlight-blog at `/blog/` with `/blog/rss.xml`) with a first post, and a release history at `/releases/` with `/releases/rss.xml`, read from the GitHub releases API at build time, each release linking to GitHub. A push to `main` that touches a post publishes the site. site-check's sibling-name rule skips `/releases/`.
- **Code:** `website/blog/`, `website/scripts/{releases,blog-sidebar}.mjs`, `website/scripts/sync-content.sh`, `website/scripts/site-check.mjs`, `website/src/pages/releases/`, `website/astro.config.mjs`, `website/src/content.config.ts`, `website/sagegrouse.config.ts`, `website/src/pages/index.astro`, `.github/workflows/{site,publish}.yml`

## Verified

| Check | How | Result |
|-------|-----|--------|
| The Blog sidebar group lists published posts newest first and leaves out drafts | `website/scripts/blog-sidebar.test.mjs` | pass |
| Release parsing: drafts dropped, ordering, name fallback, notes cleaned, fixture override | `website/scripts/releases.test.mjs` | pass |
| The built sidebar lists every post; each post's Edit page link opens its source; the blog feed has an item per post | `website/e2e/blog.spec.ts` | pass |
| `/releases/` and its feed link every release to its GitHub release, newest first; both feeds are advertised | `website/e2e/releases.spec.ts` | pass |
| The sidebar groups are Start, Guides, Rules, Reference, Blog, Project, and Project opens with Release history | `website/e2e/sidebar.spec.ts` | pass |
| `/blog/`, the first post and `/releases/` have no axe violations in light and dark | `website/e2e/a11y.spec.ts` | pass |
| site-check passes with release notes that name Starboard on `/releases/`, and the blog pages stay within the sibling-name rule | `node website/scripts/site-check.mjs` | pass (apart from the PWA checks, which need the web app built) |
| The CI build with the read-only token passes every site check | CI `site / site` job on this PR | pass |

## Not verified

- The blog-push trigger in `publish.yml`: it runs only on a push to `main`, so it is first exercised when this PR merges.
- The deployed pages on airframe.uijig.com.
- A CI build when the GitHub API is unavailable: by design it fails; no test covers that path.
- Release notes holding images (none of the current releases have any).
