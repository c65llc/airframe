# VS Code token panel: design

- **Issue:** #48 (vscode: a panel reusing the PWA's views)
- **Date:** 2026-11-29
- **Status:** approved 2026-11-29

## Intent

Someone working in VS Code on a project's tokens, or on code that reads
them, wants to **browse the tokens and check contrast without leaving the
editor, and tweak a token when something is off**. Today that means
switching to the PWA or the desktop app (`airframe.openApp` opens the
hosted PWA in a browser). The panel brings the part of the app they use
for that into the editor, as an editor companion rather than a second full
app.

Success: from a file in an Airframe project, one command (or a link in a
token hover) opens a panel beside the editor showing that project's
tokens; the contrast view is a click away; editing a token's value there
leaves the token file and every build output updated as unsaved changes
the user reviews, saves or undoes like any other edit.

## Goals

- Show web/app's **Tokens** view, **Contrast** view and **token edit**
  form (`#/tokens/<name>/edit`) for the project of the active editor's
  file, in a webview panel.
- What the panel shows is what the editor holds: unsaved buffers count,
  as they already do for the extension's diagnostics.
- A token edit applies as **one `WorkspaceEdit`** carrying the token
  source file(s) **and every regenerated build output** (the edit's
  `files` and `generated`, as `tokenSet` returns them), left unsaved.
- One core: the panel uses the extension's existing core session for the
  project; the webview compiles no WebAssembly.

## Non-goals

- Components, component edit, usages, specimen, diff and the lint panel.
  Usages and findings already reach the editor through the extension's
  diagnostics and hovers; components and specimen are review work the PWA
  and desktop app cover. The embed build includes only what the three
  views need.
- Opening a folder, the bundled example, downloads, the service worker
  and anything else the PWA does to reach files: the extension supplies
  the project.
- A sidebar (WebviewView) form of the panel.
- Saving. The panel never saves an edited file; the user does. (A new
  output file is created empty on disk by the edit; see Applying an edit.)

## Anti-goals (a failure even if it works)

- The panel and the editor's diagnostics disagree about the project (two
  cores, or the panel reading the disk while the editor holds unsaved
  text).
- A panel edit changes a file the preview did not list, overwrites text
  that changed since the edit was previewed, or deletes anything.
- The webview can make the extension run an arbitrary core call, touch a
  path outside the project, or load anything but its own bundle.

## Constraints

- Logic stays in the core (Go/wasm); TypeScript does I/O and UI only. The
  panel adds no token logic.
- web/app's views are reused, not forked: the embed build swaps
  modules (core, host, channel) the way Gantry's `vite.config.embed.ts`
  does, and the views stay as they are.
- Strict CSP: `default-src 'none'`, the bundle's script by nonce, its
  styles and fonts from `webview.cspSource`, no `wasm-unsafe-eval`, no
  network.
- Every message from the webview is checked before anything acts on it
  (shape, ids, paths with `checkPath`, size caps), as Gantry's
  `checkToExtension` does.
- Airframe never deletes a file; a write that would is refused, as the
  app's hosts refuse it (`DeletionRefusedError`).
- Works in multi-root workspaces and with several Airframe projects in
  one folder: the extension's `projects.ts` already maps a file to its
  project and owns one core session per project.

## Approaches considered

1. **The panel uses the extension's core** (Gantry's record-panel
   pattern). The webview loads an embed build of web/app; every file read,
   write and core call is a message the extension checks and answers from
   the project's `WorkspaceHost` and core session. *Chosen.* One core, so
   the panel and diagnostics agree; Gantry has already settled the CSP,
   nonce, message checking and write path. Cost: a message protocol for
   Airframe's core calls.
2. **The panel runs its own core.** The webview loads `airframe.wasm` in a
   worker like the PWA; the extension only serves files and applies
   writes. Smaller protocol, but a second ~10 MB wasm per panel, a window
   where it disagrees with the editor's diagnostics, and a CSP that must
   allow wasm, which the issue rules out.
3. **Native VS Code UI** (tree views, quick picks). Reuses none of the
   app; a contrast grid does not fit a tree. Dropped.

## Decisions made with the maintainer

- Scope: Tokens, Contrast, token edit (above).
- A tweak writes the token source **and the regenerated outputs** in one
  `WorkspaceEdit`, unsaved (option B), so the project is never left with
  stale outputs between a tweak and a build.
- Approach 1.

## Design

### Pieces

