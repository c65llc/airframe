---
id: chrome-brand-on-start-only
noun: Brand on the start screen only
status: ruled
owner: system
cells:
  web: "The start screen shows the full brand header. Desktop project windows use compact app glyphs with names in the suite switcher and command palette. Close Project (Shift+Cmd+W) returns to the start screen."
assertions:
  - kind: ui-test
    ref: "the start screen alone shows the app's icon, name and tagline"
    platform: web
  - kind: ui-test
    ref: "Close Project, in the project menu, goes back to the start screen"
    platform: web
amendments:
  - date: "2026-12-15"
    summary: Allow compact app identity glyphs and names for suite navigation.
    change: answer
    replaces: none
---

The project name anchors the workspace bar. The full icon, wordmark, and tagline belong to the start screen.
