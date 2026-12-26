---
title: Review and edit a component
description: See each component's ruling, tokens and implementations, open one, and edit its inventory with a preview.
sidebar:
  order: 6
art:
  image: /tutorials/components/component.webp
  tools: [airframe]
  alt: "The button component: its ruling, owned tokens, owners, implementations and consumers."
---

**[Open Greenhouse in Airframe](https://airframe.uijig.com/app/?demo=greenhouse#/components)** · Edits stay in this tab. [Download the project](https://uijig.com/greenhouse-example.tar.gz) for local work.

A component ties tokens to the code that draws them: its noun, the Gantry ruling that governs it, the tokens it owns and the file that implements it on each platform.

## See every component

**Components** lists them with their rulings, each a link to the ruling in Gantry, and, per platform, the implementation, an `n/a` reason, or **missing**.

<figure class="shot">
  <a href="/tutorials/components/list.webp"><img src="/tutorials/components/list.webp" width="1400" height="880" alt="Three components: button, due-badge and plant-card, each with its ruling and web file." loading="lazy" decoding="async"></a>
  <figcaption>The JSON contract carries tokens for Starboard, so it draws no components.</figcaption>
</figure>

## Open one

A component's page adds the tokens it owns, its owners, implementations and the files that read its tokens.

<figure class="shot">
  <a href="/tutorials/components/component.webp"><img src="/tutorials/components/component.webp" width="1400" height="880" alt="The button component: four owned tokens, owner web/styles/button.css, and its consumers." loading="lazy" decoding="async"></a>
  <figcaption>Each token links to its own page.</figcaption>
</figure>

## Edit it

**Edit** opens the component's properties and inventory: noun, description, rulings, tokens and implementations, with the values of the tokens it owns above them. Here the button gets a description.

<figure class="shot">
  <a href="/tutorials/components/edit.webp"><img src="/tutorials/components/edit.webp" width="1400" height="880" alt="The button's edit page with its description filled in." loading="lazy" decoding="async"></a>
  <figcaption>Variants are declared here too; Preview checks their IDs and token ownership.</figcaption>
</figure>

## Preview and save

**Preview** lints the change and shows the YAML diff beside the form. **Save** writes it, previewed or not.

<figure class="shot">
  <a href="/tutorials/components/preview.webp"><img src="/tutorials/components/preview.webp" width="1400" height="880" alt="The preview: no lint changes and one line added to button.yaml." loading="lazy" decoding="async"></a>
  <figcaption>The file is design-system/components/button.yaml.</figcaption>
</figure>

## From the command line

```sh
airframe show --component button
```

See [the components guide](../guides/components.md).
