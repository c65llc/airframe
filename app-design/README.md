# app-design: the shared app chrome

A standalone Airframe project that holds the neutral, native-feeling chrome
shared by the Starboard, Gantry and Airframe desktop and web apps: system
greys in light and dark, the system font stack, the type, spacing, radius and
control-size scales, and the control components (button, segmented control,
search field, select, source-list row, toolbar, sidebar, inspector form row
and group box).

The chrome carries **no colour accent**. The primary button is near-black in
light and near-white in dark, selection and focus are grey, and links are
underlined text. Only the error and warning glyphs, and error and warning
text (`status-error-text`, `status-warn-text`, which hold 4.5:1 where the
glyph colours do not), have a hue. Brand identity
(app icon, name and tagline) is not here: it appears only on each app's start
screen, and each app adds it as its own tokens.

## Who extends it

Each app's `airframe.yaml` extends this project, pinned at a full commit
(`extends: {name: app-design, repo: …, commit: …, path: app-design}`).
Then each app's `airframe build` emits that app's `chrome.css`. An app
inherits this project's mode axes (`appearance`, `density`, `titlebar`). The
base's components are read as the app's defaults; an app adds a
`components/<id>.yaml` only to name its own owners and implementations for
a component it builds (see Base components in docs/guides/extends.md). Most apps exclude the primitives
from their output (`tokens: {exclude: [gray-*, black-*, white-*, red-*,
orange-*, amber-*, dim-*, elevation-*, font-system-*, weight-[0-9]*,
ratio-*]}`), which inlines their values. Platforms are not inherited, so
an app that wants each appearance's `color-scheme` in its CSS declares it on
its own css platform, as this project does:

```yaml
options:
  declarations:
    base: {color-scheme: light}
    "appearance:dark": {color-scheme: dark}
```

That replaces any hand-written `color-scheme` rules for `:root`,
`[data-theme]` and `prefers-color-scheme`.

Only `sidebar-w` and `pane-w` are `overridable`. Every colour is locked.

## What is here

| Path | What it holds |
| --- | --- |
| `airframe.yaml` | The modes: `appearance` (light, dark: `prefers-color-scheme` or `data-theme`), `density` (standard, touch: `data-density` or `pointer: coarse`), `titlebar` (standard, mac-overlay: `data-chrome`) |
| `design-system/tokens/primitive.tokens.json` | Zero-chroma greys, black and white alphas, the status reds and ambers, dimensions, font stacks, weights and shadows |
| `design-system/tokens/semantic.tokens.json` | The roles the apps read, named as in the chrome stylesheet (`bg-window`, `label-secondary`, `fill-selected`, `accent`, `control-h`, …) |
| `design-system/tokens/component.tokens.json` | Each component's own sizes and colours |
| `design-system/themes/` | The dark appearance and the macOS overlay title bar |
| `design-system/components/` | The component inventory; each cites a `chrome-*` ruling |
| `design-system/invariants.yaml` | Label contrast of at least 4.5:1 on every chrome surface in both appearances, including the translucent fills stacked over them (a selected or hovered row over the sidebar, a hovered or pressed toolbar button), status text at 4.5:1 on window and sidebar and on `fill-quiet` over either, the status glyphs and neutral accent at 3:1, no hue outside the status colours, and the control-height floor |
| `design-system/retired.yaml` | The old per-app brand hues and self-hosted fonts, so they can't come back in an app. This project has no consumers, so its own lint searches none of these spellings (`retired-used` notes them n/a); each app's lint searches its own code for them |
| `dist/chrome.tokens.css` | The generated CSS, which proves the base builds. Apps generate their own. |

## How to change it

Edit the token files (or use `airframe` with `--root app-design`), then run:

```sh
airframe --root app-design fmt
airframe --root app-design lint
airframe --root app-design build
```

`make design-check` lints this project together with the repository's own.
A change reaches an app only when that app moves its pin
(`airframe extends update`). `airframe extends diff` shows what changed and
which of the app's reads it affects.
