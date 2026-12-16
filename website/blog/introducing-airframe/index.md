---
title: Introducing Airframe
description: What Airframe is for, what it does today, and how to try it on your own design system.
date: 2026-12-11
authors: c65
excerpt: Design tokens as typed source files, a linter that enforces their structure, and generated outputs for every platform, kept in your repository and checked in CI.
art:
  image: /showcase/editor.webp
  tools: [airframe]
  alt: "The Airframe app."
  kind: Blog
---

Airframe turns a design system into a tool: design tokens as typed source
files with tiers, ownership and mode axes, a linter that enforces them, and
generated outputs for each platform.

## Why it exists

A product that ships on the web, iOS, Android and Windows needs the same
colours, type and spacing in four spellings. Token files help, until the
structure that made them useful wears away: a semantic token starts holding
a literal, a component reads a primitive directly, a dark-mode value is
missing, the generated Swift no longer matches the source, or an app reads
a token it was never meant to. None of that fails a build, so it ships.

Airframe makes that structure something CI can check. The tokens are
[DTCG](https://www.designtokens.org/) JSON in your repository, and
everything else is generated from them.

## What it does

- **Lints the token source.** Tiers (a primitive aliases nothing, a
  semantic token reads primitives, a component token reads semantics),
  alias cycles, type mismatches, missing or conflicting mode values and
  stale generated files. Every rule has [a page](/rules/).
- **Emits every platform's outputs.** CSS custom properties and a JSON
  contract, SwiftUI and asset catalogs, Kotlin for Jetpack Compose, and
  WinUI 3 resource dictionaries, all byte-stable.
- **Checks invariants.** Contrast floors, reserved hues, hue stability
  across appearances, minimum dimensions and maximum chroma, computed in
  every context they apply to.
- **Lints the code that reads tokens.** Each platform's consumers are
  checked for references to tokens that do not exist, primitives read
  directly and component tokens read outside their owners
  ([consumers](/guides/consumers/)).
- **Extends a pinned base.** An app can build on another Airframe project,
  pinned at a commit, with overrides that must be allowed and explained
  ([extending a base project](/guides/extends/)).

The same core runs in the [web app](/app/), the VS Code extension and the
desktop app, so what you see while editing is what CI will say.

## Try it

Install the binary from a [release](/releases/) or with Go, then:

```sh
airframe init
airframe lint
airframe build
```

[Start](/start/) has the details, including the GitHub Action for CI.

## Following along

Every release is listed in the [release history](/releases/), each linking
to its downloads on GitHub. This blog has the longer stories. Both have RSS
feeds: [the blog's](/blog/rss.xml) and [the releases'](/releases/rss.xml).
