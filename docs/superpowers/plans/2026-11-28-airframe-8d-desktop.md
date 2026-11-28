# Airframe 8d · The Tauri desktop app — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Airframe's desktop app. It wraps the PWA in a native window, with native file access, so Safari and Firefox users can edit in place. It opens a checkout by path, remembers recent checkouts, and re-lints when files change. It adds two things the browser can't do:
- **Diff between git refs.**
- **A colour picker** that writes OKLCH and warns about gamut per platform.

It is packaged as unsigned macOS (Apple silicon), Windows (x64) and Linux (x64) bundles, attached to each release.

**Architecture: port, don't reinvent.** Gantry, the sibling tool at `~/projects/gantry` (repository `c65llc/gantry`, same org and licence), ships the family's desktop pattern in `web/desktop`. It is a Tauri v2 shell around `web/app`'s PWA build. The Rust side does file I/O, folder watching, git reads and windowing only; all logic stays in the wasm core.

Port these with their tests:
- `src-tauri/` (`confine.rs`, `fsops.rs`, `git.rs`, `main.rs`, `recents.rs`, `watch.rs`, `capabilities/`, `tauri.conf.json`, `build.rs`, `Cargo.toml`, `Cargo.lock` regenerated for Airframe's crate);
- `web/desktop/package.json`;
- the desktop host in `web/app`;
- `make desktop-test` / `desktop-bundle`;
- `scripts/check-desktop-bundles.sh`;
- the `ci.yml` `desktop` (three OSes) and `desktop-bundle` jobs, and their place in CI Gate;
- `release.yml`'s bundle attachment;
- `docs/guides/desktop.md`'s structure.

Do not port `intake.rs` (Gantry's capture ingestion) or `tray.rs` (its blocking-defects badge). Airframe has neither feature.

Pin Gantry's exact crate versions and its allowed-crate list (tauri, tauri-build, tauri-plugin-dialog, serde, serde_json, dirs, notify), and its `rust-version`.

**Spec:** `docs/specs/2026-11-27-airframe-design.md` §6.6, which says "Tauri desktop app: the same bundle with native filesystem access, plus a colour picker that writes OKLCH and warns about gamut per platform", and §6.7 item 8.

## Global Constraints

- SPDX headers on every file.
- No logic in Rust or TypeScript beyond I/O and UI. Resolution, gamut, diff and lint all come from the wasm core.
- Every file operation is confined to the opened project root, following Gantry's `confine.rs`: no `..`, no symlinks out of the root, no absolute paths from the web side. Writes happen only on a user action.
- Git is read-only. Run it with no shell, with the scrubbed environment Airframe's `internal/gitfs` uses, and refuse refs that start with `-`. Prefer resolving refs and reading blobs in Rust with the same plumbing `gitfs` uses (`rev-parse --verify --end-of-options`, `ls-tree -z`, `cat-file --batch`).
- No network, telemetry or auto-update. Use the CSP from `web/app`.
- Bundles are unsigned. The guide says how to open an unsigned app on each OS.
- Public repo: no private names, paths or emails, and no Gantry names apart from provenance comments.

## Decisions

### Core addition (Task 1)

The bridge gets a `gamut` function. It takes `{files, color}`, where `color` is any DTCG or CSS colour the core parses. It returns:
- `oklch`: the canonical OKLCH spelling, using `emit.OKLCH`;
- `inSRGB` and `inP3`;
- one row per platform that emits colour: `{platform, format, gamut option, written}`. `written` is the exact value that platform's emitter would write: hex or `color(display-p3 …)` for CSS, P3 components for colorsets, Kotlin `Color(…)`, XAML `#AARRGGBB`. A row also carries `clipped`, true when the value had to be mapped, and `deltaE`, the colour difference between the original and the written value, when it was clipped.

It reuses the emitters' own conversion functions. Add a Go test and a typed web/core wrapper.

### Desktop features (Tasks 2 and 3)

- **Host.** In the Tauri window, `web/app` uses a `desktop` host, ported from Gantry. It is read-write through the Rust commands and is chosen by feature detection.
- **Open view.** In the desktop app, Open gains "Open a folder by path" and "Recent", following Gantry's `recents.rs`.
- **Watch.** `watch.rs` sends change events for files inside the project's scope. The app re-reads them and lints again, debounced.
- **Diff.** In the desktop app, the Diff view gains "Compare git refs": pick a base and a head from the repository's branches and tags, or the working tree. Rust reads each ref's project files as a files map, scoped by the core's `scope`, and hands both maps to `core.diff`.
- **Colour picker.** The token edit form gets a picker for colour tokens, in both the PWA and the desktop app. It writes the `$value` as OKLCH and shows the `gamut` rows, warning for each platform where `clipped` is true and showing the written value and ΔE.

### Packaging (Task 4)

- `make desktop-bundle` builds the bundles.
- CI builds every bundle on pull requests that touch the desktop, plus `check-desktop-bundles.sh`.
- `release.yml` attaches `Airframe_<version>_aarch64.dmg`, `_x64-setup.exe`, `_amd64.AppImage` and `airframe-desktop.sha256`, as Gantry does.

## Review Focus

1. **Confinement.** A web-side request for `../x`, `/etc/hosts`, or a symlink pointing out of the root is refused in Rust. → Task 2, Rust unit tests ported from `confine.rs`.
2. **Git refs.** A ref such as `--output=x`, a tree-ish path, or a ref that doesn't exist is refused. Reading never writes to `.git`. → Task 3, Rust tests with a temp repo.
3. **Gamut.** For an out-of-gamut OKLCH, the picker's per-platform `written` values equal the CLI-built outputs for that token. → Task 1, a Go test across css, colorsets, kotlin and xaml.
4. **Watching.** An external edit re-lints within about a second. Edits outside the scope are ignored, and so is the app's own write. → Task 2 test.
5. **Bundles.** The bundles hold the wasm and the app, and no source maps or dev artifacts. → Task 4, `check-desktop-bundles.sh`.

---

### Task 1: `gamut` in the core
Go tests, the bridge, the core wrapper and test. Commit `feat(core): gamut, what each platform writes for a colour`.

### Task 2: The desktop shell
Port the Rust, the capabilities and the desktop host. Add the Open-by-path and recents, and watching. Write Rust tests, vitest and a smoke test (`tauri` test or `cargo test`, as Gantry does). Commit `feat(desktop): the Tauri shell`.

### Task 3: Git-ref diff and the colour picker
Add Rust git with tests, the Diff refs UI, and the picker in the edit form (PWA and desktop), with vitest and e2e for the picker in the PWA. Commit `feat(desktop): git-ref diff and the OKLCH picker`.

### Task 4: CI, packaging, docs
- CI jobs, `check-desktop-bundles.sh`, release attachment.
- `docs/guides/desktop.md`, with a docs test.
- README and docs_test, marked "(next release)".
- Spec §6.6 and §6.7 item 8, which is then complete.

Commit `feat: the desktop app end to end`.
