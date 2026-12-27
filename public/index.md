---
title: "Airframe — Design tokens with structure"
description: "Shape palettes, tune contrast and build reusable components in the app. One typed design system, ready for every platform."
---

# Design tokens built to connect.

Shape palettes, tune contrast and build reusable components in the app. One typed design system, ready for every platform.

## A single source for your design tokens.

### Define the source

Write typed tokens in DTCG JSON. Organize them into primitive, semantic, and component tiers, with explicit axes for modes like appearance and density.

### Catch drift in CI

Check tier boundaries, alias types, contrast floors, and stale generated files. Use a machine-readable verdict to gate changes in CI. Every rule has a page, like

### Build for every platform

Generate CSS custom properties scoped to each mode and a JSON contract with resolved values, and Swift, Kotlin and XAML for native apps, all from the same source.

### Work with coding agents

An MCP server with twelve tools lets an agent find, read and edit tokens through typed calls, with a preview before each write and a read-only mode. Four skills teach Claude Code, Cursor, Copilot, Codex, Gemini and Aider the workflow.

### Adopt and change safely

Import an existing CSS theme as tokens, with a check that the built CSS resolves to the same values. Diff tokens between git refs. Rename a token everywhere it is spelled, then rebuild.

### Model what your comps repeat

Point lint at your HTML design comps, and it warns about each chip, button, toolbar or other part a board repeats that no component models yet. Model those parts before the screens that need them.

### Build a palette from one colour

Write colours in OKLCH, and derive a ramp, a hover state or a translucent veil from another token with relative colours, as CSS does with oklch(from …). Paste hex or sRGB where that is what you have; lint flags a hex note that no longer matches its value.

### Check contrast as it renders

A contrast invariant can check text over a stack of layers, such as a translucent selection on a sidebar, composited the way a browser draws them.

### Share one design system

An app's airframe.yaml can extend a base project, pinned at a commit, from another repository or a folder in one, with its tokens, components, modes and invariants. The three uijig desktop apps share one base this way.

## Motion is a design decision too.

### Name how things move

A transition token holds a duration, a delay and an easing curve, named for what it carries, like sheet-enter or reveal. CSS gets a shorthand, SwiftUI an Animation, Compose an AnimationSpec and WinUI its storyboard resources.

### Spring where it counts

Give a curve a spring, and SwiftUI and Compose play it as one, CSS as a sampled linear() easing, and every other reader the curve itself. Lint warns when the two move apart.

### Less motion, on request

A motion axis follows Reduce Motion and prefers-reduced-motion. Each transition says what it does then, and lint warns about one that still moves and about durations written by hand in your code.

## Edit tokens in the app.

The web and desktop apps open a project folder and edit the same token files the CLI checks, through the same core. There is no account and no server.

### Tokens, contrast and components

Browse and edit tokens by tier and mode, see every contrast pair pass or fail, model components, diff two git refs and preview a specimen. The colour picker edits in OKLCH.

### An agent that edits tokens

Ask the agent to add a token, fix a failing contrast pair or rename a colour. It works with Airframe's own tools, and you see every change before it is saved. Use an API key, or, in the desktop app, Claude Code, Codex or Gemini CLI from your computer.

### The desktop app and the CLI

A native app for macOS, Windows and Linux with neutral grey chrome, so the only colour on screen is your design's. It installs the airframe command for you and updates itself from signed releases.

## From source to build.

Initialize a starter project, check the token source, and generate CSS, JSON, Swift, Kotlin and XAML. Install with Go or download a release.

## Use with your agent.

Claude Code, Codex, Cursor, Copilot, Gemini and Aider style with your tokens instead of hard-coded values, and add new ones in the right tier with a value for every mode. airframe lint checks every change they make, contrast included.

## Next

- Start: /start/ (install, a first project, the GitHub Action)
- Use with your agent: /agents/get-started/
- Download the desktop app: /#download
- Web app: /app/
- Every command and MCP tool: /llms.txt
- Part of UI Jig, with Starboard (https://starboard.uijig.com/) and Gantry (https://gantry.uijig.com/): https://uijig.com/
