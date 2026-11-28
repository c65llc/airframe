# Airframe 8a · The PWA — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Airframe's local-first web app. It opens a project folder and lets you browse, check and edit the design system with exactly the CLI's results. It runs the Go core compiled to WebAssembly in a worker. Nothing leaves the device: no server, no telemetry, self-hosted fonts.

**Architecture: port, don't reinvent.** Starboard ships this stack in `c65llc/starboard`, the same org and licence. Port its foundation with its tests, changing only what is Starboard-specific:

| Starboard | Airframe |
|---|---|
| `internal/wasmbridge/`, `cmd/starboard-wasm/` | `internal/wasmbridge/`, `cmd/airframe-wasm/` |
| `web/` workspace: package.json, pnpm-lock, eslint, tsconfig.base, `.nvmrc` | `web/` |
| `web/core/` (worker client, protocol, serve, types) | `web/core/` (`@c65llc/airframe-core`) |
| `web/app/src/host/` (fsaccess, readonly, memory, host), `pwa.ts`, `router.ts`, `store.ts`, `state.ts` patterns, `components/{AppHeader,Toasts,Toolbar,SourceEditor}`, `views/{Open,LintPanel,NotFound}` | `web/app/` (`@c65llc/airframe-app`) |
| `Makefile` targets `wasm`, `wasm-vet`, `web-install`, `web-test`, `web-e2e` | `Makefile` (Airframe has none yet, so add these targets) |
| `.github/workflows/ci.yml` `web` job | `ci.yml` `web` job |

Airframe's own bridge functions and views sit on top of that.

**Tech Stack:**
- Go 1.27 (js/wasm) and TypeScript 6.
- The app: Preact 11, `@preact/signals`, Vite 8 with `vite-plugin-pwa`, and CodeMirror 6 (JSON and YAML) for source views.
- Tests: Vitest, plus Playwright with axe for e2e.
- Pin exactly Starboard's versions from `web/app/package.json` and `web/package.json`, and its `packageManager` pin. Add no package Starboard doesn't use, except `@codemirror/lang-json`. Pin its version to match the other `@codemirror` packages' release line, and check it is at least 3 days old.

**Spec:** `docs/specs/2026-11-27-airframe-design.md` §6.6 PWA: "a tier browser with appearances side by side, density columns and an accent-group switcher; a contrast matrix of declared pairs with measured ratios; the component inventory with platform coverage and ruling links; usages per platform; a diff between two refs with swatches". Also "All surfaces share the Go core through its wasm build." and §6.7 item 8.

## Global Constraints

- **Headers:** an SPDX header on every source file, Go and TS: `AGPL-3.0-only`, `Copyright 2026 C65 LLC`.
- **Exact core results:** the app shows what the core computes, through the bridge. There is no second implementation of anything in TypeScript: resolution, lint, contrast and naming all come from the core.
- **Writes:** files are written only through the `Host` and only on a user action. Read-only hosts collect edits for download, as Starboard's do.
- **Accessibility:** axe must be clean on every view. Use semantic tables for matrices. Swatches carry their hex and OKLCH as text, never colour alone.
- **CSP:** apply Starboard's CSP as is, with no inline scripts, and workers under the same header.
- **Public repo:** no private names, paths or emails. No Starboard names in Airframe's UI or code, outside the port provenance comments.

## Decisions this plan makes

### Bridge (Task 1)

`wasmbridge.Names` is `lint`, `format`, `build`, `show`, `find`, `usages`, `canRead`, `matrix`, `components`, `diff`, `specimen`, `tokenSet` and `componentSet`.

**Arguments and results:**
- Every call takes `{"files": {path: content}, …}`, which is the project's files, and loads it with `project.Load` over a MemFS.
- Results reuse `internal/report` and the MCP tool code, so the JSON matches the CLI and MCP byte for byte:

| Function | Result |
|---|---|
| `lint` | the lint JSON report |
| `format` | `{files}`: the formatted files that changed |
| `build` | `{files, diagnostics}`: the outputs |
| `show`, `find`, `usages`, `canRead` | as MCP, but `find`'s `file` is root-relative |
| `diff` | `{base: files, head: files}`, producing tokendiff JSON |
| `specimen` | `{sheet, variant}`, returning the SVG |
| `tokenSet`, `componentSet` | the MCP args minus `baseVersion`, returning `{files, generated, lint, refused?}`. They never write. The app writes. |

**New core functions:**
- `matrix` returns every declared contrast invariant expanded over its contexts. Each entry is `{invariant, fg, bg, context, ratio, min, pass}`, using the lint rule's own evaluation: factor `rules_invariants` so lint and matrix share one function.
- `components` returns every component, with `{id, noun, ruling: {ref, status}, tokens, owners, implementations, hostedBy, consumers}`. This is the same data as `show --component`, for all components.

