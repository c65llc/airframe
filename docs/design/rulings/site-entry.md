---
id: site-entry
noun: Website entry points
status: ruled
owner: system
cells:
  web: Main navigation links to the start guide and web app. Both Get started links go to the start guide. Their minimum heights are 2.75rem in the header and 3.25rem in the hero.
assertions:
  - {kind: ui-test, ref: "the landing page links to the start guide and the web app", platform: web}
  - {kind: ui-test, ref: "Get started links use the button minimum heights", platform: web}
---
Navigation on @screen:site.home links to @screen:site.start and @screen:site.app.
The Get started links use @component:site-button, with
@token:site-button-compact-height in the header and @token:site-button-height in the hero.
