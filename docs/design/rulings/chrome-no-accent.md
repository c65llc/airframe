---
id: chrome-no-accent
noun: No colour accent in the chrome
status: ruled
owner: system
cells:
  web: "The chrome has no accent hue. The primary button is neutral near-black in light and near-white in dark; selection, focus, the current view and the selected token row are grey; links are underlined. Only the error and warning glyphs are red and amber."
assertions:
  - kind: ui-test
    ref: "the chrome has no colour accent: the primary button, the selection and the focus ring are grey, light and dark"
    platform: web
---

The chrome on @screen:app.open, @screen:app.project-window and @screen:app.tokens reads the app-design base (app-design/ in this repository) through web/app/airframe.yaml, whose chrome-no-hue invariant rejects any hue outside the status colours. A pressed or selected state is a grey fill or a raised segment. The only other colours on screen are the project's own swatches.
