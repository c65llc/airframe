---
title: Work with appearances and densities
description: See a project's mode axes, read one axis's values and binding, and set a token's value for one appearance or density.
sidebar:
  order: 3
art:
  image: /tutorials/modes/axis.webp
  tools: [airframe]
  alt: "The Modes view with the appearance axis: values light and dark, bound at runtime."
---

A mode axis is a way a token's value can vary: Greenhouse has **appearance** (light and dark) and **density** (compact, standard, relaxed). Each axis is declared once in `airframe.yaml`; each token then says what it is in each mode.

## See the axes

**Modes** lists the project's axes. Choose **Edit** to change one, or name a new one and **Add axis**.

<figure class="shot">
  <a href="/tutorials/modes/axes.webp"><img src="/tutorials/modes/axes.webp" width="1400" height="880" alt="The Modes view with its axis chooser and a field for a new axis." loading="lazy" decoding="async"></a>
  <figcaption>Invalid or still-referenced removals are refused before saving.</figcaption>
</figure>

## Read an axis

Choose **appearance**. Its values, base value, binding (runtime, so both ship and the platform switches; or build, so each build gets one) and each platform's selectors are fields you can change, with **Preview** and **Save** like any edit.

<figure class="shot">
  <a href="/tutorials/modes/axis.webp"><img src="/tutorials/modes/axis.webp" width="1400" height="880" alt="The appearance axis: values ["light","dark"], binding runtime, and the web selectors for each." loading="lazy" decoding="async"></a>
  <figcaption>On the web, dark follows prefers-color-scheme unless data-theme says otherwise.</figcaption>
</figure>

## Set a token's value per mode

A token's edit page has a field for each density and each other mode. Leave a field empty to inherit; fill it to override. Here `ink-muted` takes `{sand.200}` in the dark appearance and inherits everywhere else.

<figure class="shot">
  <a href="/tutorials/modes/values.webp"><img src="/tutorials/modes/values.webp" width="1400" height="880" alt="ink-muted's density values, empty and inherited, and its dark appearance value "{sand.200}"." loading="lazy" decoding="async"></a>
  <figcaption>Use inherited value clears an override.</figcaption>
</figure>

## From the command line

```sh
airframe show ink-muted
airframe build
```

The axes live under `modes:` in `airframe.yaml`; see [the project format](../guides/project-format.md).