| Where | What |
| --- | --- |
| `web/app/vite.config.embed.ts` | A second Vite build into `web/app/dist-embed/` with fixed names (`embed.js`, `embed.css`), entry `src/embed.tsx`, aliasing `src/core.ts` to `src/embed/core.ts`. No service worker, no `core/` assets. |
| `web/app/src/embed.tsx` | Mounts the app's shell with only the Tokens, Contrast and token-edit routes, reading its `EmbedConfig` (project name, view) from the page. Header: project name and the three-way nav; no Open, no example, no version/download UI. |
| `web/app/src/embed/channel.ts` | The webview end of the message channel over `acquireVsCodeApi()`: request ids, replies, `reload`. |
| `web/app/src/embed/core.ts` | `getCore()` returning an `AirframeCore` whose allowed methods are messages over the channel; any other method throws. |
| `web/app/src/host/vscode.ts` | `VscodeHost implements Host` (`kind: "vscode"`, `canWrite: true`): `readAll`, `stat`, `write` as messages. Add `"vscode"` to `Host["kind"]`. |
| `web/app/src/host/vscode-messages.ts` | The protocol's types, the `CORE_FNS` allowlist, caps, and the guards both ends use (`checkToExtension`, `checkFromExtension`). Shared, like `desktop-messages.ts`. |
| `web/vscode/src/panel.ts` | The panel: create/reveal, page HTML with CSP and nonce, message handling, follow the active editor, reload on change, apply writes. |
| `web/vscode/esbuild.mjs`, `.vscodeignore`, `scripts/check-vsix.sh` | Run the embed build, copy `dist-embed/` into the extension, ship it in the `.vsix`, and check the `.vsix` carries it. |
| `web/vscode/package.json`, `commands.ts` | Command `airframe.showTokens` ("Airframe: Show Tokens"); the token hover gains an "Open in the token panel" link to `#/tokens/<name>`. |

### Protocol (webview ↔ extension)

Requests (`ToExtension`, each with an `id`; the extension replies
`{type: "reply", id, ok, value | error, name}`):

- `readAll` → the project's files from `WorkspaceHost.readAll()` (buffers
  over disk), plus the stamps the write check needs.
- `stat {path}` → the file's stamp, or null.
- `core {fn, args}` → runs `fn` on the project's existing core session.
  `fn` must be in `CORE_FNS`: the calls the three views and the app state
  they mount actually make. As of main that is `values`, `matrix`,
  `tokenSet`, `lint`, and whatever the colour picker and form use (the
  builder confirms by tracing the embed bundle's imports; `scope` is not
  needed, the extension selects files itself). Args are checked per fn;
  the `files` argument is capped (`MAX_CORE_CHARS`).
- Core calls carry no files: the extension runs each on the project's
  current files (buffers over disk). When the call is `tokenSet`, it also
  holds the result, with the base text of each source it edits, as the
  panel's one pending edit.
- `write {changes}` → applies the pending edit (below), and only if
  `changes` is exactly that held result. The page's text is never
  written unless the extension's own core produced it, as Gantry's panel
  does (`PendingEdits`, `confine`).
- `usages {token}` → runs the extension's existing Usages command
  (`USAGES_COMMAND`) for that token.

