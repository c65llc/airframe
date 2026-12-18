# Airframe

[![Docs: airframe.uijig.com](https://img.shields.io/badge/docs-airframe.uijig.com-blue.svg)](https://airframe.uijig.com/)
[![Latest release](https://img.shields.io/github/v/release/c65llc/airframe?sort=semver)](https://github.com/c65llc/airframe/releases/latest)

Part of [UI Jig](https://uijig.com/), with [Starboard](https://starboard.uijig.com/) (screens and flows) and [Gantry](https://gantry.uijig.com/) (design rulings and evidence).

Airframe turns a design system into a tool: design tokens as typed source files (DTCG JSON) with tiers, ownership and mode axes, a linter that enforces them, and generated outputs for each platform.

Airframe is a Go CLI. It is a sibling of Starboard (screens and flows) and Gantry (decisions, defects, evidence).

## Status

The [latest release](https://github.com/c65llc/airframe/releases/latest) has the core, the CSS importer, the Apple, Android and Windows emitters, the consumer rules, components and retired treatments, every reference command (find, usages, diff, rename, retire and specimen), agent skills with an MCP server, a local-first web app, a VS Code extension, a desktop app, and extending a pinned base project. Nothing here is stable yet.

**What it does**

- **Emits CSS and JSON.** `airframe build` writes CSS custom properties with one scope per mode (media queries, `:root` selectors and data attributes, as `airframe.yaml` spells them), plus any plain declarations a mode needs (`color-scheme: dark`, from the css platform's `options.declarations`), and a neutral JSON contract of every token's resolved value per mode key. Output is byte-stable.
- **Emits Apple outputs** (since v0.3.0). The `apple` platform writes an asset catalog of Display P3 colorsets (light and dark, one catalog per app target) and a SwiftUI `DesignTokens` file naming every token as a typed member. See [Apple: Swift and asset catalogs](docs/guides/apple.md).
- **Emits Kotlin/Compose** (since v0.4.0). The `android` platform writes a shared Jetpack Compose `DesignTokens` class naming every token as a typed member, and per app a `DesignColorValues` object of light and dark colours, with optional Material 3 colour schemes. See [Android: Kotlin and Jetpack Compose](docs/guides/android.md).
- **Emits XAML/WinUI** (since v0.5.0). The `windows` platform writes a WinUI 3 `ResourceDictionary` per app: every colour a theme-aware `SolidColorBrush` (Light, Dark, and HighContrast mapped to system colours, or Default), every other token a typed resource (since v0.14.0 a dimension token can be a `Thickness` or `CornerRadius`). See [Windows: WinUI 3 XAML resource dictionaries](docs/guides/windows.md).
- **Lints the token source.** Tiers (a primitive aliases nothing; a semantic token reads primitives; a component token reads semantics), literals in semantic tokens, density coverage, accent groups, hue families, alias cycles and type mismatches, ambiguous or conflicting mode values, a colour's hex fallback that has drifted from its components, stale generated files and unformatted sources. `airframe rules` lists every rule; each has a page at `https://airframe.uijig.com/rules/<rule>/`.
- **Lints consumers** (since v0.6.0). Each platform's `consumers` globs name the app code that reads tokens (CSS and web components, Swift, Kotlin, XAML and C#), and lint checks every reference, direct or through a declared hand-written wrapper: `reference-undeclared` (a name that is no token, or a glob that matches no file), `primitive-read-by-consumer`, `token-owner-violation` (a component token read outside the owners its `components/<id>.yaml` declares), `fallback-literal`, `motion-literal` and `wrapper-unmapped`. Exemptions need a reason and are listed in the gate. See [Consumers: checking where tokens are read](docs/guides/consumers.md).
- **Checks invariants.** `invariants.yaml` declares contrast floors, reserved hues, hue stability across appearances, minimum dimensions and maximum chroma (`max-chroma`, so neutral colours stay neutral); lint computes each in every context it applies to, and `airframe contrast` prints the contrast matrix.
- **Formats.** `airframe fmt` rewrites config, token, invariants and component files in canonical form. It never touches the generated outputs; when it rewrote a file and they are out of date, it says so on stderr (`hint: … run airframe build`) without changing its exit status.
- **Speaks a gate protocol.** `airframe lint --format gate` prints a JSON verdict for CI gates, and `--json` prints the findings.
- **Self-tests.** Every run of the gate checks that each rule still fires on a fixture built to trip it and stays silent on a clean one; a gate whose self-test fails is not believed.
- **Imports existing CSS** (since v0.2.0). `airframe import css` turns hand-written custom properties into token files, mapping each block to a mode key through the `web:` spellings in `airframe.yaml`, and proves that the CSS `airframe build` generates from them resolves every property to the same value in every environment. See [Importing existing CSS](docs/guides/importing.md).

- **Inventories components** (since v0.7.0). Each `components/<id>.yaml` names the Gantry ruling the component answers to and where each platform builds it: `component-unruled` (no ruling, or, when a `gantry.yaml` is present, one that does not exist or is not `ruled`; a superseded ruling names its replacement) and `component-incomplete` (a platform with consumers and no implementation, a file that does not exist, an `n/a` with no reason, an unknown host or a `hostedBy` cycle). `airframe show <component>` prints the inventory, the ruling's status and the files that read the component's tokens. See [Components and retired treatments](docs/guides/components.md).
- **Retires treatments** (since v0.7.0). A token marked `retired: true` is still emitted but may not be read, and `retired.yaml` holds treatments with no token to delete by their spellings on every platform: `retired-used` reports a read of a retired token, a direct alias to one and a retired spelling in consumer code. An audited use is escaped by the treatment's marker with a reason, inside a comment, and listed in the gate. See [Components and retired treatments](docs/guides/components.md). A v0.6.0 project with components fails lint on upgrade until each component has a `ruling` and an `implementations` entry for every platform with consumers (`n/a: <reason>` is accepted); see [Upgrading from v0.6.0](docs/guides/components.md#upgrading-from-v060).
- **Finds, lists usages of and diffs tokens** (since v0.8.0). `airframe find <words>` ranks the tokens by the words of their names, descriptions and components, with role synonyms (`muted` finds `subtle`), and `--file` keeps only the ones that file may read, saying why. `airframe usages <token>` lists every consumer read of a token on every platform, marking owners, and every token that aliases it. `airframe diff <ref-a> [<ref-b>]` shows the tokens added, removed, possibly renamed and changed between two git refs, or a ref and the working tree, as text, JSON or Markdown for a pull request's job summary; it reads git and writes nothing. See [The reference commands](docs/guides/reference.md).
- **Renames, retires and draws tokens** (since v0.9.0). `airframe rename <old> <new>` is a codemod: it renames a token in its token files, `airframe.yaml`, components and invariants and in every platform's consumer code, suffixed and slot names included, then rebuilds; a rename that would not load or build, or would leave a reference reading the old name, is refused, and `--dry-run` prints the plan. Renames ship with a codemod, never with compatibility aliases. What it cannot rewrite safely (a wrapper pattern, an invariant glob) is left as a manual item, which refuses the rename unless `--allow-manual`. `airframe retire <token>` marks a token retired and lists the reads and aliases lint will then report; with `--treatment` it records a retired treatment and its spellings in `retired.yaml`. `airframe specimen` writes colour, type and spacing sheets as SVG, one set per fan-out value. Each works out its edits before it writes any; `rename` then rebuilds the outputs from what it wrote. See [The reference commands](docs/guides/reference.md).
- **Works with coding agents** (since v0.10.0). `airframe skills install` installs four agent skills (`airframe`, `airframe-add-token`, `airframe-component` and `airframe-adopt`) for Claude Code, Cursor, Copilot, Codex, Gemini and Aider, detecting which the project uses; a file you have edited is kept and the new version staged under `.airframe/pending/`. `airframe skills hooks` prints the configuration that checks every agent edit with `fmt` and `lint`, and `airframe skills mcp` the client configuration for `airframe mcp`, an MCP server whose tools find, show and check tokens, lint, diff and draw the project, and edit tokens and components with a preview, record versions that refuse a conflicting edit, and the outputs rebuilt; `--read-only` offers only the reads. See [Get started with your agent](docs/agents/get-started.md) and [Working with coding agents](docs/guides/agents.md).

- **Runs in the browser** (new in v0.11.0). A local-first web app opens a project folder and shows exactly what the CLI computes, running Airframe's own core compiled to WebAssembly: the tokens by tier with every appearance and density side by side, the contrast pairs, the component inventory, each token's usages, a diff against another checkout, and the specimen sheets. It edits tokens and components with a preview of every file the edit writes, in place in Chromium browsers and as a download in Firefox and Safari, and never writes over a file that changed on disk. It works offline and sends nothing anywhere. The website publishes it at `https://airframe.uijig.com/app/` with each release after v0.11.0; you can also run it from this repository. See [The web app](docs/guides/app.md).

- **Works in VS Code** (since v0.12.0). The `airframe-vscode` extension, attached to each release as a `.vsix` with its SHA-256, runs the same WebAssembly core in the editor: hover on any token reference (CSS, Swift, Kotlin, XAML, C# or a wrapper read) shows its value per appearance and density with a swatch, its tier, its owner and ruling; colour references get swatches; completion offers only the tokens the file may read; lint runs as you type, on unsaved edits; a quick fix replaces a literal with the token it equals; go to definition opens the token's declaration; and the token panel (**Airframe: Show Tokens**) browses, checks contrast for and edits the project's tokens beside the editor. It works in Restricted Mode, never runs a program or saves a file itself (edits from the panel stay unsaved for you to review), and sends nothing anywhere. See [VS Code](docs/guides/vscode.md).

- **Runs on the desktop** (since v0.13.0). A desktop app for macOS (Apple silicon), Windows and Linux, attached to each release as unsigned bundles with their SHA-256, is the web app in a window of its own with native access to the project folder, so Safari and Firefox users edit in place too: it opens a checkout by its path, remembers the recent ones, and lints again as soon as a file the project reaches changes on disk. It compares any two git refs, or a ref and the working tree, reading them with git's read-only plumbing without checking anything out, and its token editor's colour picker (in the web app too) writes OKLCH and warns, per platform, where a colour is out of gamut, with the value each platform writes and the colour difference. Every path is confined to the opened project, nothing is ever deleted, and it makes no network request: its window never leaves its own page, and links to the web show as text. See [The desktop app](docs/guides/desktop.md).
- **Extends a pinned base project** (since v0.16.0). An app's `airframe.yaml` can name another Airframe project, pinned at a full commit SHA and at its repository's root or in a folder of it (`path`), as a read-only base layer: `lint`, `build` and the invariants run over the base's tokens and the app's own as one project, and a token the app restates by name is an error unless the base marks it `overridable` *and* the app declares the override with a reason. The base's invariants always hold over the final values, and per-platform `tokens: {include, exclude, tiers}` filter what each output receives. Airframe fetches the base itself into a cache (`AIRFRAME_CACHE`, `AIRFRAME_OFFLINE=1`; `AIRFRAME_EXTENDS_DIR` reads a working tree for co-development and fails `lint --strict`), `build` writes `airframe.lock.json` for sibling tools, `airframe extends fetch|status|vendor|diff|update` inspects, vendors and moves the pin and reports what the app reads that changed, and `airframe rename --base` follows a base rename. The WebAssembly hosts (VS Code, the web app, the desktop app), which have no git, read the base from a copy `airframe extends vendor` writes into `.airframe/base/<name>/`, checked against the digest in the lock. See [Extending a base project](docs/guides/extends.md).

**Planned (not released yet)**

- Nothing more for plan 8: every surface it planned is built.

Later plans are listed in the design spec; until they land, no part of this README describes them as working.

## Install

Download the archive for your platform from the repository's Releases page and put `airframe` on your `PATH`, or build it with Go:

```sh
go install github.com/c65llc/airframe/cmd/airframe@latest
```

`go install` checks every module it downloads against Go's checksum database. For a few hours after a release, that database may not have the new version yet: `go install …@<version>` then fails with `verifying module: … 404 Not Found` before Airframe runs. Don't work around this by turning checksum checks off (`GOSUMDB=off`, or a `GONOSUMDB` or `GOPRIVATE` that matches Airframe). Build the same commit from source instead. The repository's `go.sum` still checks every dependency:

```sh
git clone https://github.com/c65llc/airframe.git
cd airframe
git checkout --detach <full commit SHA>
git rev-parse HEAD                    # must print the SHA you pinned
go build -mod=readonly -o <destination>/airframe ./cmd/airframe
```

Pin the full 40-character SHA, not a tag or a short SHA. A tag can be moved, and a short SHA can match more than one commit.

## Quick start

```sh
airframe init      # write a starter project (airframe.yaml + design-system/) and build it; --profile base for a project apps extend
airframe lint      # check it; exit 1 on findings
airframe build     # regenerate the CSS and JSON outputs
airframe fmt       # rewrite the sources in canonical form
airframe import css theme.css   # adopt an existing stylesheet's custom properties as tokens
```

`airframe help` lists every command. Exit status is 0 when clean, 1 on findings or drift, 2 on a usage or I/O error.

### Mode axes and the base value

Every axis in `airframe.yaml` has one **base** value: the one a token's `$value` is, rendered when no attribute is set. It is the value whose only web selector is bare `:root`, else the axis's `base:`:

```yaml
modes:
  appearance: { values: [light, dark], web: { light: ":root", dark: ":root[data-theme='dark']" } }
  density:    { values: [compact, standard, relaxed], base: standard, web: { attr: data-density } }
```

A mode key never names a base value (`mode-base-value`), and lint checks the base context, the render with no attribute set, like every other.

## GitHub Action

```yaml
- uses: c65llc/airframe@v0
  with:
    version: vX.Y.Z   # the exact release to download: see github.com/c65llc/airframe/releases/latest
    args: lint --format gate
```

The action downloads that release's binary for the runner, verifies it against the release checksums and runs it. Its other inputs are `working-directory` and `diff-base`: set `diff-base: origin/${{ github.base_ref }}` and, on pull requests, it also writes `airframe diff --format md` to the job summary, so reviewers see what the pull request does to the tokens (see [the reference commands](docs/guides/reference.md#in-ci-a-job-summary-on-every-pull-request)).

## Docs

The website publishes the docs with each release, built from [docs/](docs/) and this README:

- [Start](https://airframe.uijig.com/start/): install, the quick start and the GitHub Action.
- [Guides](https://airframe.uijig.com/guides/apple/): [the project format](https://airframe.uijig.com/guides/project-format/), the platforms ([Apple](https://airframe.uijig.com/guides/apple/), [Android](https://airframe.uijig.com/guides/android/), [Windows](https://airframe.uijig.com/guides/windows/)), [consumers](https://airframe.uijig.com/guides/consumers/), [components and retired treatments](https://airframe.uijig.com/guides/components/), [importing CSS](https://airframe.uijig.com/guides/importing/), [the reference commands](https://airframe.uijig.com/guides/reference/), [coding agents](https://airframe.uijig.com/guides/agents/), [the web app](https://airframe.uijig.com/guides/app/), [VS Code](https://airframe.uijig.com/guides/vscode/), [the desktop app](https://airframe.uijig.com/guides/desktop/), [extending a base project](https://airframe.uijig.com/guides/extends/) and [colours: hex input and relative colours](https://airframe.uijig.com/guides/colors/).
- [Rules](https://airframe.uijig.com/rules/): one page per rule, the page every finding links to.
- [The design spec](https://airframe.uijig.com/spec/) and [the JSON Schemas](https://airframe.uijig.com/schemas/).
- [The web app](https://airframe.uijig.com/app/), which runs in the browser and works offline.

## License

AGPL-3.0-only. Copyright 2026 C65 LLC. See [LICENSE](LICENSE).
