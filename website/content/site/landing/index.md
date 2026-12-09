---
title: Airframe — Design tokens with structure
description: Airframe is a Go CLI for defining, checking, and building design tokens from a typed source.
hero:
  heading: Design tokens
  continuation: with
  emphasis: structure.
  diagramAlt: Airframe’s three token tiers. Component tokens reference semantic tokens, which reference primitives.
features:
  heading: A single source for
  continuation: your design tokens.
  source:
    title: Define the source
    summary: Write typed tokens in DTCG JSON. Organize them into primitive, semantic, and component tiers, with explicit axes for modes like appearance and density.
  checks:
    title: Catch drift in CI
    summary: Check tier boundaries, alias types, contrast floors, and stale generated files. Use a machine-readable verdict to gate changes in CI. Every rule has a page, like
  platforms:
    title: Build for every platform
    summary: Generate CSS custom properties scoped to each mode and a JSON contract with resolved values, and Swift, Kotlin and XAML for native apps, all from the same source.
  agents:
    title: Work with coding agents
    summary: An MCP server with ten tools lets an agent find, read and edit tokens through typed calls, with a preview before each write and a read-only mode. Four skills teach Claude Code, Cursor, Copilot, Codex, Gemini and Aider the workflow.
  migrate:
    title: Adopt and change safely
    summary: Import an existing CSS theme as tokens, with a check that the built CSS resolves to the same values. Diff tokens between git refs. Rename a token everywhere it is spelled, then rebuild.
  comps:
    title: Model what your comps repeat
    summary: Point lint at your HTML design comps, and it warns about each chip, button, toolbar or other part a board repeats that no component models yet. Model those parts before the screens that need them.
workflow:
  heading: From source
  continuation: to build.
  summary: Initialize a starter project, check the token source, and generate CSS, JSON, Swift, Kotlin and XAML. Install with Go or download a release.
---
