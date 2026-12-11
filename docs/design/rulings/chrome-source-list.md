---
id: chrome-source-list
noun: Source lists
status: ruled
owner: system
cells:
  web: "A view's list of items (token tiers and groups, recent projects) is a source list in the sidebar: rows of the row height, an icon or a status glyph, a one-line or two-line label, and a grey selected row."
assertions:
  - kind: ui-test
    ref: "the sidebar is a source list: the view's navigator, its selected row grey, and it hides and shows"
    platform: web
---

The tiers and groups on @screen:app.tokens and the recent projects on @screen:app.open are source lists.
