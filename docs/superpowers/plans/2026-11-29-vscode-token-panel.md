# VS Code Token Panel Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A webview panel in the VS Code extension showing web/app's Tokens, Contrast and token-edit views for the active file's project, where a token edit applies as one unsaved `WorkspaceEdit` of the token source and its regenerated outputs.

**Architecture:** web/app gains an embed build (`dist-embed/`) whose core and host are message proxies over `acquireVsCodeApi()`; the extension's new `panel.ts` answers them from the project's existing `WorkspaceHost` and core session, and applies only edit results its own core produced. Ported from Gantry's record panel (`~/projects/gantry/web/vscode/src/panel.ts`, `web/app/src/embed*`, `web/app/src/host/vscode*.ts`, `web/app/vite.config.embed.ts`); read those first.

**Tech Stack:** Preact + @preact/signals, Vite, Vitest, Playwright + axe (web/app); VS Code 1.105 extension API, esbuild, @vscode/test-electron (web/vscode).

**Spec:** `docs/superpowers/specs/2026-11-29-vscode-token-panel-design.md`

## Global Constraints

- Logic stays in the core; TS does I/O and UI only. No token logic in the panel.
- web/app's views are reused, not forked; the embed swaps modules (`core.ts` → `embed/core.ts`) as Gantry's `vite.config.embed.ts` does.
- CSP: `default-src 'none'`; `script-src 'nonce-<n>'`; `style-src ${cspSource}`; `font-src ${cspSource}`; `img-src ${cspSource} blob: data:`. No `wasm-unsafe-eval`, no `connect-src`.
- Every webview message is checked (shape, id, `checkPath`, caps) before anything acts on it.
- Airframe never deletes a file: a `null` change is refused.
- The panel never saves a document. New outputs: `createFile` (empty on disk) + `insert`.
- Writes only: exactly an edit result the extension's own core produced and still holds, every path in the project's scope, confined to its root.
- Embed routes: `tokens`, `tokenEdit`, `contrast` only. No wasm, no service worker in `dist-embed/`.
- Command id `airframe.showTokens`, title "Show Tokens" (category "Airframe"); panel view type `airframe.tokens`; one panel per window, `ViewColumn.Beside`.
- Copy: the edit button reads "Apply"; after applying, status "Applied: changed N files. They are unsaved: save them with File: Save All, or undo." Reload notice in the panel: "Reloaded: the editor's files changed".
- Public repo: no private product names, personal paths or emails. Commits end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. Two edits previewed in a row: only the latest held result can be applied; applying the earlier one's changes is refused and writes nothing. (Task 4)
2. The active editor moves to another project between preview and Apply: the apply is refused (the held result belongs to the old project) and nothing is written. (Task 5)
3. The token source is open with unsaved text: the preview is computed on that text, and Apply replaces the buffer; if it was typed in after the preview, Apply is refused. (Task 5)
4. The project disappears while the panel is open (airframe.yaml deleted or folder removed): the panel says there is no project and refuses edits; no exception reaches the user. (Task 5)
5. The panel is hidden and shown again (context not retained): the old pending edit is dropped, and an Apply sent from a stale page is refused. (Task 4)

---

### Task 1: Message protocol and guards

**Files:**
- Create: `web/app/src/host/vscode-messages.ts`
- Test: `web/app/test/unit/vscode-messages.test.ts`

**Interfaces:**
- Produces:
  - `CORE_FNS = ["values", "matrix", "lint", "tokenSet", "gamut"] as const; type CoreFn` (confirm the list in Task 3 by tracing the embed bundle; add any call it makes, never `scope`, `diff`, `componentSet`).
  - `MAX_WRITE_BYTES = 16 * 1024 * 1024` (all files of one write together, UTF-16 length).
  - `interface EmbedConfig { project: string; route: string }`.
  - `type ToExtension = | {type:"readAll"; id} | {type:"stat"; id; path} | {type:"core"; id; fn: CoreFn; args: unknown[]} | {type:"write"; id; changes: Record<string,string>} | {type:"usages"; token: string} | {type:"ready"}`.
  - `type FromExtension = | {type:"reply"; id; ok:true; value:unknown} | {type:"reply"; id; ok:false; error:string; name:string} | {type:"reload"} | {type:"project"; name:string}`.
  - `checkToExtension(msg: unknown): Checked<ToExtension>`, `checkFromExtension(msg: unknown): Checked<FromExtension>`, `type Checked<T> = {ok:true; value:T} | {ok:false; error:string}`.
  - Core `args` never carry files: the extension supplies the project's files. `args` is the call's arguments after `files` (e.g. `tokenSet` → `[{name, set}]`, `values` → `[opts]`).

