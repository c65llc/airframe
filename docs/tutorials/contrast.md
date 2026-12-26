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

**[Open Greenhouse in Airframe](https://airframe.uijig.com/app/?demo=greenhouse#/contrast)** · Edits stay in this tab. [Download the project](https://uijig.com/greenhouse-example.tar.gz) for local work.

Contrast rules are declared in `invariants.yaml`: which text token sits on which background, and the minimum ratio. **Contrast** measures each pair in every context it applies to.

## Read the matrix

Each row is a pair; each column a context. Each check gives the ratio, pass or fail in words, and the minimum.

<figure class="shot">
  <a href="/tutorials/contrast/matrix.webp"><img src="/tutorials/contrast/matrix.webp" width="1400" height="880" alt="The contrast matrix: five pairs, all passing in light and dark." loading="lazy" decoding="async"></a>
  <figcaption>10 checks measured, 0 failing.</figcaption>
</figure>

## Break one

Open `ink-muted`, choose **Edit** and lighten it with the picker (lightness 0.72). The picker says that one of two checks now fails. Choose **Use this colour**, and **Contrast**, under the value, has the detail: muted text on the page background drops to 2.38:1 in light and fails, while dark still passes. **Use sand-500: 5.28:1** puts the nearest one that passes in the field.

<figure class="shot">
  <a href="/tutorials/contrast/editing.webp"><img src="/tutorials/contrast/editing.webp" width="1400" height="880" alt="The ink-muted edit page with its contrast table: 2.38:1 in light fails and was 5.28:1, with a Use sand-500: 5.28:1 button." loading="lazy" decoding="async"></a>
  <figcaption>The Save button says how many contrast errors the change would leave.</figcaption>
</figure>

Save it anyway to see it in the matrix.

<figure class="shot">
  <a href="/tutorials/contrast/failing.webp"><img src="/tutorials/contrast/failing.webp" width="1400" height="880" alt="ink-muted on surface at 2.38:1, marked fail, in the light column." loading="lazy" decoding="async"></a>
  <figcaption>The lint count in the toolbar turns red at the same time.</figcaption>
</figure>

## Show only failures

Tick **Failing checks only**, or choose one **Rule**, to cut a large matrix down to what needs fixing.

<figure class="shot">
  <a href="/tutorials/contrast/only.webp"><img src="/tutorials/contrast/only.webp" width="1400" height="880" alt="The matrix filtered to the one failing check." loading="lazy" decoding="async"></a>
  <figcaption>Fix opens the token with a colour that passes ready to use.</figcaption>
</figure>

## From the command line

```sh
airframe contrast
```

It prints the same matrix and exits 1 when a pair fails, so CI catches it too.
