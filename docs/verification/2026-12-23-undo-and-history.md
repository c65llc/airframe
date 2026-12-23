# Undo and History verification

- **Date:** 2026-12-23
- **Spec:** ../specs/2026-12-23-undo-and-history.md

| Behaviour | Checked by |
| --- | --- |
| Undo of token, component and shader edits, and of Format and Build | `undo-steps.test.ts`, `undo.test.ts`, `undo.spec.ts` |
| An edit's saved notice offers Undo | `edit.spec.ts`, `picker.spec.ts`, `desktop.spec.ts` |
| A file the app made is deleted only while it holds what the app wrote | the host tests, the desktop app's `cargo test` |
| History lists saves, agents' and other programs' changes | `file-history.test.ts`, `history-panel.test.ts`, tarmac's `history` tests |
| Restore shows the differences, the later changes it replaces and any new errors, and is itself undone | `history-panel.test.ts`, `desktop-edit.test.ts` |
| History is pruned at 30 days and 200 MB, and never stops a save | tarmac's `history` tests |
| What git has of each file, and its versions | tarmac's `kept` tests, `history-panel.test.ts` |

The desktop app was also built and driven on Linux, in a git project: a token
edit saved, named in the Edit menu, undone and redone from the keyboard, and
each of those listed in History.

Not verified: the packaged macOS and Windows windows, including their Edit
menus; History's files on a full or read-only disk; a screen reader; and the
VS Code panel inside a running VS Code, whose git answers are tested against
a stand-in for its Git extension.