- [ ] **Step 1: Write the failing tests** in `vscode-messages.test.ts`:
  - `accepts every message shape` — one valid value per `ToExtension` variant round-trips: `expect(checkToExtension(m)).toEqual({ ok: true, value: m })`.
  - `refuses bad messages` — each returns `ok: false` with a non-empty `error`: not an object; unknown `type`; missing/negative/non-integer `id`; `core` with `fn: "scope"`; `core` with `args` not an array; `stat` with `path: "../x"`, `"/abs"`, `"a\\b"`, `""`; `write` with a `null` value (`error` matches `/never deletes/`); `write` over `MAX_WRITE_BYTES`; `write` with a non-string value; `usages` with an empty token.
  - `checks replies` — `checkFromExtension` accepts both reply forms, `reload`, `project`; refuses a reply without `ok` or `id`.
- [ ] **Step 2:** `cd web/app && pnpm vitest run test/unit/vscode-messages.test.ts` → FAIL (module missing).
- [ ] **Step 3: Implement** `vscode-messages.ts`, modelled on Gantry's file of the same name; paths through `checkPath` from `./host.ts`.
- [ ] **Step 4:** same command → PASS.
- [ ] **Step 5: Commit** `feat(app): the VS Code panel's message protocol and its guards`.

### Task 2: Webview side: channel, core proxy, VscodeHost, route availability

**Files:**
- Create: `web/app/src/embed/channel.ts`, `web/app/src/embed/core.ts`, `web/app/src/host/vscode.ts`
- Modify: `web/app/src/host/host.ts` (`Host.kind` adds `"vscode"`; optional `reloadedNotice?: string`; optional `showUsages?(token: string): void`), `web/app/src/state.ts` (use `host.reloadedNotice ?? RELOADED_NOTICE` at line ~175), `web/app/src/router.ts` (route availability), `web/app/src/components/TokenInspector.tsx:82,97`, `web/app/src/views/NotFound.tsx:14`, `web/app/src/components/ViewBoundary.tsx:44`
- Test: `web/app/test/unit/host-vscode.test.ts`, `web/app/test/unit/router.test.ts` (extend), `web/app/test/unit/tokens.test.ts` or a new `token-inspector.test.ts`

**Interfaces:**
- Consumes: Task 1's types and guards.
- Produces:
  - `interface Channel { request<T>(msg: Omit<ToExtension,"id">): Promise<T>; post(msg: ToExtension): void; on(type: "reload" | "project", fn: (m: FromExtension) => void): () => void }`; `getChannel(): Channel` (webview: over `acquireVsCodeApi()` and `window` `message` events, every incoming message through `checkFromExtension`); `createChannel(api: {postMessage(m: unknown): void}, target: EventTarget): Channel` for tests. A refused reply rejects with `Error` whose `name` is the reply's `name`.
  - `vscodeCore(channel: Channel): AirframeCore` — each `CORE_FNS` method sends `{type:"core", fn, args}` dropping its `files` argument; every other method throws `Error("<fn> is not available in the VS Code panel")`; `close()` is a no-op.
  - `class VscodeHost implements Host` — `kind:"vscode"`, `canWrite:true`, `name` from `EmbedConfig.project`, `readAll()`→`readAll`, `stat(p)`→`stat`, `write(changes)` refuses `null` with `DeletionRefusedError` before sending, else `write`; `reloadedNotice = "Reloaded: the editor's files changed"`; `showUsages(t)` posts `usages`.
  - router: `export const availableRoutes = signal<ReadonlySet<RouteName> | null>(null)` (null: all), `routeAvailable(name: RouteName): boolean`.
  - In `embed/core.ts`: `getCore(): AirframeCore` returning one `vscodeCore(getChannel())`.

