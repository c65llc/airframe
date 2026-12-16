# New Project verification

Part of #197 (`init`: **New Project…**). Adds the core's `scaffold.Init`, the bridge's
`init`, and a New Project dialog in the app (start screen and File menu) that writes
what `airframe init --profile` writes into an empty folder and opens it.

## Verified

- `scaffold.Init` gives each profile's files and their first build; an unknown profile
  names the profiles (`internal/scaffold`). The CLI's `init` writes exactly
  `scaffold.Init`'s files (`internal/cli/init_parity_test.go`).
- Through the real wasm worker, `init` equals file for file what `bin/airframe init`
  writes for both profiles (`web/core/test/core.test.ts`).
- Browser (`test/unit/new-project-folder.test.ts`): the picker opens before the plan is
  made, a folder holding anything (hidden files too, or filled while the plan was made)
  is refused with nothing written, Cancel is not an error, `airframe.yaml` is written
  last and never after a failed write, the message says to delete what was written; the
  plan's paths, size and `airframe.yaml` are checked.
- Desktop page side: `initialize_project` arguments and answers are checked
  (`desktop-messages.test.ts`), `createProject` opens the folder Rust's dialog picked or
  gives null (`host-desktop.test.ts`); the shell offers New Project… only where a folder
  can be written and says why not elsewhere (`shell-adapter.test.ts`).
- Rust (`src/new_project.rs`, 9 tests): only a new project's layout is written, with
  create-new semantics, into an empty folder; a `.git` folder, a non-empty folder, a plan
  without `airframe.yaml` or over the limits are refused before writing; a failed write
  names the file and the cleanup with `airframe.yaml` unwritten; the command is allowed
  only from the main window and local origin. `cargo clippy -D warnings` clean.
- e2e (`e2e/new-project.spec.ts`, Chromium): the dialog passes axe, Shared base writes
  `airframe init --profile base`'s files into a real folder handle (origin-private file
  system) and opens the Tokens view with its lint; a full folder is refused; Cancel
  writes nothing; the dialog closes when a project opens another way; New Project is not
  offered where folders open view only; the desktop path writes `minimal`'s files
  through the Rust stand-in.
- All 641 app unit tests pass; `pnpm lint` (eslint and typecheck) clean.

## Not verified

- The desktop app was not run by hand, so the native folder dialog and the real
  `initialize_project` were exercised only by Rust unit tests and the page's stand-in.
- Firefox and WebKit e2e lanes were not run locally (not installed here; CI runs them).
- One existing desktop test, `git::tests::a_partial_clone_lists_reads_what_it_has_and_names_what_it_lacks`,
  fails in this container (`transport 'file' not allowed`); this change does not touch
  `git.rs`. CI's result stands.
