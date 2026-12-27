---
title: Print a specimen sheet
description: Draw the palette, type scale and spacing scale as sheets to review the design system at a glance.
sidebar:
  order: 8
art:
  image: /tutorials/specimen/colours.webp
  tools: [airframe]
  alt: "The colour specimen: each semantic colour as a swatch in light and dark."
---

**[Open Greenhouse in Airframe](https://airframe.uijig.com/app/?demo=greenhouse#/specimen)** · Edits stay in this tab. [Download the project](https://uijig.com/greenhouse-example.tar.gz) for local work.

**Specimen** draws the sheets `airframe specimen` writes: colours, type and spacing. They redraw on every edit, so they are a quick review of a change.

## Colours

Each colour token as a swatch per appearance, with its hex and OKLCH.

<figure class="shot">
  <a href="/tutorials/specimen/colours.webp"><img src="/tutorials/specimen/colours.webp" width="1400" height="880" alt="The colour sheet: surface, ink, ink-muted, border and accent in light and dark." loading="lazy" decoding="async"></a>
  <figcaption>A project that fans out gets a variant picker too.</figcaption>
</figure>

## Type

Each type token set in a sample line, with its family or weight.

<figure class="shot">
  <a href="/tutorials/specimen/type.webp"><img src="/tutorials/specimen/type.webp" width="1400" height="880" alt="The type sheet: font-sans, font-bold, text-body and text-strong with sample lines." loading="lazy" decoding="async"></a>
  <figcaption>Each line uses the token itself, so a changed family shows here first.</figcaption>
</figure>

## Spacing

Each dimension as a bar to scale.

<figure class="shot">
  <a href="/tutorials/specimen/spacing.webp"><img src="/tutorials/specimen/spacing.webp" width="1400" height="880" alt="The spacing sheet: button target, radii and the space scale as bars." loading="lazy" decoding="async"></a>
  <figcaption>Pill radii run off the end, by design.</figcaption>
</figure>

## From the command line

```sh
airframe specimen
```

It writes SVG sheets to `design-system/generated/specimen/`, one set per fan-out value.
