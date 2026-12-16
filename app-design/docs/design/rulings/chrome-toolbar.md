---
id: chrome-toolbar
noun: The window toolbar
status: ruled
owner: system
cells:
  web: "The desktop titlebar hosts the suite switcher and Search or Jump. The workspace bar below it hosts project context and persistence, the active app's views, validation, and Inspector and Agent controls. The browser keeps a single toolbar."
assertions:
  - kind: ui-test
    ref: "the toolbar holds the project menu, the view switcher, problems and the pane toggles"
    platform: web
amendments:
  - date: "2026-12-15"
    summary: Give desktop suite controls and project controls separate bars.
    change: answer
    replaces: none
---

The top bar is the macOS drag region and reserves the traffic inset. The workspace bar keeps project-specific controls aligned across apps.
