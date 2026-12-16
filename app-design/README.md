# app-design: the shared app chrome

A standalone Airframe project that holds the neutral, native-feeling chrome
shared by the Starboard, Gantry and Airframe desktop and web apps: system
greys in light and dark, the system font stack, the type, spacing, radius and
control-size scales, and the control components (button, segmented control,
search field, select, source-list row, toolbar, sidebar, inspector form row
and group box).

Structural chrome is achromatic. Browser and editor integrations keep the
original light and dark roles. The desktop shell reads the `suite-*` roles
for its dark stage and the two workspace bars. Desktop uses colour for
16 px app glyphs, semantic status, and canvas focus and callouts. The app's
full brand header lives on the start screen. User content keeps its own
palette.

This folder is three bases in one. It is an **Airframe** base (the tokens,
components and invariants below), a **Gantry** base (the suite's `chrome-*`
rulings, in `docs/design/rulings/`) and a **Starboard** base (the shared
shell widgets, in `screens.yaml`). Each app extends each of the three with
the same `path: app-design`, so the chrome's tokens, the rulings that say how
it behaves and the widgets that draw it are written once.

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
| `design-system/tokens/desktop.tokens.json` | Desktop surfaces, text, status, app glyphs, canvas focus, neutral backdrops and bar heights |
| `design-system/tokens/component.tokens.json` | Each component's own sizes and colours |
| `design-system/themes/` | The dark appearance and the macOS overlay title bar |
| `design-system/components/` | The component inventory; each cites a `chrome-*` ruling |
| `design-system/invariants.yaml` | Label contrast of at least 4.5:1 on every chrome surface in both appearances, including the translucent fills stacked over them (a selected or hovered row over the sidebar, a hovered or pressed toolbar button), status text at 4.5:1 on window and sidebar and on `fill-quiet` over either, the status glyphs and neutral accent at 3:1, no hue outside the status colours, and the control-height floor |
| `design-system/retired.yaml` | The old per-app brand hues and self-hosted fonts, so they can't come back in an app. This project has no consumers, so its own lint searches none of these spellings (`retired-used` notes them n/a); each app's lint searches its own code for them |
| `design-system/widgets/` | The tokens of the shared shell widgets (`button`, `group-box`, `inspector-form`, `right-pane`, `segmented`, `sidebar`, `source-list`, `window-toolbar`), one per style pick, as `airframe widget declare` writes them |
| `dist/chrome.tokens.css`, `dist/chrome.tokens.json` | The generated CSS and JSON contract, which prove the base builds; `starboard.yaml` links the JSON. Apps generate their own. |
| `gantry.yaml`, `docs/design/rulings/` | The suite's chrome rulings, which every app follows: the brand header and desktop app glyphs, achromatic chrome, no footer, the version in About, system fonts, and the toolbar, sidebar, source list, inspector form, push button, segmented control, search field, select and group box. `docs/design/generated/` is `gantry generate`'s. `base: true` in `gantry.yaml` makes it a Gantry base: the assertions name each app's own tests, so Gantry checks only their shape here, and each app's `gantry lint` resolves them against its tests |
| `starboard.yaml`, `screens.yaml` | The shared shell widgets, under `widgets:`: `button`, `group-box`, `inspector-form`, `right-pane`, `segmented`, `sidebar` and `source-list`. Their style picks name the tokens in `design-system/widgets/` |

## How to change it

Edit the token files (or use `airframe` with `--root app-design`), then run:

```sh
airframe --root app-design fmt
airframe --root app-design lint
airframe --root app-design build
```

A ruling changes in `docs/design/rulings/` (then `gantry --dir app-design
generate`), and a widget in `screens.yaml`. If a widget's style picks
change, run, from the repository's root,
`airframe --root app-design widget declare <id> --from-starboard app-design`
and `airframe --root app-design build`. Then:

```sh
gantry --dir app-design lint --strict
starboard --dir app-design lint --strict
```

`make design-check` lints this project, as Airframe, Gantry and Starboard
see it, together with the repository's own. A change reaches an app only
when that app moves its pin (`airframe extends update`, `gantry extends
update`, `starboard extends update`). `airframe extends diff` shows what
changed and which of the app's reads it affects.

### What stays in each app

Each app keeps what is its own: its brand (the `brand-header` widget and its
tokens, and the brand tokens), its `window-toolbar` widget (its own views,
links and About item; the toolbar's tokens are here), its own rulings (such
as the website's `site-entry`, and the screen editor's `chrome-library` in
Starboard, with its `library` widget), and its screens and flows. An app
that rules a shared pattern differently lists it under its `extends`
block's `overrides` (Gantry rulings, Starboard widgets) or `exempt` (Gantry
rulings), with the reason.