- [ ] **Step 1: Write failing tests:**
  - `host-vscode.test.ts`, over `createChannel` with a fake api that records posts and lets the test dispatch replies:
    - `readAll sends readAll and returns the reply's files`.
    - `write refuses a deletion without posting` — `await expect(h.write({ a: null })).rejects.toBeInstanceOf(DeletionRefusedError)`; posts length 0.
    - `a refused reply rejects with its name` — reply `{ok:false, error:"x", name:"PanelRefusal"}` → rejection `name === "PanelRefusal"`.
    - `the core proxy drops files` — `vscodeCore(ch).tokenSet({a:"x"}, {name:"gap", set:{}})` posts `{type:"core", fn:"tokenSet", args:[{name:"gap", set:{}}]}`.
    - `other core calls throw` — `expect(() => core.diff({}, {})).toThrow(/not available in the VS Code panel/)`.
    - `an unchecked message is ignored` — dispatching `{type:"reply", id:"x"}` resolves nothing and throws nothing.
  - `router.test.ts`: `routeAvailable` is true for all when `availableRoutes` is null; with `new Set(["tokens","tokenEdit","contrast"])` it is false for `usages`.
  - TokenInspector: with `usages` unavailable and a host with `showUsages`, the Usages control is a button that calls `showUsages("gap")`; with `components` unavailable the component name renders as text, not a link.
  - `state.test.ts`: a reload on a host with `reloadedNotice` sets that notice.
