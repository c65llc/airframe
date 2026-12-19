---
title: Airframe — Design tokens with structure
description: Shape palettes, tune contrast and build reusable components in the app. One typed design system, ready for every platform.
hero:
  heading: Design tokens
  continuation: built to
  emphasis: connect.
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
    summary: An MCP server with twelve tools lets an agent find, read and edit tokens through typed calls, with a preview before each write and a read-only mode. Four skills teach Claude Code, Cursor, Copilot, Codex, Gemini and Aider the workflow.
  migrate:
    title: Adopt and change safely
    summary: Import an existing CSS theme as tokens, with a check that the built CSS resolves to the same values. Diff tokens between git refs. Rename a token everywhere it is spelled, then rebuild.
  comps:
    title: Model what your comps repeat
    summary: Point lint at your HTML design comps, and it warns about each chip, button, toolbar or other part a board repeats that no component models yet. Model those parts before the screens that need them.
  palette:
    title: Build a palette from one colour
    summary: Write colours in OKLCH, and derive a ramp, a hover state or a translucent veil from another token with relative colours, as CSS does with oklch(from …). Paste hex or sRGB where that is what you have; lint flags a hex note that no longer matches its value.
  layers:
    title: Check contrast as it renders
    summary: A contrast invariant can check text over a stack of layers, such as a translucent selection on a sidebar, composited the way a browser draws them.
  extends:
    title: Share one design system
    summary: An app's airframe.yaml can extend a base project, pinned at a commit, from another repository or a folder in one, with its tokens, components, modes and invariants. The three uijig desktop apps share one base this way.
motion:
  heading: Motion is
  continuation: a design decision too.
  transitions:
    title: Name how things move
    summary: A transition token holds a duration, a delay and an easing curve, named for what it carries, like sheet-enter or reveal. CSS gets a shorthand, SwiftUI an Animation, Compose an AnimationSpec and WinUI its storyboard resources.
  springs:
    title: Spring where it counts
    summary: Give a curve a spring, and SwiftUI and Compose play it as one, CSS as a sampled linear() easing, and every other reader the curve itself. Lint warns when the two move apart.
  reduced:
    title: Less motion, on request
    summary: A motion axis follows Reduce Motion and prefers-reduced-motion. Each transition says what it does then, and lint warns about one that still moves and about durations written by hand in your code.
app:
  heading: Edit tokens
  continuation: in the app.
  summary: The web and desktop apps open a project folder and edit the same token files the CLI checks, through the same core. There is no account and no server.
  shotAlt: "Airframe’s desktop Tokens view showing light and dark values and a suggested contrast repair for the Greenhouse due badge."
  views:
    title: Tokens, contrast and components
    summary: Browse and edit tokens by tier and mode, see every contrast pair pass or fail, model components, diff two git refs and preview a specimen. The colour picker edits in OKLCH.
  agent:
    title: An agent that edits tokens
    summary: Ask the agent to add a token, fix a failing contrast pair or rename a colour. It works with Airframe's own tools, and you see every change before it is saved. Use an API key, or, in the desktop app, Claude Code, Codex or Gemini CLI from your computer.
  desktop:
    title: The desktop app and the CLI
    summary: A native app for macOS, Windows and Linux with neutral grey chrome, so the only colour on screen is your design's. It installs the airframe command for you and updates itself from signed releases.
workflow:
  heading: From source
  continuation: to build.
  summary: Initialize a starter project, check the token source, and generate CSS, JSON, Swift, Kotlin and XAML. Install with Go or download a release.
agents:
  heading: Use with your agent.
  lede: Claude Code, Codex, Cursor, Copilot, Gemini and Aider style with your tokens instead of hard-coded values, and add new ones in the right tier with a value for every mode. airframe lint checks every change they make, contrast included.
  prompts:
    - Add a danger colour for destructive actions. It must be readable on the surface in light and dark.
    - Style the Delete button in the note list with the danger token.
    - Which tokens does the settings screen read, and which of them are retired?
---
