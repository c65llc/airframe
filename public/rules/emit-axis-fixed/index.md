---
title: "emit-axis-fixed"
description: "A native platform emits a token that varies on a build-bound axis it does not fan out over, so it uses the axis's base value. On a tokens-studio platform, a mode set no theme can enable: the values under a combined key such as appearance:dark+density:touch."
---

# emit-axis-fixed

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.3.0">Default severity: <strong>warn</strong> · since v0.3.0</p>

A native platform emits a token that varies on a build-bound axis it does not fan out over, so it uses the axis's base value. On a `tokens-studio` platform, a mode set no theme can enable: the values under a combined key such as `appearance:dark+density:touch`.

## Why

A build-bound axis is chosen when the app is built, not while it runs. A native platform (`swift`, `colorsets`, `kotlin`, `xaml`) builds one output set per value of its `fanOut` axis; any other build-bound axis has no output of its own, so its tokens are resolved at the axis's base value and the other values never reach that platform. That may be what you want (a web-only release channel), but it should be said rather than silently dropped. It fires once per platform and axis, and only when some token the platform emits varies on the axis, directly or through an alias. It is a warning; `--strict` makes it an error.

Tokens Studio enables a token set when any active theme enables it, so a set cannot be on only when two themes, one from each group, are both active. `tokens-studio` writes the combined key's values to a set of their own, listed last in `$metadata.json` for reference, that no theme enables, and says so once per set. Designers see each axis's values on its own.

## Fix

Make the axis the platform's `fanOut` if each value needs its own build, make it `binding: runtime` if the app should switch it live, or keep the tokens that vary on it off the platform with `emit`. If the base value is right for the platform, nothing.

On a `tokens-studio` platform, give the combined value a token of its own (one that varies on a single axis) if designers need it, or keep the token off the platform; otherwise nothing.

## Example

```yaml
modes:
  app:     { values: [drafts, tasks], base: drafts, binding: build }
  channel: { values: [stable, next], base: stable, binding: build }
platforms:
  apple: { emit: [swift], fanOut: app }   # emit-axis-fixed: channel uses stable
```
