# @c65llc/airframe-app

Airframe's local-first web app (a PWA), served from `/app/`, ported from
Starboard's. It opens a project folder and shows the design system with the
CLI's own results, through `@c65llc/airframe-core` (the Go core compiled to
WebAssembly, in a worker). Nothing leaves the device: no server, no
telemetry, the system's own fonts.

- **Chromium** (`showDirectoryPicker`): the folder opens read-write and is
  remembered in Recent (handles in IndexedDB). After a reload the browser
  asks again; **Reconnect folder** must be clicked.
- **Safari and Firefox**: the folder opens view-only, from the picker or a
  drop. Edits collect as **Not saved to disk** in the toolbar; **Download
  changes** gives one changed file alone, or a zip of project-relative
  paths. Airframe never deletes a file.
- **Offline**: the service worker precaches the app, the core and the
  example after the first load.
- **Open Example Project** opens `testdata/consumers`, bundled at build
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
- `src/generated/chrome.css`: the chrome's design tokens (light and dark,
  standard and touch density, the macOS overlay title bar), emitted by
  Airframe from `airframe.yaml` in this directory, which extends the shared
  `app-design` base (neutral greys, system fonts, no accent hue) and adds
  the start screen's brand sizes and the old token names as aliases
  (`design-system/tokens/`). `src/app.css` uses only them. Never edit the
  generated file: change the tokens and run `airframe --root web/app build`
  (`make app-chrome-check` checks it is current).
- `src/components/AppShell.tsx`: the window, ported from Starboard's: the
  sidebar (the view's navigator), the toolbar (project menu, view switcher,
  problems, pane toggles) and the right pane (Inspector and Agent). Views
  put their navigator and inspector there through `InSidebar` and
  `InInspector` (`src/components/Slots.tsx`); in the VS Code panel, with no
  shell, they draw them in place. There is no footer; the version is in
  About.
- The window's shell is shared: `src/components/AppShell.tsx`,
  `src/views/Open.tsx` (the start screen), `src/shell.ts`,
  `src/components/Slots.tsx`, `src/host/window-chrome.ts` and the
  `ShellHost` interface (`src/shell-host.ts`) are byte-identical in
  Starboard, Gantry and Airframe. What differs (name, links, views, the
  desktop app's opening) is in `src/shell-adapter.ts`, Airframe's
  `ShellHost`. Change a shared file in all three apps with the same diff
  and update `shared-shell.sha256`; `test/unit/shared-shell.test.ts`
  checks it.
- `src/views/Tokens.tsx`: the tier browser. Every value in it comes from
  the core's `values` call; `src/tokens/browse.ts` only lays the answers
  out. `src/views/Specimen.tsx` shows the core's SVG, sanitised by
  `src/specimen/svg.ts`.

## Running

From the repository root: `make web-test` (lint, build, unit tests) and
`make web-e2e` (Playwright on Chromium, WebKit and Firefox, against `vite
preview` on port 4183). `pnpm icons` renders `public/icons/` from
`site/assets/airframe-mark.svg`.

Performance browser cases carry `@performance`. `pnpm e2e` first runs the
functional and accessibility suite, then runs performance cases with one
worker. Both phases retain the production build and CSP. This separates
timing measurements from concurrent axe scans without changing the
thresholds or retry policy (#211). Run the command in this directory.


Browser and native editor gates share `127.0.0.1:43897` across the three tools
and their worktrees. Updated gates register in arrival order under
`~/.cache/uijig/browser-queue-v1/<port>`. A delayed older registered waiter keeps
its turn; nested commands verify and inherit their parent's lease. Mixed legacy
gates still exclude one another, but do not participate in ordered admission.

Let an owner finish, or normally interrupt a job you own. Never change the port
to run overlapping suites, or delete a live waiter's registration. Dead process
registrations are reclaimed automatically; malformed entries report their exact
file and recovery instructions. Cleanup closes only that gate's owned identity
connections, so an idle observer cannot keep a completed command alive. This is
coordination, not supervision of SIGKILL-orphaned children.

`make browser-gate-check` runs the process regressions and the queue module's
95% line coverage floor. The same command runs in the existing macOS, Linux and
Windows CI jobs without building the GUI or installing web dependencies.

`AIRFRAME_E2E_PORT` selects a preview server; it does not change the shared resource gate.
