---
title: Check contrast in every mode
description: Read the contrast matrix for every declared pair in each appearance, and catch a failing pair the moment an edit breaks it.
sidebar:
  order: 4
art:
  image: /tutorials/contrast/failing.webp
  tools: [airframe]
  alt: "The contrast matrix with ink-muted on surface failing at 2.38:1 in the light appearance."
---

Contrast pairs are declared in `invariants.yaml`: which text token sits on which background, and the minimum ratio. **Contrast** measures each pair in every context it applies to.

## Read the matrix

Each row is a pair; each column a context. A cell gives the ratio, pass or fail in words, and the minimum.

<figure class="shot">
  <a href="/tutorials/contrast/matrix.webp"><img src="/tutorials/contrast/matrix.webp" width="1400" height="880" alt="The contrast matrix: five pairs, all passing in light and dark." loading="lazy" decoding="async"></a>
  <figcaption>10 cells measured, 0 failing.</figcaption>
</figure>

## Break one

Lighten `ink-muted` with the picker (lightness 0.72) and save. The light-appearance cell for muted text on the page background drops to 2.38:1 and fails; the dark one still passes.

<figure class="shot">
  <a href="/tutorials/contrast/failing.webp"><img src="/tutorials/contrast/failing.webp" width="1400" height="880" alt="ink-muted on surface at 2.38:1, marked fail, in the light column." loading="lazy" decoding="async"></a>
  <figcaption>The lint count in the toolbar turns red at the same time.</figcaption>
</figure>

## Show only failures

Tick **Failing cells only**, or choose one invariant, to cut a large matrix down to what needs fixing.

<figure class="shot">
  <a href="/tutorials/contrast/only.webp"><img src="/tutorials/contrast/only.webp" width="1400" height="880" alt="The matrix filtered to the one failing cell." loading="lazy" decoding="async"></a>
  <figcaption>Each token name links to its page, so the fix is one click away.</figcaption>
</figure>

## From the command line

```sh
airframe contrast
```

It prints the same matrix and exits 1 when a pair fails, so CI catches it too.
