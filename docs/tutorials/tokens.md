---
title: Browse and find tokens
description: Read every token by tier and group, find one by what it is for, and inspect its value in each mode, alias chain and emitted names.
sidebar:
  order: 1
art:
  image: /tutorials/tokens/inspect.webp
  tools: [airframe]
  alt: "The Tokens view with leaf-600 selected and its mode keys and emitted names in the Inspector."
---

**[Open Greenhouse in Airframe](https://airframe.uijig.com/app/?demo=greenhouse#/tokens)** · Edits stay in this tab. [Download the project](https://uijig.com/greenhouse-example.tar.gz) for local work.

The **Tokens** view is where the app opens. Every token is a row, in sections by tier (primitive, semantic, component) and grouped by the first segment of its path. Each appearance has its own column where they differ, so a token's light and dark values sit side by side.

## Read the table

A colour is a swatch with its hex and OKLCH beside it; any other value is its CSS value. The density columns fill in for a token that varies on density.

<figure class="shot">
  <a href="/tutorials/tokens/table.webp"><img src="/tutorials/tokens/table.webp" width="1400" height="880" alt="The Tokens view of Greenhouse: the sand, leaf and clay primitives with light and dark columns." loading="lazy" decoding="async"></a>
  <figcaption>61 tokens in three tiers. The sidebar lists each group with its count.</figcaption>
</figure>

## Narrow to a group

Choose a group in the sidebar to show only its tokens. **All tokens** brings the rest back.

<figure class="shot">
  <a href="/tutorials/tokens/group.webp"><img src="/tutorials/tokens/group.webp" width="1400" height="880" alt="The Tokens view showing only the three leaf tokens." loading="lazy" decoding="async"></a>
  <figcaption>The leaf group: three greens, the same in both appearances.</figcaption>
</figure>

## Find a token by purpose

Type what you need into **Find a token by purpose**. The table filters as you type. The search reads names, descriptions and components, so "secondary text" finds `ink-muted` and `text-sm` even though neither name says it.

<figure class="shot">
  <a href="/tutorials/tokens/find.webp"><img src="/tutorials/tokens/find.webp" width="1400" height="880" alt="Eleven tokens matching &quot;secondary text&quot;, ink-muted among them." loading="lazy" decoding="async"></a>
  <figcaption>Find ranks the tokens the way airframe find does.</figcaption>
</figure>

## Inspect one

Select a token's name. The **Inspector** shows its type and tier, each mode key with its alias chain and resolved value, and the name each platform writes for it, with links to **Edit** and **Usages**.

<figure class="shot">
  <a href="/tutorials/tokens/inspect.webp"><img src="/tutorials/tokens/inspect.webp" width="1400" height="880" alt="leaf-600 selected: type colour, tier primitive, its default mode key and its web name --leaf-600." loading="lazy" decoding="async"></a>
  <figcaption>The inspector stays open while you move through the table.</figcaption>
</figure>

## From the command line

```sh
airframe find secondary text
airframe show leaf-600
```

See [the web app guide](../guides/app.md) for every view.
