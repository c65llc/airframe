---
title: Change a colour with the picker
description: Edit a colour token in OKLCH, see what each platform will write, preview the files the save changes, and save it.
sidebar:
  order: 2
art:
  image: /tutorials/colour/picker.webp
  tools: [airframe]
  alt: "The colour picker open on leaf-600 at oklch(44% 0.14 150), with what each platform writes."
---

Every token has an edit page. For a colour, the picker works in OKLCH, so lightness moves without the hue drifting, and it says what each platform will write before anything is saved.

## Open the edit page

Select a token, then **Edit** in the inspector, or go straight to `#/tokens/leaf-600/edit`. The page has the token's value, type, description, tier, component and its per-mode values.

<figure class="shot">
  <a href="/tutorials/colour/edit.webp"><img src="/tutorials/colour/edit.webp" width="1400" height="880" alt="The edit page of leaf-600 with its value as an OKLCH object." loading="lazy" decoding="async"></a>
  <figcaption>Values are DTCG JSON: an alias in quotes, such as "{sand.500}", or a literal.</figcaption>
</figure>

## Pick the colour

Choose **Pick a colour for Value**. Drag the sliders or type exact numbers: here lightness 0.44 and chroma 0.14, a deeper green. The table under the picker lists each platform's format, whether the colour is in its gamut and exactly what it will write.

<figure class="shot">
  <a href="/tutorials/colour/picker.webp"><img src="/tutorials/colour/picker.webp" width="1400" height="880" alt="The picker at oklch(44% 0.14 150): sliders for lightness, chroma, hue and alpha, and each platform's output." loading="lazy" decoding="async"></a>
  <figcaption>A colour outside sRGB is flagged before you save, with what each platform falls back to.</figcaption>
</figure>

## Preview the change

**Use this colour**, then **Preview**. The preview runs lint against the change and shows a diff of every file the save will write: the token file and the regenerated outputs.

<figure class="shot">
  <a href="/tutorials/colour/preview.webp"><img src="/tutorials/colour/preview.webp" width="1400" height="880" alt="The preview: no lint changes, and a diff of primitive.tokens.json with the new lightness and chroma." loading="lazy" decoding="async"></a>
  <figcaption>Nothing is written until Save.</figcaption>
</figure>

## Save it

**Save** writes the files. Back in the Tokens view, leaf-600 is darker in both appearances, and every token that aliases it follows.

<figure class="shot">
  <a href="/tutorials/colour/saved.webp"><img src="/tutorials/colour/saved.webp" width="1400" height="880" alt="The Tokens view with leaf-600 now darker in both columns." loading="lazy" decoding="async"></a>
  <figcaption>The semantic accent aliases leaf-600, so it changed too.</figcaption>
</figure>

## From the command line

Edit the value in `design-system/tokens/primitive.tokens.json`, then:

```sh
airframe lint
airframe build
```

The [colours guide](../guides/colors.md) covers OKLCH, gamuts and what each platform writes.