`rulingref` runs over the same files map when a `gantry.yaml` is in it.

**Errors:** `Call` never panics. Its result is always `{"ok":…}`, as in Starboard. Unknown fields are refused.

### App views (Tasks 3–6)

Routes are hash-based, as Starboard's are:
- `#/` Open
- `#/tokens`
- `#/contrast`
- `#/components`
- `#/components/<id>`
- `#/usages/<token>`
- `#/diff`
- `#/lint`
- `#/specimen`

The header shows the project name, the lint summary (errors and warnings, linking to `#/lint`), the save state for read-only hosts, and the version.

**Open:**
- Opens a folder through the picker (read-write in Chromium) or by drop (read-only).
- Lists recent folders.
- Offers "Explore the example": `testdata/consumers` bundled at build time, in memory.
- Reads every file under the project root that `project.Load` or the consumer scan could need: airframe.yaml, the content root, the consumers globs and `gantry.yaml`. Skip `node_modules`, `.git` and generated outputs above 1 MiB.

**Tokens (the tier browser):**
- Three sections: primitive, semantic and component. Within each, tokens are grouped by their path's first segment.
- Each token has one row. One column per appearance value sits side by side, with a swatch for a colour or a value for anything else.
- If the token varies on density, a group of density columns is added.
- Above the table is a switcher for the build or accent axis (the fan-out or `group: accent` axis values). It changes which value is resolved.
- A search box calls `find`. A "readable by file" field filters with `canRead` and shows its `why`.
- Clicking a row opens an inspector with:
  - `show`'s detail: alias chain, every mode key and its emit names;
  - a link to the token's usages;
  - an Edit button.
- Values come from the core (`show` per token, or a new batch call if needed). Never compute them in TypeScript.

**Contrast:**
- A table from `matrix`: rows are pairs (fg on bg), columns are contexts (appearance by accent value).
- Each cell shows the ratio, with pass or fail by text and icon, and the minimum.
- Filters for failing cells only and by invariant.

**Components:**
- An inventory table: id, noun, ruling ref and status (a link to `#/components/<id>`), and one column per platform with the implementation path, an `n/a` reason, or **missing**, marked by text.
- The detail page shows owned tokens, owners, hosts, consumers per platform with counts, and an Edit button.

**Usages:**
- For one token, from `usages`, grouped by platform: file:line:col, the raw text, how it's reached, and owner or not-owner.
- Also lists the tokens that alias it.

**Diff:**
- Compare the open project with a second folder you open (a checkout of another ref) or an imported `diff --format json` file.
- Shows added, removed, possibly renamed and changed tokens, with before and after swatches per context.
- A browser can't read git refs. Git-ref diff is the CLI's and Tauri's (plan 8c).

**Edit:**
- Forms for a token (`$value`, `$type`, `$description`, tier, density and mode values, emit, retired) and for a component (each field).
- Preview runs `tokenSet` or `componentSet` and shows the unified diff of every changed file, plus the lint delta.
- Save writes the files and the regenerated outputs through the host. A read-only host collects them for download, as Starboard does.
- Before writing, the app re-reads the token's or component's source and compares it with what it read. If it changed, refuse ("changed on disk; reload").

**Specimen:** renders the core's SVGs with a sheet and variant picker. The SVG is sanitised with DOMPurify, as Starboard sanitises its renders.

**Lint:** a panel ported from Starboard. Each finding links to its rule page (`https://airframe.c65llc.com/rules/<id>/`), and to the token or component it names when it names one.

**Brand:**
- `web/app/src/tokens.css` is generated from Airframe's own palette in `site/assets` and `site/style.css`: midnight, accents and fonts.
- Inter and JetBrains Mono are self-hosted from `site/assets`.
- Use the icons from `site/assets`.

### Build and CI (Task 7)

**Makefile targets:**
- `make wasm` builds `web/core/dist/airframe.wasm` and copies the toolchain's `wasm_exec.js`.
- `make web-test` builds and tests the workspace.
- `make web-e2e` runs Playwright against `vite preview`.
- `make wasm-vet`.

**CI:** a `web` job, ported from Starboard's, runs wasm-vet, build, lint, test and e2e on ubuntu.

**Not covered:** the PWA is built but not deployed. Hosting it at `airframe.c65llc.com/app/` is a follow-up issue, because the site is hand-deployed and the plan doesn't touch deployment.

## Review Focus

