# A base design system

This is an Airframe **base project**: the tokens, modes and invariants that
several apps share. Each app extends it, pinned at a commit, and adds only
what is its own. Nothing here is read by app code directly, so no platform
declares `consumers`.

## What is here

| Path | What it holds |
| --- | --- |
| `airframe.yaml` | The modes every app inherits (`appearance`, `density`) and one css platform, whose output only proves the base builds |
| `design-system/tokens/primitive.tokens.json` | The raw scales: greys, the amber accent, spacing, fonts, motion |
| `design-system/tokens/semantic.tokens.json` | The roles apps read (`surface`, `ink`, `border`, `accent`, `gap-sm`, …) |
| `design-system/themes/dark.tokens.json` | The dark appearance |
| `design-system/invariants.yaml` | Rules every app is held to, on the final values: `ink` on `surface` at 4.5:1 in both appearances, and the accent's hue the same in both |
| `dist/tokens.css` | The generated CSS. Apps generate their own. |

Add a `design-system/retired.yaml` for treatments apps must not bring back,
and `design-system/components/<id>.yaml` for components the apps share
(`shared: true`, or owners each app names). This project has no consumers,
so its own lint searches no retired spellings: each app's lint searches its
own code for them.

## How an app extends it

In the app's `airframe.yaml`, pin this repository at a full commit:

```yaml
extends:
  name: my-base                    # what the app calls this base
  repo: https://example.com/org/design.git
  commit: <a full commit SHA>      # airframe extends update moves it
  # path: design                   # when this project is in a folder of its repo
  overrides:
    - token: accent
      reason: The app's brand accent.
```

The app inherits the modes above (it may restate one only to spell it for
the web its own way), reads every token here, and must hold the invariants.
A token is **locked** unless it says `overridable: true`; here only
`accent` is, and an app that changes it lists it under `extends.overrides`
with a reason and declares its own value. Platforms are not inherited: each
app declares its own, with its `consumers`, and `airframe build` there
writes that app's outputs and `airframe.lock.json`.

## How to change it

Edit the token files, then run:

```sh
airframe fmt
airframe lint
airframe build
```

A change reaches an app only when that app moves its pin:
`airframe extends diff` shows what changed and which of the app's reads it
affects, and `airframe extends update` moves the pin (with `--path` when
this project moves to another folder of its repository). See
docs/guides/extends.md in the Airframe repository.
