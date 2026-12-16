# Desktop extends runs verification

Part of #197. Puts `airframe extends` in the desktop app's Project menu: Base Status…, Check Base for Updates…, Vendor Base… and Update Base….

## What changed

- `web/desktop/src-tauri/src/cli_run.rs` (ported from Gantry's desktop CLI runs): four fixed actions, each one command (`airframe --root <project> extends status | update --dry-run | vendor | update`). `cli_command` builds every run: the bundled CLI, no shell, stdin closed, the project as its folder, its own process group on Unix, `NO_COLOR`, and the login shell's `PATH`. `run` caps each stream at 1 MB, stops a run after 15 minutes (SIGTERM to the group, or `taskkill /T`), kills it after 5 seconds more, and stops reading after a 2-second drain.
- `main.rs` `cli_run` asks in a Rust dialog (Run / Cancel) naming the command and the folder before running. The capability grants `allow-cli-run` to the main window only.
- `acp.rs`: `login_path` (the login shell's PATH) and `end_tree` made public for the run.
- Page: `cli_run` arguments and results are checked in `desktop-messages.ts` (only the four action names pass); `DesktopHost.runCli`; `cli-run.ts` shows the run in `components/CliRun.tsx`, drops a late result (request id) or one from another project, and reads the whole project again after Vendor/Update (a first vendor creates files the app never loaded); Vendor/Update will not start over unsaved changes, and changes made while one runs are kept (only the loaded files are checked then). The menu items show in the desktop app only, enabled when `airframe.yaml` has an `extends` block.

## Checked

- `cargo test`: the 10 `cli_run` tests (fixed commands, argument list, confirm text, missing CLI, output and exit code, 1 MB cut, timeout, a child that holds the output open, a run that ignores SIGTERM, main-window-only ACL) pass; clippy `-D warnings` and fmt are clean. The rest of the crate passes except `git::tests::a_partial_clone…`, which fails in this container because its git refuses the file transport (unrelated, fails on main too).
- App vitest (639): `test/unit/cli-run.test.ts`, `desktop-messages.test.ts` (cli_run arguments/results, Rust's command list), shell-adapter. `pnpm lint` is clean.
- Playwright chromium: `e2e/desktop-cli-run.spec.ts` (3) over the stand-in Rust, plus `desktop.spec.ts`.

## Not verified

- The real desktop app was not run: Rust's dialog, the bundled CLI and a real `extends` fetch against a base repository were not exercised end to end.
- Windows and macOS runs (taskkill, login PATH) were not tried; CI covers the Rust build and tests on those runners.
- The "Allow Git access" setting (airframe#333) is not wired in yet; whichever of the two lands second refuses these runs when git is denied.