Messages from the extension (`FromExtension`): `reload` (the project
changed: a buffer typed in, a file saved or changed on disk; debounced
~300 ms, as Gantry's `RELOAD_DELAY_MS`), and `project {name}` when the
panel switches project.

### Applying an edit (option B)

The app's `EditPage` previews `tokenSet`'s result (each source's diff,
the regenerated outputs listed by path in a folded section) and, on Save,
calls `app.applyRecordEdit(base, run)`, which re-runs the edit on current
files and writes `files` ∪ `generated` through the host. In the embed
build that path is unchanged: the preview's `tokenSet` and Apply's re-run
are core calls the extension answers (holding the result), and the write
is `host.write`, which the extension accepts only when it equals the held
result. `state.ts` and the other hosts need no change beyond an optional
reload notice.

- `base` is each source path's text when the extension computed the held
  result. The extension
  compares it with the current text (buffer, or disk when not open); any
  difference refuses the whole apply with the app's existing "changed
  since the preview read it; reload" outcome. Nothing is partly applied.
  Outputs are not base-checked (they are regenerated, and `WorkspaceHost`
  leaves out outputs over 1 MB, which would otherwise refuse every edit).
- Before building the edit, the extension re-runs `tokenSet` on current
  files and refuses unless the result equals the held one, so what is
  applied is exactly what was previewed.
- Every path written must be one core's `scope` reaches for the project
  (sources and build outputs), confined to the root; anything else is
  refused, so the panel can never write `airframe.yaml` through an edit
  it did not preview, `.vscode/`, `.git/` or anything outside the project.
- The extension builds one `vscode.WorkspaceEdit`: `replace` of the full
  range for each existing file, `createFile` + `insert` for a new output
  (a first build, a newly enabled platform). VS Code creates that file
  empty on disk at once; its content stays unsaved, and undoing the edit
  removes it again, which is the user's undo, not Airframe deleting. A
  `null` value (deletion) is refused before anything is built.
  Paths are confined to the project root (`checkPath`, then resolved
  under the root and checked again after resolution).
- `vscode.workspace.applyEdit(edit)` applies it. Files are **not
  saved**; they show dirty (open or in the background) and the user saves
  (File: Save All), reviews (Source Control or the open editors) or undoes
  them. The panel's own preview, which lists every path, is the review
  step; VS Code's Refactor Preview is not used.
- The button reads "Apply" rather than "Save" in the embed build. The
  status after applying says how many files changed and that they are
  unsaved, and the reload that follows uses an editor-specific notice
  (Gantry's `EDITOR_RELOADED_NOTICE`), not the app's "changed on disk"
  one, so it does not overwrite that status.

### The panel

- `airframe.showTokens` (and the hover link) opens the panel in
  `ViewColumn.Beside`, or reveals it if open. One panel per window.
- It shows the project of the active text editor's file. When the active
  editor moves to a file in another Airframe project it switches (new
  `project` message, then `reload`); when it moves to a file in no
  project, or a non-file editor, it keeps the last project.
- With no Airframe project open, the command says so and opens nothing.
- Links in the reused views to routes the embed leaves out: the token
  inspector's Usages button sends `usages {token}` (the extension's own
  Usages command); a component link is hidden when the host has no
  component route (a host capability, not a fork of the view); the lint
  link is not in the embed header.
- Restricted Mode: the panel works, Apply included. It runs no program
  and saves nothing; edits are the user's click and stay unsaved, as in
  Gantry. The extension's untrusted-workspace capability stays as it is;
  its description changes from "never writes a file itself" to say it
  saves nothing and that panel edits stay unsaved.
- `retainContextWhenHidden` stays off: the page reloads its state when
  shown again, which `reload` already handles.
- The page's HTML: the CSP above, `<script nonce>` for `embed.js`, the
  stylesheet, and the `EmbedConfig` in a `data-` attribute or JSON
  script tag the bundle reads. Theme: the app's tokens follow
  `body.vscode-dark`/`vscode-light`/`vscode-high-contrast` (map to the
  app's existing dark/light handling).

### Tests

- **web/app unit (Vitest):** the message guards accept every valid shape
  and refuse each bad one (unknown type, fn not in `CORE_FNS`, bad path,
  deletion, oversize); `VscodeHost` and the embed core over a fake
  channel.
- **web/vscode integration (VS Code test runner, as the existing suite):**
  open the panel on `testdata` projects; switching active editors
  switches project; a token edit applied through the panel leaves the
  token file and its outputs dirty with the expected text and saves
  nothing (a new output exists on disk empty); an edit whose base changed
  (buffer edited after preview) is refused and changes nothing; an apply
  whose re-run differs from the preview is refused; a disallowed core
  call, an `edit` naming no token, and any write outside scope are
  refused; the Usages button runs the Usages command; Apply works in
  Restricted Mode; unsaved buffer text shows in the
  panel's values.
- **Embed build:** a check that `dist-embed/` contains no wasm, no
  service worker and no route modules beyond the three views (size or
  import-graph assertion, like web/app's budget test), and that the
  `.vsix` carries it.
- **Accessibility:** the embed pages pass the same axe checks the app's
  e2e runs, in light, dark and high-contrast themes.

### Docs

`docs/guides/vscode.md` (or the extension README): the command, the
hover link, what the panel shows, that applying leaves unsaved changes
including outputs.

## Calls made in writing this up (not discussed)

- Outputs count as shown when the preview lists them by path (folded);
  no editor tabs are opened for them and Refactor Preview is not used.
- A new output is created empty on disk by the edit; its text stays
  unsaved.
- The extension runs `tokenSet` itself and applies only its own result,
  limited to files in the project's scope (Gantry's model), rather than
  writing text the page sends.
- The Usages button goes to the extension's Usages command; component
  links are hidden.
- The panel and Apply work in Restricted Mode.
- One panel per window, opened beside the editor, following the active
  file's project.

## Left to the builder

- Exact module boundaries inside web/app for the embed shell (reuse
  `App.tsx` with a route filter, or a small `EmbedApp`), as long as the
  three views and their state are the app's own.
- The final `CORE_FNS` list, by tracing what the embed bundle calls.
- How the hover link is spelled (command URI with arguments, trusted
  only for that command).
- Whether `reload` re-reads all files or the changed ones, as long as the
  panel never shows text older than the editor's.
