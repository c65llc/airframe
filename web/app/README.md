# @c65llc/airframe-app

Airframe's local-first web app (a PWA), served from `/app/`, ported from
Starboard's. It opens a project folder and shows the design system with the
CLI's own results, through `@c65llc/airframe-core` (the Go core compiled to
WebAssembly, in a worker). Nothing leaves the device: no server, no
telemetry, fonts self-hosted from `site/assets`.

- **Chromium** (`showDirectoryPicker`): the folder opens read-write and is
  remembered in Recent (handles in IndexedDB). After a reload the browser
  asks again; **Reconnect folder** must be clicked.
- **Safari and Firefox**: the folder opens view-only, from the picker or a
  drop. Edits collect as **Not saved to disk** in the header; **Download
  changes** gives one changed file alone, or a zip of project-relative
  paths. Airframe never deletes a file.
- **Offline**: the service worker precaches the app, the core, the fonts
  and the example after the first load.
- **Explore the example** opens `testdata/consumers`, bundled at build
  time, in memory.

The app chooses by feature detection, never by user agent.

## Layout

- `src/host/`: `Host`, the only way to files (`fsaccess.ts`, `readonly.ts`,
  `memory.ts`, and `desktop.ts` with its guards in `desktop-messages.ts`,
  loaded only in the desktop app's window, `web/desktop`). `host.ts` holds the shared read logic: `core.scope` says
  which directories to list, which files to look for and which to read
  (airframe.yaml, the content root, the consumer files, gantry.yaml and its
  rulings, the build outputs), asked again as more is read. `.git` and
  `node_modules` are never walked, unlike the CLI, which follows a consumer
  glob into `node_modules`; an output over 1 MiB is left out, so lint calls
  it stale. `test/unit/lint-parity.test.ts` pins both.
- `src/state.ts`: signals for the open project. Every change goes edit →
  `files` → `host.write`, and each write is preceded by a `stat`: a file
  changed on disk is reloaded, never overwritten.
- `src/router.ts`: hash routes (`#/tokens`, `#/tokens/<name>/edit`,
  `#/contrast`, `#/components`, `#/usages/<token>`, `#/diff`, `#/lint`,
  `#/specimen`).
- `src/views/Tokens.tsx`: the tier browser. Every value in it comes from
  the core's `values` call; `src/tokens/browse.ts` only lays the answers
  out. `src/views/Specimen.tsx` shows the core's SVG, sanitised by
  `src/specimen/svg.ts`.

## Running

From the repository root: `make web-test` (lint, build, unit tests) and
`make web-e2e` (Playwright on Chromium, WebKit and Firefox, against `vite
preview` on port 4183). `pnpm icons` renders `public/icons/` from
`site/assets/airframe-mark.svg`.
