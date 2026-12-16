# Declare Starboard Widget… verification

Part of #197. Puts `airframe widget declare` in the app's Project menu.

## What changed

- `internal/widget/plan.go`: `Plan` is the declaration the CLI already made (declare, format the token file, write the component, reload the project over the changed files, check tokens), moved out of `internal/cli/widget.go` so the CLI and the wasm bridge share it. `Refused` is true when the project would not load or would have an error.
- The wasm bridge has `declareWidget`. Starboard's files are not among the project's, so the first calls name each file core needs (`starboard.yaml`, then its screens file); with them it lists the widgets, and with an id it returns the files, the minted tokens and the diagnostics.
- The app's dialog lists the widgets, shows what declaring one would mint, and saves through `applyEdit`, which recomputes from the files as they are at save time. It refuses a declaration that would leave errors and names the first.

## Checked

- Go: `internal/widget` (`TestPlan`, `TestRefused`), the CLI widget tests unchanged and passing after the move, bridge `TestDeclareWidget`.
- web/core: the client's result for the minimal fixture matches `airframe widget declare` byte for byte (55 tests).
- App: `test/unit/widget-declare.test.ts` covers reading Starboard files by `read` and by `readAll`, a missing file, a repeated ask, the changed-file set, refusal messages and the notice; the shell-adapter test covers the menu entry (621 tests). `pnpm lint` is clean.

## Not verified

- The dialog was not opened in a browser or the desktop app by hand, and no e2e test drives it.
- A Starboard project outside the Airframe project's folder (the CLI's `--starboard` flag) is not reachable from the app; the dialog reads the one in the same folder.
- The desktop app's write guard for files outside the content folder was not exercised with a widget whose component path lies outside it.
