---
title: See where a token is used
description: List every read of a token across platforms, the tokens that alias it, and what changes downstream before you rename or retire it.
sidebar:
  order: 7
art:
  image: /tutorials/usages/impact.webp
  tools: [airframe]
  alt: "The usages of accent: two reads in the web styles, button-bg aliasing it, and its downstream impact."
---

**[Open Greenhouse in Airframe](https://airframe.uijig.com/app/?demo=greenhouse#/usages/accent)** · Edits stay in this tab. [Download the project](https://uijig.com/greenhouse-example.tar.gz) for local work.

Before you change or remove a token, see who reads it. **Usages** opens from a token's inspector or at `#/usages/<token>`.

## List the reads

Each read is listed by platform with file, line and column, the text as written, and whether it reads the token directly or through a wrapper. Then the tokens that alias it.

<figure class="shot">
  <a href="/tutorials/usages/usages.webp"><img src="/tutorials/usages/usages.webp" width="1400" height="880" alt="The usages of accent: web/styles/base.css and button.css read --accent directly; button-bg aliases it." loading="lazy" decoding="async"></a>
  <figcaption>Two reads on the web, one alias.</figcaption>
</figure>

## Show downstream impact

Tick **Show downstream impact** to follow the aliases: for each appearance and density, which tokens depend on this one and which files read them.

<figure class="shot">
  <a href="/tutorials/usages/impact.webp"><img src="/tutorials/usages/impact.webp" width="1400" height="880" alt="The downstream impact of accent: button-bg in both appearances, read by web/styles/button.css." loading="lazy" decoding="async"></a>
  <figcaption>Change accent and the button changes too, in both appearances.</figcaption>
</figure>

## Rename or retire it

To rename a token, select it in **Tokens** and choose **Rename…** in the Inspector. It counts the edits and files the rename will change before you agree to it. A Gantry ruling that cites the token is not among them: update it in Gantry. From the command line, `airframe rename` does the same, and `airframe retire` takes a token out of use.

Renaming rewrites the token files, `airframe.yaml`, components, invariants and every platform's consumer files, then rebuilds; it refuses a rename it cannot finish.

```sh
airframe usages --transitive accent
airframe rename --dry-run accent brand
airframe retire --dry-run accent
```

See [consumers](../guides/consumers.md) for how reads are found.