- [ ] **Step 2:** `pnpm vitest run test/unit/host-vscode.test.ts test/unit/router.test.ts test/unit/state.test.ts` → FAIL.
- [ ] **Step 3: Implement.** NotFound and ViewBoundary link to `tokens` instead of `lint` when `lint` is unavailable.
- [ ] **Step 4:** same command, then `pnpm test` → PASS (no regressions in the PWA's tests).
- [ ] **Step 5: Commit** `feat(app): a VS Code host and core over the panel's channel`.

### Task 3: The embed build and shell

**Files:**
- Create: `web/app/vite.config.embed.ts`, `web/app/src/embed.tsx`, `web/app/src/embed/pwa-register.ts` (no-op, as Gantry's)
- Modify: `web/app/package.json` (script `"build:embed": "vite build --config vite.config.embed.ts"`), `web/app/src/edit/EditPage.tsx` (button label and applied status when `app.host.value?.kind === "vscode"`), `web/eslint.config.js` (ignore `**/dist-embed/`)
- Test: `web/app/test/unit/embed-budget.test.ts`

**Interfaces:**
- Consumes: Task 2's `getChannel`, `VscodeHost`, `availableRoutes`, `getCore`.
- Produces: `web/app/dist-embed/embed.js`, `embed.css` (fixed names), `assets/*`; the page reads `EmbedConfig` from `<script type="application/json" id="airframe-embed">` and posts `{type:"ready"}` once mounted.

- [ ] **Step 1: Write the failing test** `embed-budget.test.ts` (skipped with a reason when `dist-embed/` is absent, like `budget.test.ts`):
  - `dist-embed holds no wasm and no service worker` — no file matching `/\.wasm$|sw\.js|workbox/`.
  - `the bundle carries only the three views` — `embed.js` plus chunks contain none of the strings `"Specimen"`, `"componentSet"`, `"diff --format json"` (pick a marker unique to each excluded view; confirm each marker appears in the PWA's `dist/`, so the test cannot pass vacuously).
  - `the bundle calls only CORE_FNS` — every `getCore().<fn>` in the modules the embed graph imports is in `CORE_FNS` (walk Vite's manifest or grep the built chunks for the proxy's method names).
- [ ] **Step 2:** `pnpm build:embed && pnpm vitest run test/unit/embed-budget.test.ts` → FAIL (no config).
- [ ] **Step 3: Implement.** `embed.tsx` sets `availableRoutes` to the three routes, installs `VscodeHost` via the store's open path, renders the app shell with a header holding the project name and nav Tokens · Contrast (no Open, version, download or lint UI), and on `reload` calls the state's reload, on `project` updates the name then reloads. Theme: map `body.vscode-dark` / `vscode-light` / `vscode-high-contrast` to the app's existing theme attribute. EditPage in the embed: button "Apply", status per Global Constraints.
- [ ] **Step 4:** same command → PASS; `pnpm lint && pnpm build` still pass.
- [ ] **Step 5: Commit** `feat(app): build the token views for a VS Code webview into dist-embed`.

### Task 4: The extension's panel core: page, checks, held edits

**Files:**
- Create: `web/vscode/src/panel.ts` (pure parts first)
- Test: `web/vscode/test/unit/panel.test.ts`

**Interfaces:**
- Consumes: Task 1's guards and types; `Project`, `Projects.files(p)` from `projects.ts`.
- Produces:
  - `csp(cspSource: string, nonce: string): string` — exactly the Global Constraints policy.
  - `pageHtml(parts: {cspSource; nonce; script; style; config: EmbedConfig}): string`.
  - `class HeldEdit { hold(project: Project, base: Record<string,string|null>, result: EditResult): void; take(project: Project, changes: Record<string,string>): {base; result} ; clear(): void }` — `take` throws `PanelRefusal` unless the project is the held one and `changes` equals `{...result.files, ...result.generated}` exactly (same keys, same texts); one held edit at a time (a new `hold` replaces it).
  - `inScope(paths: string[], scoped: ReadonlySet<string>): void` — throws `PanelRefusal` naming the first path outside scope.
  - `class PanelRefusal extends Error`.

- [ ] **Step 1: Write failing tests** in `panel.test.ts` (Vitest, no VS Code):
  - `csp is strict` — equals the literal policy string; contains no `wasm`.
  - `the page carries its config inertly` — `pageHtml` with `project: "</script><b>"` produces HTML whose config script contains no raw `</script` and parses back to the same config.
  - `only the held result can be taken` — after `hold(p, base, r)`: `take(p, {...r.files, ...r.generated})` returns it; `take` with one text changed, one key added, one key missing, or another project each throw `PanelRefusal` (Review Focus 1: a second `hold` makes the first result's changes refused).
  - `clear drops the held edit` — after `clear()`, `take` throws (Review Focus 5).
  - `inScope refuses a path outside scope` — `.vscode/settings.json`, `airframe.yaml` when not in the set.
- [ ] **Step 2:** `cd web/vscode && pnpm vitest run test/unit/panel.test.ts` → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4:** same command → PASS.
- [ ] **Step 5: Commit** `feat(vscode): the token panel's page, policy and held edits`.

### Task 5: The panel, wired

**Files:**
- Modify: `web/vscode/src/panel.ts` (the `TokenPanel` class), `web/vscode/src/extension.ts` (register), `web/vscode/src/commands.ts` (`SHOW_TOKENS = "airframe.showTokens"`), `web/vscode/src/card.ts` (hover link "Open in the token panel" → `command:airframe.showTokens?[token]`, added to `isTrusted.enabledCommands`), `web/vscode/package.json` (command, activation, description), `web/vscode/esbuild.mjs` (run `pnpm -F app build:embed`, copy `web/app/dist-embed/` → `dist-embed/`), `web/vscode/.vscodeignore` (`!dist-embed/**`), `scripts/check-vsix.sh` (require `extension/dist-embed/embed.js`)
- Test: `web/vscode/test/integration/suite/panel.test.ts`, `restricted.test.ts` (extend)

**Interfaces:**
- Consumes: Tasks 1–4; `Projects.projectFor(uri)`, `Projects.files(p)`, `Projects.onDidInvalidate`, `p.core` (already `serial`), `p.host`, `USAGES_COMMAND`.
- Produces: `class TokenPanel implements vscode.Disposable { static show(ctx, projects, token?: string): Promise<void> }`; env `AIRFRAME_PANEL_TEST` turns on a test-only message to read the page's status and drive Apply, as Gantry's `PANEL_TEST_ENV`.

Behaviour (from the spec): reveal-or-create beside; project of the active text editor, keep the last one when the editor is in no project; no project at all → `showInformationMessage("No Airframe project is open: open a folder holding airframe.yaml.")` and no panel. `readAll` → `projects.files(p)`; `stat` → host stat; `core` → `p.core[fn](files, ...args)` with the extension's files; for `tokenSet`, record `base` = current text of each `result.files` path and `held.hold(p, base, result)`. `write` → `held.take`, `inScope` against `scope(files)` (files and outputs), re-run `tokenSet` on current files and require an equal result, compare each base path's current text (buffer or disk) with `base`, then one `WorkspaceEdit` (`replace` full range / `createFile`+`insert`), `applyEdit`, reply `{ok:true}`, `held.clear()`, post `reload`. Any refusal replies `ok:false` with `name` `PanelRefusal` and the app's CHANGED copy where the base moved. `usages` → `executeCommand(USAGES_COMMAND, token)`. `onDidInvalidate` for the shown project → debounced (300 ms) `reload`. Switching project or `onDidChangeViewState` to hidden → `held.clear()`. Project gone → post `project` with empty name and refuse all requests with "No Airframe project is open".

- [ ] **Step 1: Write failing integration tests** (`panel.test.ts`, on `test/fixtures` projects used by `tokens.test.ts`):
  - `opens beside and shows the active project` — run `airframe.showTokens`; the test hook reports the page's project name.
  - `applies an edit as unsaved changes` — through the test hook, preview `tokenSet` on a colour token, Apply; the token file and each output are dirty with the result's text; on disk the token file is unchanged; status text equals the Global Constraints copy.
  - `refuses an apply after the source was typed in` — preview, then edit the token buffer, Apply → refused, buffers unchanged (Review Focus 3).
  - `previews on unsaved text` — type a value into the token file without saving; the panel's `values` show it (Review Focus 3).
  - `refuses an apply after switching project` — preview in project A, focus a file in project B, Apply → refused, nothing dirty (Review Focus 2).
  - `survives the project disappearing` — delete the fixture copy's airframe.yaml while open; the page shows no project; Apply refused; no error notification (Review Focus 4).
  - `refuses disallowed messages` — via the test hook post `core` `fn:"diff"` and a `write` with a hand-made change → both `ok:false`.
  - `the Usages button runs the Usages command` — stub-free: assert the Usages quick pick opens (as `tokens.test.ts` checks it).
  - `restricted.test.ts`: the panel opens and Apply works in an untrusted workspace.
- [ ] **Step 2:** `make vscode-test` → the new tests FAIL.
- [ ] **Step 3: Implement.** Extension `package.json` description: replace "never writes a file itself" with "saves nothing itself: edits from the token panel stay unsaved for you to review".
- [ ] **Step 4:** `make vscode-test` → PASS; `make vscode-package && sh scripts/check-vsix.sh` → PASS.
- [ ] **Step 5: Commit** `feat(vscode): Show Tokens opens the token panel beside the editor (#48)`.

### Task 6: Accessibility of the embed pages

**Files:**
- Create: `web/app/e2e/embed.spec.ts`, `web/app/e2e/embed-harness.html` (or a fixture route served by the existing e2e server)
- Modify: `web/app/playwright.config.ts` only if a second web server is needed for `dist-embed/`

**Interfaces:**
- Consumes: Task 3's `dist-embed/`; the e2e `helpers.ts` axe helper.
- Produces: a harness page that defines `acquireVsCodeApi()` and answers the panel's messages from the bundled example project with the PWA's own core (test-only; `createCore` with the PWA's `core/` assets).

- [ ] **Step 1: Write the failing spec:** for each of `#/tokens`, `#/tokens/<a colour>`, `#/tokens/<a colour>/edit`, `#/contrast`, in each of `vscode-light`, `vscode-dark`, `vscode-high-contrast` body classes: axe finds no violations (the app's existing helper), and the CSP from Task 4 is set on the harness with no CSP report.
- [ ] **Step 2:** `pnpm build && pnpm build:embed && pnpm e2e embed.spec.ts` → FAIL (harness missing).
- [ ] **Step 3: Implement** the harness.
- [ ] **Step 4:** same → PASS on Chromium, WebKit, Firefox.
- [ ] **Step 5: Commit** `test(app): the token panel's pages pass axe in every VS Code theme`.

### Task 7: Docs and CI

**Files:**
- Modify: `docs/guides/vscode.md` (or the guide the extension README links), `web/vscode/README.md`, `.github/workflows/ci.yml` (the vscode job builds the embed before packaging, if `make vscode-test` does not already through esbuild)

- [ ] **Step 1:** Document: the Show Tokens command and hover link; what the panel shows; that Apply leaves the token file and outputs unsaved (save with File: Save All, or undo); a new output appears on disk empty until saved; works in Restricted Mode.
- [ ] **Step 2:** `go test ./docs/...` and the guide tests (`pnpm -F app test guide`) → PASS.
- [ ] **Step 3: Commit** `docs: the VS Code token panel`.
- [ ] **Step 4:** Push the branch, open the PR (`Closes #48`), and wait for all CI checks.
