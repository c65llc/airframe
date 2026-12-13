# Website on Sagegrouse and the uijig site kit: verification

Local build (`pnpm build` in website/, with the Sagegrouse packages packed
from source and the site kit from ui-jig at fb2ccfb): 100 pages built,
markdown written for 97 (the rest are the 404, the web app and the blog's
listing pages, excluded on purpose).

- Visual diff against a build of main, page by page: the docs pages are
  identical; the landing page differs only by animation timing; the blog
  differs only by the credit, now "A C65 LLC project" everywhere.
- `pnpm test` (unit): 20 of 20 pass.
- e2e: `site-design.spec.ts` 6 of 6; `contrast`, `footer` and `responsive`
  54 of 54 (they now resolve colours through a canvas, since the tokens
  are OKLCH). `releases.spec` needs the GitHub API and the PWA tests need
  web/app/dist, so neither ran locally; CI runs both.
- `make design-check` parts for the site: `bin/airframe --root website
  lint --strict`, `build --check` and `gantry --dir website lint --strict`
  are clean (lint needs the base-ruling fix in #258, merged into this
  branch).

Not yet possible: a frozen-lockfile install. @sagegrouse/docs 0.1.0 and
@sagegrouse/astro 0.3.0 are not on npm yet, so pnpm-lock.yaml is main's and
is regenerated once they publish.

Re-pinned 2026-12-13 to ui-jig d2b9c69 (the squash merge of ui-jig#29) for the site-design base, the vendored Gantry base and the site kit; `airframe build`, `airframe lint` and a frozen install pass with no other changes.
