# @c65llc/airframe-desktop

Airframe's desktop app: a [Tauri v2](https://v2.tauri.app) window around the
PWA (`web/app`), for macOS, Windows and Linux. It gives every platform,
Safari's and Firefox's users included, in-place editing through native file
access confined to the project folder the user opened. Ported from
Gantry's desktop app (`c65llc/gantry`, `web/desktop`), its sibling.

## How it fits together

- **The page is the PWA's own build.** `make desktop-app` builds
  `web/app/dist-desktop` (`AIRFRAME_DESKTOP=1`: no source maps, build
  manifest or service worker), and Tauri embeds it, serving it under the
  `/app/` base the build expects (`PwaAssets` in `src-tauri/src/main.rs`),
  without the web deployment's CSP meta tag: the policy is
  `tauri.conf.json`'s, the PWA's own plus IPC. The service worker is not
  registered in the app (`web/app/src/pwa.ts`).
- **The `desktop` host** (`web/app/src/host/desktop.ts`), chosen by
  feature detection (Tauri's own global), reads and writes through the Rust
  commands; `desktop-messages.ts` guards every argument and answer. Core
  runs in the page's worker, as in the PWA: scope, lint, edit, build and
  diff are all the wasm core's.
- **Rust** (`src-tauri/src/`) does file I/O, watching, windowing,
  updates (`update.rs`) and the command line tools (`cli.rs`), the agent
  panel's provider requests (`agent.rs`) and its local agent (`acp.rs`), and
  nothing else.
  - `agent.rs`: the agent panel's provider keys, in the OS keychain
    (`keyring`), and its requests: the page sends each without a key, and
    Rust adds the key saved for that origin and sends it with `reqwest`.
    Only the provider's own API path and three page headers are allowed,
    over https or to this machine, so the page can't send a key elsewhere.
  - `acp.rs`: the agent panel's local agent: a preset (Claude Code, Codex,
    Gemini CLI) or the command the user typed, kept in the app's config
    folder and never read from a project, run through the login shell in
    the project's folder. Rust is its Agent Client Protocol client (JSON
    lines on stdio), offers it no file system or terminal, hands it the
    bundled `airframe` CLI as its MCP server, and passes its progress and
    permission requests to the page (agent-update, agent-permission,
    agent-exit).
  - `confine.rs`: the one guard every path goes through. A path is
    project-relative, written with `/`; `..`, absolute paths, backslashes,
    drive and verbatim prefixes, symbolic links that lead out of the root,
    and anything in a `.git` folder (in any case) are refused.
  - `fsops.rs`: walk, read, stat and atomic writes (a temporary file
    beside the target, synced, then renamed). Nothing is ever deleted.
  - `recents.rs`: the ten most recent checkouts, in
    `<config dir>/airframe/recents.json`.
  - `watch.rs`: the watcher, on `notify`, for the root the window has
    open. It emits `files-changed {rootId, paths, truncated}` after 300 ms
    of quiet (at least every 2 s while changes keep coming) for paths in
    the project's scope alone, which the page sends after each read
    (`set_scope`: the folders core.scope walks and the files it names),
    passing over `.git`, `node_modules` and the paths the app's own write
    just wrote. On Linux it registers folder by folder, so `.git` and
    `node_modules` are never watched at all.
  - `menu.rs`: the native menu, laid out by the menu module shared from
    [tarmac](https://github.com/c65llc/tarmac) as in Starboard and Gantry
    (docs/guides/desktop.md, Menus): on macOS the Airframe menu (About,
    **Check for Updates…**, Settings…, **Install Command Line Tools…**),
    File (Open Folder…, Open Recent, Close Project), Edit, View, Project,
    Window and Help; on Windows and Linux no app menu, with Settings… and
    Quit in File and the app menu's other entries in Help. View and
    Project hold the page's own commands (the views, the panes, Format
    Files, Build Outputs), which the page sends with `menu_commands`; one
    chosen sends the page `menu-command` with its id. Open Folder… and
    Open Recent send `menu-open`, and Close Project `menu-close`. About is
    the native About panel, with the version, copyright, license and
    website: the window itself shows no version.
  - `main.rs`: on macOS the window has the overlay title bar (the traffic
    lights over the page's toolbar, which is the drag region; the page
    sets `data-chrome="mac-overlay"` to leave room for them).
  - `update.rs`: updates (`tauri-plugin-updater`), through the updater the
    three uijig desktop apps share, `tarmac_desktop::update` from
    [tarmac](https://github.com/c65llc/tarmac) (pinned in `Cargo.toml`);
    this file gives it only the app's name, menu wording, releases page and
    opt-out variable. At launch, and from the
    menu's **Check for Updates…**, it reads the newest release's `latest.json` on
    GitHub and, if it names a newer version, asks in a native dialog before
    downloading anything. The download is kept only if its signature
    checks against the public key in `tauri.conf.json` and names that
    version (`requireSignedVersion`). A second dialog then asks to restart, saying to save
    unsaved work first, as quitting would; only then is it installed and
    the app restarted. The check times out after 30 s and the download
    after 15 min. On Windows the
    install is the release's own NSIS setup. The page has no part in it:
    no command, event or permission. Development builds (`0.0.0…`) and
    Linux builds other than the AppImage do not check, and
    `AIRFRAME_NO_UPDATE_CHECK=1` turns the launch check off. The signing
    side is in `docs/releasing.md` (Desktop updates).
  - `cli.rs`: the menu's **Install Command Line Tools…**. The app carries
    the `airframe` CLI beside its own executable (`bundle.externalBin`,
    built by `make desktop-cli` into `src-tauri/binaries/`, named for the
    Rust target triple as Tauri expects). On macOS it links
    `/usr/local/bin/airframe` to it, asking for an administrator's password
    through `osascript` only when the user cannot write there; an app run
    from the disk image or translocated is asked to move to Applications
    first. On Windows it copies it to `%LOCALAPPDATA%\uijig\bin` and adds
    that folder to the user's PATH with PowerShell (the folder passed in an
    environment variable); on Linux it copies it to `~/.local/bin`. A copy
    is noted in `<config dir>/airframe/cli-installed` and replaced at each
    launch when the app carries a different one. Anything at the target
    the app did not install is replaced only when the user confirms. The
    page has no part in it.
  - `main.rs`: the commands, and the window's navigation guard: it may
    go to the app's own origin alone (`tauri://localhost`,
    `http(s)://tauri.localhost`, a debug build's dev URL), so it never
    leaves its page; the page shows links to the web as text
    (`web/app/src/components/ExternalLink.tsx`). A page names a root only by the id
    `open_dialog` (the native folder dialog) or `open_recent` (a path
    already in the recents) gave it.
- On `files-changed`, the page stats what it has read and reloads, and so
  lints again, when one moved; a file it had not read that is there now (a
  new token file) reloads the project. The window regaining focus asks
  Rust for the same check (`refresh`).

## Commands

From the repository root:

- `make desktop-test`: builds the PWA, then runs `cargo test` and `cargo
  clippy` here and the desktop host's Vitest in `web/app`.
- `make desktop-bundle BUNDLES=dmg|nsis|appimage VERSION=x.y.z`: one
  bundle for this OS (`pnpm tauri build`), unsigned.
  `scripts/check-desktop-bundles.sh` checks the page it embeds (`--app`:
  the app and the core, and no source map, manifest, service worker or e2e
  hook), the app it wraps (`--exe`: the same, by the paths the binary
  embeds), and the bundles a release attaches (by name).

Every crate is pinned exactly (`=x.y.z`) and locked in the committed
`Cargo.lock`, each version published at least three days before it was
added; the only Tauri plugins are `tauri-plugin-dialog` and
`tauri-plugin-updater`.
