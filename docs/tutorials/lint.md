---
title: Find and fix lint findings
description: See an edit's findings in its preview, read every finding in the Lint view, and fix them before they reach a pull request.
sidebar:
  order: 5
art:
  image: /tutorials/lint/findings.webp
  tools: [airframe]
  alt: "The Lint view with two errors on ink-muted: contrast-below and literal-in-semantic."
---

Lint runs on every edit. The toolbar's count shows the project's errors and warnings; **Lint** lists each one with its rule and the token it names.

## See findings before saving

An edit's **Preview** lints the change. Giving `ink-muted` a literal light grey shows two new findings before anything is written: it fails its contrast pair, and a semantic token should alias a primitive, not hold a literal.

<figure class="shot">
  <a href="/tutorials/lint/preview.webp"><img src="/tutorials/lint/preview.webp" width="1400" height="880" alt="The preview listing two new findings, contrast-below and literal-in-semantic, above the diff." loading="lazy" decoding="async"></a>
  <figcaption>Save stays available: lint advises, the gate in CI decides.</figcaption>
</figure>

## Read the findings

Saved anyway, the findings appear in **Lint**, errors first. Each names its rule, the file and line, and links to the token and the rule's page.

<figure class="shot">
  <a href="/tutorials/lint/findings.webp"><img src="/tutorials/lint/findings.webp" width="1400" height="880" alt="Two errors on ink-muted with their files and lines, and links to the token and rule." loading="lazy" decoding="async"></a>
  <figcaption>Every rule has a page under Rules on this site.</figcaption>
</figure>

## Fix them

Set the value back to an alias of a primitive, `"{sand.500}"`, and save. The list empties and the toolbar count returns to zero.

<figure class="shot">
  <a href="/tutorials/lint/fixed.webp"><img src="/tutorials/lint/fixed.webp" width="1400" height="880" alt="The Lint view saying no findings: the project lints clean." loading="lazy" decoding="async"></a>
  <figcaption>The same check runs in CI with airframe lint.</figcaption>
</figure>

## From the command line

```sh
airframe lint
airframe explain literal-in-semantic
```

Each rule has its own page: [contrast-below](../rules/contrast-below.md) and [literal-in-semantic](../rules/literal-in-semantic.md) explain these two.