1. **Results must equal the CLI's.** Contrast ratios, resolved values and lint must match. → Task 1, `TestBridgeMatchesCLI`, comparing each function's JSON with the CLI's `--json` on `testdata/consumers`. Task 4/5 e2e reads one value and one ratio from the page and compares it with the CLI.
2. **A large project.** A project of about 2,000 consumer files and about 600 tokens must open in under 5 s, without the main thread freezing: all core calls run in the worker. → Task 7, a perf e2e on a generated fixture.
3. **Read-only browsers.** Firefox and WebKit must edit, collect the changes and download them, as Starboard does. → Task 6, e2e per browser.
4. **A save that races an external edit** must be refused, not overwrite it. → Task 6, `TestSaveRefusesChangedSource` (vitest with the memory host) and an e2e.
5. **Untrusted content:** token descriptions, component nouns and SVG. They must never execute. Text is rendered as text and the SVG is sanitised. → Task 4/6, an e2e with a `<img onerror>` description and an SVG with `<script>`.

---

### Task 1: The wasm bridge

**Files:** `internal/wasmbridge/` (ported, plus Airframe functions), `cmd/airframe-wasm/`, the `matrix` factoring in `internal/lint`, a `components` report in `internal/report`, and tests.

- [ ] Step 1: Port the bridge tests. Add a test per function and `TestBridgeMatchesCLI`.
- [ ] Step 2: Run them and see them FAIL.
- [ ] Step 3: Implement. Also confirm `GOOS=js GOARCH=wasm go vet ./cmd/airframe-wasm/...` and the build. Report the wasm size.
- [ ] Step 4: Run the suite and see it pass. Lint output must be unchanged after the matrix factoring.
- [ ] Step 5: Commit `feat: the core as WebAssembly, behind a JSON bridge`.

### Task 2: The web workspace and `@c65llc/airframe-core`

**Files:** `web/` (workspace files), `web/core/` (ported client, worker, protocol, serve, types; typed wrappers for every bridge function), tests, and the Makefile targets.

- [ ] Step 1: Port the core tests and add a typed test per function, run in Node with the real wasm.
- [ ] Step 2: Run them and see them FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: `make web-test` passes.
- [ ] Step 5: Commit `feat(web): airframe-core, the worker client`.

### Task 3: The app shell

**Files:** `web/app/` (ported host, pwa, router, store, header, toasts, Open, LintPanel and NotFound; Vite config; CSP; icons; tokens.css; the bundled example), plus vitest and the first e2e (open the example, see the lint summary, offline reload).

- [ ] Step 1: Write the tests and see them FAIL.
- [ ] Step 2: Implement.
- [ ] Step 3: Run them and see them pass.
- [ ] Step 4: Commit `feat(app): the PWA shell`.

### Task 4: Tokens and Specimen

**Files:** `web/app/src/views/{Tokens,Specimen}.tsx`, their components, and tests.

- [ ] Step 1: Write the tests: vitest on the view logic; e2e for appearance and density columns, the accent switcher, find, the "readable by file" filter, the inspector, one value equal to the CLI's, and the specimen picker.
- [ ] Step 2: Run them and see them FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Run them and see them pass.
- [ ] Step 5: Commit `feat(app): the tier browser and specimen`.

### Task 5: Contrast, Components and Usages

**Files:** the three views and their tests.

- [ ] Step 1: Write the tests: e2e checks that one ratio equals the CLI's, the failing-only filter, the coverage table showing **missing**, the component detail page, and usages for a wrapper read.
- [ ] Step 2: Run them and see them FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Run them and see them pass.
- [ ] Step 5: Commit `feat(app): contrast matrix, component inventory and usages`.

### Task 6: Diff and Edit

**Files:** `views/{Diff,TokenEdit,ComponentEdit}.tsx` and their tests.

- [ ] Step 1: Write the tests: an e2e diff against a second folder and an imported JSON; an edit with a preview diff, saved through the memory and fsaccess hosts; read-only download in Firefox and WebKit; `TestSaveRefusesChangedSource`; the untrusted-content e2e.
- [ ] Step 2: Run them and see them FAIL.
- [ ] Step 3: Implement.
- [ ] Step 4: Run them and see them pass.
- [ ] Step 5: Commit `feat(app): diff and editing`.

### Task 7: CI, perf, docs

**Files:**
- the `.github/workflows/ci.yml` `web` job;
- the perf e2e;
- `docs/guides/app.md`: open a project, each view, editing and saving per browser, offline, privacy;
- `README.md` and `docs_test`: the PWA joins the built list as "(next release)", and Planned keeps VS Code and Tauri;
- the spec: §6.6 PWA built, §6.7 item 8 partly done.

- [ ] Step 1: Write the perf e2e and the docs test, and see them FAIL.
- [ ] Step 2: Implement.
- [ ] Step 3: Run `make web-test web-e2e` and `go test ./... && go vet ./... && gofmt -l .`, and see them clean.
- [ ] Step 4: Commit `feat: the PWA end to end`.
- [ ] Step 5: Open the follow-up issue "site: host the PWA at airframe.c65llc.com/app/".
