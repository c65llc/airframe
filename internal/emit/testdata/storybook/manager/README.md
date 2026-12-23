# Storybook 10.6.10 manager probe

The fixture exercises the real Storybook toolbar with the generated Airframe
preview and the committed app-design CSS. Use the pinned package and lock
from Gantry's `docs/specs/fixtures/storybook-10.6.10/source/` fixture. No
application dependencies are added.

From the Airframe repository root, with `GANTRY_REPO` set to the Gantry checkout:

```sh
qa=$(mktemp -d)
cp "$GANTRY_REPO/docs/specs/fixtures/storybook-10.6.10/source/"package*.json "$qa/"
cp -R internal/emit/testdata/storybook/manager/. "$qa/"
cp internal/emit/testdata/storybook/app-design.ts "$qa/.storybook/airframe-modes.ts"
cp app-design/dist/chrome.tokens.css "$qa/.storybook/tokens.css"
(cd "$qa" && npm ci && npx storybook build --output-dir static --disable-telemetry)
(cd web && pnpm install --frozen-lockfile)
node scripts/browser-gate.mjs -- node web/app/test/probe/storybook-modes.mjs "$qa/static"
```

The probe uses the repo's Playwright Chromium. It checks the initial light
and standard globals despite a dark operating-system preference, switches to
dark and touch using the actual manager controls, restores the original
settings, and checks that unrelated root state and page error count stay clean.
