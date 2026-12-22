# Third walkthrough review: the app's fixes

- **Related:** #411, #415, #416

A third pass through every Airframe walkthrough found four major and about
twenty minor problems in the app, the CLI's output and the MCP server. This
change answers all of them.

What a person now sees:

- A link to a token, component or rule opens it once the project is read, and
  the tier and group chosen in the sidebar are part of the address.
- The colour picker says how many contrast checks the colour being chosen
  fails, before it is used. Closing it gives focus back to its button.
- A motion token's reduced value sits beside its base one, each with Play.
- A new contrast rule is named by its pair, checks the axes its colours vary
  by, and shows its ratios as they would be.
- A component's tokens are added and removed in one list.
- Removing a mode value or axis says how many tokens still use it.
- A rename starts from the token's own name and place; Undo and Redo sit on
  the message.
- A refusal says "Nothing would be written" and why, and names fields by
  their labels.
- `airframe lint` counts what each rule examined and ends with the totals.
- Setting one mode axis through MCP keeps how the rest of its YAML was written.

Tests: `web/app/e2e/walkthrough-review.spec.ts`,
`web/app/test/unit/{arrival,edit-guidance}.test.ts`, and the changed specs
beside them. Checked by eye in Chromium at 1440, 1100 and 390 px, light and dark.

## Not verified

- WebKit and Firefox locally: CI runs them.
- The desktop app on macOS and Windows. The real Linux build was run (menus, light, dark and small windows, the git compare form); real agent runs and the installer were not.
- A screen reader: roles, names and focus are asserted, but nothing was heard.
