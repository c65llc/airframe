---
title: Work with appearances and densities
description: See a project's mode axes, read one axis's settings, and set a token's value for one appearance or density.
sidebar:
  order: 3
art:
  image: /tutorials/modes/axis.webp
  tools: [airframe]
  alt: "The Modes view with the appearance axis: values light and dark, chosen while the app runs."
---

**[Open Greenhouse in Airframe](https://airframe.uijig.com/app/?demo=greenhouse#/modes)** · Edits stay in this tab. [Download the project](https://uijig.com/greenhouse-example.tar.gz) for local work.

A mode axis is a way a token's value can vary: Greenhouse has **appearance** (light and dark) and **density** (compact, standard, relaxed). Each axis is declared once in `airframe.yaml`; each token then says what it is in each mode.

## See the axes

**Modes** lists the project's axes with their values, base and when a mode is chosen. Choose **Edit** beside one to change it, or **Add axis** to name a new one.

<figure class="shot">
  <a href="/tutorials/modes/axes.webp"><img src="/tutorials/modes/axes.webp" width="1400" height="880" alt="The Modes view: a table of the appearance and density axes, each with Edit, and the Add axis button." loading="lazy" decoding="async"></a>
  <figcaption>Invalid or still-referenced removals are refused before saving.</figcaption>
</figure>

## Read an axis

Choose **Edit** beside **appearance**. Its values, its base value, when one is picked (while the app runs, so both ship and the platform switches; or when the app is built, so each build gets one) and how a web page picks a mode are fields you can change, with **Preview** and **Save** like any edit.

<figure class="shot">
  <a href="/tutorials/modes/axis.webp"><img src="/tutorials/modes/axis.webp" width="1400" height="880" alt="The appearance axis: its values light and dark, base value and when a mode is chosen as fields." loading="lazy" decoding="async"></a>
  <figcaption>On the web, dark follows prefers-color-scheme unless data-theme says otherwise.</figcaption>
</figure>

## Set a token's value per mode

A token's edit page has its light and dark values side by side, and a folded section for its densities and other modes. A mode with no value inherits; choose an alias or a value to override it. Here `ink-muted` is `sand.200` in dark and inherits at every density.

<figure class="shot">
  <a href="/tutorials/modes/values.webp"><img src="/tutorials/modes/values.webp" width="1400" height="880" alt="The ink-muted edit page: sand.500 in light beside sand.200 in dark, and density values folded with none set." loading="lazy" decoding="async"></a>
  <figcaption>Use inherited value clears an override.</figcaption>
</figure>

## From the command line

```sh
airframe show ink-muted
airframe build
```

The axes live under `modes:` in `airframe.yaml`; see [the project format](../guides/project-format.md).
