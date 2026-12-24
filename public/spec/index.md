---
title: "Airframe — design"
---

# Airframe — design

- **Status:** v0.1.2 implements the core (§6.1–6.3, the source and invariant rules in §6.4, and `init`, `fmt`, `lint`, `build`, `show`, `explain`, `rules`, `schema` from §6.5) with CSS and JSON emitters; v0.2.0 adds `import css` (§6.7 item 2); v0.3.0 adds the Apple emitters, v0.4.0 the Android emitter and v0.5.0 the Windows emitter (§6.7 item 3, done); v0.6.0 adds the consumer rules with the wrapper map (§6.4, §6.7 item 4, done); v0.7.0 adds components and retired treatments: the component inventory, `component-unruled`, `component-incomplete`, `retired-used` and `show <component>` (§6.3, §6.4, §6.7 item 5, done); v0.8.0 adds the reference commands `find`, `usages` and `diff`; v0.9.0 adds `rename`, `retire` and `specimen` (§6.5, §6.7 item 6, done); v0.10.0 adds the agent skills, `skills install|list|hooks|mcp`, the `hook` command and the MCP server `airframe mcp` (§6.5, §6.6, §6.7 item 7, done); v0.11.0 adds the PWA, the core as WebAssembly (§6.6, §6.7 item 8, PWA done); the website, which hosts the PWA at `/app/` with the docs and the rule pages, is built in v0.11.1 (§6.6); v0.12.0 adds the VS Code extension (§6.6, §6.7 item 8); v0.13.0 adds the Tauri desktop app (§6.6, §6.7 item 8, done); v0.16.0 adds `extends`, a pinned, read-only base project (see `docs/guides/extends.md`); the rest is planned.
- **Family:** Starboard (screens and flows) · **Airframe** (design systems) · Gantry (decisions, defects, evidence)
- **License:** AGPL-3.0-only, © 2026 C65 LLC

---

## 1 · Intent

A cross-platform design system is three things:

1. a set of named values (tokens);
2. rules for who may read which values (tiers and ownership);
3. a translation of those values into each platform's native form.

Teams usually build all three as one repository's scripts: tokens hand-authored in CSS, a generator that asserts a few invariants, an emitter per platform, and a handful of grep gates, each added after something shipped wrong. The scripts work, but they enforce only what someone remembered to grep for, and they do not travel to the next project.

**Airframe makes that a tool:** a design system as typed source files, with tiers and ownership enforced at the *consumer* (every platform's code, not just the token files), emitters for each platform, and a reference surface where people and agents can ask "which token do I use here, and may this file read it?"

The failures it exists to prevent are generic:

- a component measurement read by other components becomes a de facto foundation, and can no longer change without breaking them;
- an accent ramp drifts between light and dark because nothing asserts that both themes show one accent;
- a value restated as a literal fallback silently diverges from its token;
- a treatment that was retired comes back, because there is no token to delete and nothing remembers its spelling.

## 2 · Goals, non-goals, anti-goals

**Goals**

1. One source of truth for tokens, with tiers, appearances, densities and accent groups modelled explicitly.
2. Generated native outputs per platform: CSS, Swift, Kotlin/Compose, C#/XAML resources, and a neutral JSON contract. CI fails on drift.
3. Consumer-side enforcement across languages: tier discipline, component-token ownership, no undeclared references, no restated values, no retired treatments.
4. Declared design invariants checked on every build: contrast pairs, reserved hues, an accent hue that never flips between appearances, minimum target sizes.
5. A component inventory: each component's owned tokens, its consumers, its per-platform implementation, and the Gantry ruling it answers to.
6. A reference surface: browse, search and diff tokens with swatches, in a PWA, a desktop app, VS Code and over MCP.

**Non-goals**

- **Rulings.** What a component *should* be, and why, belongs to Gantry. Airframe links to `@ruling:<id>` and never restates it.
- **A component library.** Airframe inventories components and points at their code; it ships no UI code.
- **Figma sync in v1.** DTCG source files make an importer or exporter straightforward later. How tokens map to Figma variables, collections, modes and styles is now specified in [the Figma mapping spec](https://github.com/c65llc/airframe/blob/main/docs/specs/2026-12-12-figma.md). Tokens Studio, Penpot and DTCG Resolver interchange are specified in [the Tokens Studio mapping](https://github.com/c65llc/airframe/blob/main/docs/specs/2026-12-19-tokens-studio.md).
- **Screens, flows, screenshots.** Those are Starboard's and Gantry's.

**Anti-goals**

- **A clean gate that scanned nothing.** Every rule self-tests, fails closed on an empty scan and reports what it examined, by name.
- **An alias layer that grows a generation per release.** Renames ship with a codemod (`airframe rename`), never with compatibility aliases.
- **Pixel parity across platforms.** Colour resolves by *role*; each platform maps roles onto its own conventions.

## 3 · Boundaries

| Airframe owns | Airframe references |
|---|---|
| tokens and tiers, appearances, densities, accent groups | `@ruling:<id>` (Gantry) for each component |
| the component inventory (owned tokens, owners, platform implementations) | `@screen:<id>` (Starboard), optionally, for where a component appears |
| emitters and emitted artifacts | |
| token gates (tier, ownership, dangling, fallback, retired, invariants) | |

"A component with no ruling is not in the system" is checked by Airframe's `component-unruled` rule, which resolves `ruling:` against Gantry when a `gantry.yaml` is present.

The three tools share conventions: lint JSON, a documentation page per rule, `fmt`, a GitHub Action, `skills install`, and `@kind:id` references.

## 4 · Constraints

- **Go core:** a native CLI, plus a wasm build for the UIs.
- **Deterministic output:** emitted files are byte-stable and carry a "generated, do not edit" header naming the command that regenerates them.
- **Colour in OKLCH,** converted to sRGB and Display P3 for native emitters. A colour may be written in sRGB (DTCG `colorSpace: "srgb"`, or a `hex` alone) and is converted to OKLCH as it is read (v0.21.0). The gamut-mapping method is stated, never implicit (CSS Color 4 mapping by default).
- **No runtime dependency** in consuming apps: emitted files are plain source.
- **License:** AGPL-3.0-only, © 2026 C65 LLC, matching Starboard and Gantry.

## 5 · Approaches considered

**Source of truth for tokens**

| Option | For | Against |
|---|---|---|
| **A. DTCG JSON as source, CSS emitted (chosen)** | A W3C community standard (first stable version 2025); typed; [Figma](https://github.com/c65llc/airframe/blob/main/docs/specs/2026-12-12-figma.md) and [Tokens Studio](https://github.com/c65llc/airframe/blob/main/docs/specs/2026-12-19-tokens-studio.md) interop later at little cost; CSS becomes one output among several | Teams with hand-written CSS tokens convert once (`airframe import css`) |
| B. CSS custom properties with structured comments | No migration for web teams | The comment grammar *is* the schema; every team writes CSS-with-annotations; favours web-first over native-first teams |
| C. YAML with Airframe's own schema | As typed as A | No ecosystem; rejected |

Airframe-specific facts live under `$extensions["com.c65llc.airframe"]`: tier, owning component, density values (or `densityReason`, why a component dimension is the same at every density; `chrome` is its older name, still read), retirement, emit targets.

**Consumer scanning.** Regex adapters per platform, keyed off the emitted names, which are deterministic: `var(--x)` in CSS, `DesignTokens.x` in Swift and Kotlin, `{StaticResource X}` / `{ThemeResource X}` in XAML. Per-language parsers are not worth the dependency.

**Hand-written wrappers.** Native code often reads tokens through hand-written layers over the generated files (extension properties, composition locals). So `airframe.yaml` takes a declared **wrapper map** per platform: a symbol pattern mapped to the token it reads, plus explicit entries for irregular names. Consumer rules count a read through a wrapper exactly like a direct one. A wrapper symbol the map does not cover is reported as `wrapper-unmapped`, never silently skipped. Reads are always declared, never inferred.

## 6 · The design

### 6.1 Layout

```
airframe.yaml
design-system/                         # content root, configurable
  tokens/primitive.tokens.json         # tier 1: raw ramps and hues
  tokens/semantic.tokens.json          # tier 2: roles (surfaces, ink, edges, accent group)
  tokens/component.tokens.json         # tier 3: one component's box
  themes/{light,dark}.tokens.json      # appearance overrides (or $extensions modes)
  brands/<accent-group>.tokens.json    # per-app or per-brand accents
  components/<component-id>.yaml       # the inventory
  invariants.yaml                      # declared design invariants
  retired.yaml                         # retired tokens and treatments
  generated/                           # emitted, never hand-edited
```

Outputs go wherever each platform's `out:` says (§6.2).

### 6.2 `airframe.yaml`

```yaml
version: 1
content: design-system
gantry: gantry.yaml       # the Gantry project @ruling references resolve against; this is the default, used when the file exists
tiers:
  primitive: { readableBy: [semantic] }
  semantic:  { readableBy: [component, consumers, emitters] }
  component: { readableBy: [owner] }          # the owning component only, unless `shared: true`
modes:                    # every axis a token value may vary on
  appearance: { values: [light, dark], binding: runtime,  web: { light: ":root", dark: ["@media (prefers-color-scheme: dark) :root:not([data-theme='light'])", ":root[data-theme='dark']"] } }
  density:    { values: [compact, standard, relaxed], base: standard, binding: runtime, web: { attr: data-density, also: { relaxed: "@media (pointer: coarse)" } } }
  app:        { values: [drafts, edit, review, slides, tasks, wiki], base: drafts, binding: build, web: { attr: data-app }, group: accent }   # per-app accents
  swatch:     { values: from brands/swatches.tokens.json, binding: runtime, web: { attr: data-accent-swatch }, group: accent }  # user-chosen, retints live
  channel:    { values: [stable, next], base: stable, binding: build, web: { attr: data-channel } }   # a contextual override
# Every loaded axis has one BASE value: the one `$value` is, rendered when no attribute is set. It is the
# value whose only web selector is bare `:root` (appearance: light), else the axis's `base:`. A mode key
# never names a base value, and lint checks the base context (the unset render) like any other.
accentGroups: { required: [accent, accent-ink, accent-contrast, accent-on-ink, accent-soft] }   # any mode with `group: accent` must set all five
platforms:
  web:     { emit: css, out: dist/web/tokens.css, consumers: ["web/**/*.{css,tsx}"], externalProperties: ["--radix-*", "--font-*"],   # a var() of a library's property is foreign, not undeclared
             options: { declarations: { base: { color-scheme: light }, "appearance:dark": { color-scheme: dark } } } }   # plain declarations per mode key, at the top of its blocks
  apple:                   # emitters may fan out per build-bound mode value
    emit: [swift, colorsets]             # a shared .swift + one asset-catalog colorset per colour token (P3, light/dark)
    out: { swift: ios/Shared/DesignTokens.swift, colorsets: "ios/{app}/Assets.xcassets/Tokens/" }
    fanOut: app                          # one colorset set per app target, including AccentColor
    consumers: ["ios/**/*.swift"]
    wrappers:                            # hand-written layers over the generated code; a read through one counts like a direct read
      - root: Theme                      # `Theme.<member>`: members are the platform's generated names
        generated: true
      - root: AppTheme.spacing           # irregular names: map first, then patterns in order
        map: { small: gap, hairlineStrong: hairline }
        patterns: [ { match: '^(accent|ink|surface)Tone$', token: '{1}' } ]
  android:
    emit: [kotlin]
    out: { kotlin: "android/{app}/src/main/kotlin/DesignColorValues.kt" }   # out keys are emit formats
    fanOut: app
    options:                             # package is required; sharedOut is the shared DesignTokens file's path
      package: com.example.design
      sharedOut: android/shared/src/main/kotlin/DesignTokens.kt
      material3Scheme: { primary: accent, onPrimary: accent-contrast, primaryContainer: accent-soft }   # maps Material 3 ColorScheme roles to tokens; emits a light and dark scheme per appearance
    consumers: ["android/**/*.kt"]
  windows:
    emit: [xaml]
    out: "windows/{app}/DesignTokens.xaml"
    fanOut: app
    options: { gamut: clip-srgb }        # clip to sRGB; the default is CSS Color 4 gamut mapping
    consumers: ["windows/**/*.{xaml,cs}"]
  json:
    emit: [json]
    out: dist/tokens.json
naming: { css: "--{name}", swift: "DesignTokens.{camel}", kotlin: "DesignTokens.{camel}", xaml: "Design{Pascal}" }
# A token may override its spelling on one platform (`$extensions…names.swift: "hairline"`). That is
# ONE token with a platform spelling, not a second readable name, so the no-alias rule holds. Until their
# emitters read naming, css, json and colorsets accept only their default spelling (anything else is schema-invalid).
lint:
  rules: { fallback-literal: error, contrast-below: error }
```

A platform that emits `css` may declare `options.declarations`: plain CSS declarations that are not tokens, such as `color-scheme`, keyed by `base` (the `:root` block) or a mode key (`appearance:dark`, `appearance:dark+density:touch`). The css emitter writes them at the top of every block of that key, before the custom properties, in file order, and writes the key's blocks even when no token has a value there. A key that names an axis's base value, an unknown axis or value, or the same block twice is `schema-invalid`; so is a custom property (`--x`, which is a token's to declare) or a value holding `;`, `{` or `}`. They are a platform's, so an app that extends a base declares its own.

Every format `airframe.yaml` accepts is built: v0.5.0 builds the `css`, `json`, `swift`, `colorsets`, `kotlin` and `xaml` (WinUI 3 resource dictionaries) formats. With nothing left unbuilt, `emit-unsupported` is retired (v0.5.0); its rule page stays.

### 6.3 Records

**Token** (DTCG with extensions):

```json
{ "tabstrip": { "h": {
  "$type": "dimension",
  "$value": { "value": 36, "unit": "px" },
  "$extensions": { "com.c65llc.airframe": {
    "tier": "component", "component": "tabstrip",
    "density": { "compact": 32, "standard": 36, "relaxed": 40 },
    "emit": ["css", "swift", "kotlin", "xaml"] } } } } }
```

A colour `$value` may also be a relative colour, derived from another colour token by OKLCH channel arithmetic as CSS relative colour syntax derives one: `{"colorSpace": "oklch", "from": "{accent}", "components": ["l - 0.06", "c", "h"], "alpha": "alpha * 0.5"}`. It resolves per context after its source, is an alias edge for the alias rules, and is emitted everywhere as the colour it resolves to (see `docs/guides/colors.md`).

A literal colour may be written in sRGB, as DTCG writes one: `{"colorSpace": "srgb", "components": [0.2, 0.4, 1]}` (each channel 0 to 1), with an optional `alpha` and `hex`, or by its hex alone, `{"colorSpace": "srgb", "hex": "#3366ff"}`. It is converted to OKLCH when it is read (each channel rounded to 6 decimal places, as `airframe import` rounds) and is OKLCH from then on: every emitter writes it as it writes any colour, and it can be a relative colour's source. A `hex` written beside components, in either space, is checked against them (`color-hex-mismatch`, a warning).

**Component** (`components/tabstrip.yaml`). The inventory is built: `id`, `tokens`, `owners` and `shared` are checked against the token files, and the consumer rules read `owners`; `ruling` is resolved against Gantry when a `gantry.yaml` is present (`component-unruled`), and `implementations` and `hostedBy` are held complete and true (`component-incomplete`). `airframe show <component>` prints it (see `docs/guides/components.md`):

```yaml
id: tabstrip
noun: Tab strip
ruling: "@ruling:tab-strip"          # Gantry; required (component-unruled)
tokens: [tabstrip-h, tabstrip-max-w, tabstrip-gap]   # owned tier-3 tokens
owners:                              # files allowed to read the owned tokens
  - web/src/tabstrip/**
  - ios/**/TabStrip*.swift
hostedBy: null                       # or a container component id
implementations:                     # where each platform builds it; "n/a: reason" allowed
  web: web/src/tabstrip/TabStrip.tsx
  apple: ios/Shared/TabStrip.swift
  android: "n/a: phone uses @component:mobile-tab-bar"
  windows: windows/Shared/TabStrip.xaml
shared: false
```

**Invariant** (`invariants.yaml`, implemented). Kinds are generic:

```yaml
- id: accent-hue-stable
  kind: same-hue-across-appearances      # the accent hue never flips between appearances
  tokens: ["accent", "accent-ink"]
  forEach: accentGroup
- id: danger-hue-reserved
  kind: hue-reserved
  hue: 25
  tolerance: 8
  only: ["danger", "danger-*"]
- id: selection-text-contrast
  kind: contrast
  fg: accent-ink
  bg: accent-soft
  min: 4.5
  forEach: [accentGroup, appearance]
- id: row-label-contrast
  kind: contrast                         # bg may be a stack, bottom first: each layer composited over the one below in sRGB
  fg: label-primary
  bg: [bg-sidebar, fill-selected]        # the selected row's translucent fill over the sidebar; the bottom layer must be opaque
  min: 4.5
  forEach: [appearance]
- id: touch-floor
  kind: min-dimension
  match: "*-target*"
  min: 44
  densities: all
- id: chrome-neutral
  kind: max-chroma                       # v0.17.0: chrome colours carry no hue (OKLCH chroma at most max)
  match: "chrome-*"
  only: ["divider"]
  max: 0
```

**Retired** (`retired.yaml`). A retired token (`retired: true`) is still emitted, so code compiles while it migrates; a read of it, or a direct alias to it, is `retired-used`. Treatments with no token to delete are held by their spellings on every platform, matched one line at a time (`retired-used`):

```yaml
- id: flush-left-selection-bar
  ruling: "@ruling:selection-treatment"
  spellings:
    css: ["inset 3px 0 0", "border-left: 3px solid var\\(--accent"]
    swift: ["\\.frame\\(width: 3\\).*accent"]
  marker: audited-not-retired-treatment     # escape marker; requires a reason
```

### 6.4 Lint rules

| Group | Rules | Status |
|---|---|---|
| Source | `schema-invalid`, `token-unclassified`, `tier-violation`, `literal-in-semantic`, `density-missing`, `accent-group-partial`, `prefix-multiple-hues`, `alias-cycle`, `alias-unresolved`, `alias-type-mismatch`, `mode-ambiguous`, `mode-override-conflict`, `token-duplicate` (v0.17.0), `color-hex-mismatch` (v0.21.0), `mode-base-value`, `emitted-stale`, `not-formatted` | v0.1.2 |
| Invariant | `contrast-below`, `hue-reserved`, `accent-flip`, `dimension-below`, `chroma-above` (v0.17.0) | v0.1.2 |
| Consumer | `reference-undeclared`, `token-owner-violation`, `primitive-read-by-consumer`, `fallback-literal`, `wrapper-unmapped` | v0.6.0 (see `docs/guides/consumers.md`) |
| Consumer | `retired-used`, `component-unruled`, `component-incomplete` | v0.7.0 (see `docs/guides/components.md`) |

- **Tiers:** a primitive aliases nothing; a semantic token reads primitives (never literals); a component token reads semantics and is read only by its owner.
- **Invariant findings** name the invariant ID, the token pair, the mode context and the measured value. Each is computed in every context it applies to, including the base context.
- **Consumer rules** scan each platform's `consumers` globs. Owners are declared, never inferred: inferred ownership produces more false positives than findings. `fallback-literal` catches `var(--x, 24px)` restating a token's value.
- Every rule reports the files scanned and references examined, and fails closed on an empty scan. An exemption uses a per-rule marker and requires a reason (`exemption-without-reason`).
- `airframe rules` lists every rule; each has a page at `https://airframe.uijig.com/rules/<rule>/`.

**Gate protocol.** `airframe lint --format gate` emits a JSON verdict with one check per rule, scanned counts, exemptions and a self-test: each rule must still fire on a fixture built to trip it and stay silent on a clean one, or the gate is not believed. In a repository that also uses Gantry, Airframe runs as one gate in Gantry's sweep, and a defect can owe a specific Airframe rule.

### 6.5 CLI

```
airframe init [--profile P]                       # v0.1.2; P is minimal (the default) or base, a project apps extend
airframe fmt [--check]                            # v0.1.2
airframe lint [--json|--format text|json|github|gate] [--strict]   # v0.1.2
airframe build [--check] [--platform <p>]...      # v0.1.2; --check = drift gate
airframe show <token|component> [--json] [--component]   # v0.1.2 (token); v0.7.0 (component): its inventory, ruling status and readers
airframe explain <rule|token>                     # v0.1.2
airframe rules [--json] | schema <kind> | version # v0.1.2
airframe import css <files…> [--dry-run] [--force] # v0.2.0; adopt existing custom properties, equivalence-checked
airframe find <words>… [--file F] [--type T] [--retired] [--limit N] [--json]   # v0.8.0: ranks tokens by name, description and noun, with synonyms; --file keeps what F may read
airframe usages <token> [--platform P] [--json]   # v0.8.0: every consumer reference across platforms, owners marked, and direct aliases
airframe diff <ref-a> [<ref-b>] [--format text|md|json] [--exit-code]   # v0.8.0: token changes between git refs, or a ref and the working tree; read-only
airframe rename <old> <new> [--path a.b.c] [--dry-run] [--allow-manual]   # v0.9.0: codemod across token files, config, components, invariants and every consumer platform, then rebuild
airframe retire <token> | --treatment ID --spelling A=RE… [--ruling R] [--marker M] [--dry-run]   # v0.9.0: mark a token retired, or record a treatment in retired.yaml; lists what retired-used will report
airframe specimen [--out dir]                     # v0.9.0: swatch, type and spacing sheets as SVG, one set per fan-out value; not part of build
airframe skills install [--agent A]... [--dry-run] | list | hooks <agent|pre-commit> | mcp [--read-only] <agent>   # v0.10.0: install the agent skills (edited files staged under .airframe/pending/), print hook and MCP client configuration
airframe mcp [--read-only]                        # v0.10.0: MCP server on stdio; typed reads and previewed, versioned edits over the same core
airframe hook claude-code                         # v0.10.0: hidden; the Claude Code hook: checks the edited file with fmt and lint, exit 2 with the findings
airframe migrate                                  # planned
```

Exit status: 0 clean, 1 findings or drift, 2 usage or I/O error.

### 6.6 Surfaces (planned, except the Action, the AI skills, MCP, the PWA, the website, VS Code and the desktop app)

All surfaces share the Go core through its wasm build. `cmd/airframe-wasm` exposes `internal/wasmbridge`'s functions to JavaScript, each a JSON call over the project's files that returns what the CLI prints with `--json` (or the MCP tool returns), built by the same code: `lint`, `format`, `build`, `show`, `find`, `usages`, `canRead`, `diff` (between two file sets), `specimen`, `tokenSet` and `componentSet` (an edit computed, not written: its files, regenerated outputs, unified diffs and lint delta); and, for the UIs, `matrix` (every declared contrast pair per context, by lint's own evaluation and wording), `components` (every component as `show --component`, with the configured platforms), `scope` (which of a folder's files the project reaches) and `values` (every token resolved in the contexts asked for, with its fields, declaration line, emitted names and, for a file, `can_read`); and, for the editor, three questions about one consumer file: `refs` (its token references, as lint's consumer scanner finds them, in UTF-16 columns), `complete` (the tokens it may read, by `can_read`, each spelt as its adapter writes a reference) and `literals` (the tokens whose base value equals a literal, by the comparison `fallback-literal` makes, readable first, each with its replacement); and, for the colour picker, `gamut` (a DTCG or CSS colour as its canonical OKLCH and DTCG `$value`, whether it lies in sRGB and Display P3, and, for each platform format that writes a colour, the value exactly as that emitter writes it, by the emitter's own conversion, its gamut option and, when it had to be mapped, the deltaEOK of what is written). The web client is `@c65llc/airframe-core`, which runs the module in a worker.

- **PWA** (built, v0.11.0; hosted at `/app/` on the website): a tier browser with appearances side by side, density columns and an accent-group switcher; a contrast matrix of declared pairs with measured ratios; the component inventory with platform coverage and ruling links; usages per platform; a diff with swatches against a second folder or an imported `diff --format json` (git refs are the CLI's and the desktop app's); token and component editing with a preview, saved in place in Chromium and downloaded elsewhere, refused when the record changed on disk, with a colour picker for colour tokens that writes OKLCH and shows, per platform, what is written and where it is out of gamut (by `gamut`); the specimen sheets. Local-first and offline, with no server or telemetry. See `docs/guides/app.md`.
- **Website** (built): `https://airframe.uijig.com/`, an Astro Starlight site in `website/` built from the repository: the landing page, the guides, one page per rule at `/rules/<rule>/` (the URL every finding links to, checked against `airframe rules --json`), the spec, the JSON Schemas byte for byte at `/schema/v1/<name>.json`, and the PWA at `/app/`. CI builds and checks it; each stable release publishes it to the `live` branch, which Cloudflare Pages serves. See `docs/releasing.md`.
- **Tauri desktop app** (built, v0.13.0; see `docs/guides/desktop.md`): the same bundle with native filesystem access, a Tauri v2 window around the PWA's build (without source maps, service worker or test hook), as unsigned macOS (Apple silicon), Windows (x64) and Linux (x64) bundles attached to each release with their SHA-256. It opens a checkout by its path through the native folder dialog, remembers the last ten, and lints again when a file in the project's scope changes on disk (a watcher filtered by `scope`, passing over its own writes). Diff compares two git refs, or a ref and the working tree: Rust reads each ref's files, scoped by `scope`, with `internal/gitfs`'s read-only plumbing and scrubbed environment, taking only a branch or tag the repository lists, and `diff` compares them. The colour picker writes OKLCH and warns about gamut per platform, as in the PWA. Rust does file I/O, watching, git reads and windowing only: every path is confined to the opened root (no `..`, absolute path, link out of the root or `.git`), nothing is deleted, and the page's policy allows no network.
- **VS Code** (built, v0.12.0; see `docs/guides/vscode.md`): the `airframe-vscode` extension, a `.vsix` attached to each release with its SHA-256 (not on the Marketplace). The same wasm core runs in a worker thread in the extension host, one session per `airframe.yaml`, reading what `scope` names with unsaved buffers laid over the disk. Hover on any token reference (`var(--x)`, `DesignTokens.x`, a XAML key, a C# `Resources["X"]`, a wrapper read) showing value per appearance and density with a swatch, tier, owner and ruling; colour decorators; **tier-aware completion** that offers only tokens this file may read, so ownership is taught at the keystroke rather than in CI; diagnostics as you type, each linked to its rule page; a quick fix replacing a literal with the token whose value it matches; go to definition. The hover renders project text as untrusted, escaped Markdown, and the extension supports Restricted Mode fully: it never runs a program and saves nothing itself (a quick fix edits the open document; the token panel's Apply edits the token file and its outputs in the editor, open in a tab or not, and creates a missing output empty on disk, all unsaved). A hover answers in under 300 ms once a project of about 600 tokens and 2,000 consumer files has loaded.
- **CI:** the `c65llc/airframe@v0` Action runs `lint --format gate` and `build --check` (v0.1.2). `diff --format md` is available (v0.8.0): `docs/guides/reference.md` gives the job-summary step (`run: airframe diff "origin/$GITHUB_BASE_REF" --format md >> "$GITHUB_STEP_SUMMARY"` with `if: github.event_name == 'pull_request'`, and `fetch-depth: 0` or a fetch of the base ref), so reviewers see each colour's hex and oklch side by side. The Action's optional `diff-base` input runs that step for you on pull requests, fetching the base itself, and only warns when the diff fails.
- **AI skills** (built, v0.10.0): `airframe` (before styling anything: find the role token, check this file may read it), `airframe-add-token` (tier, density values, emit targets), `airframe-component` (inventory entry and ruling reference), `airframe-adopt`. `airframe skills install` writes them for Claude Code, Cursor, Copilot, Codex, Gemini and Aider, keeping an edited file and staging the new version under `.airframe/pending/`; `skills hooks` prints the hook configuration (Claude Code's runs the hidden `airframe hook claude-code`) and `skills mcp` the MCP client configuration. See `docs/guides/agents.md`.
- **MCP (`airframe mcp`)** (built, v0.10.0): reads `airframe_find`, `airframe_show`, `airframe_usages`, `airframe_can_read` (file and token: allowed, and why), `airframe_lint`, `airframe_diff`, `airframe_specimen` (SVG, so a model can see the palette), `airframe_contrast` (the contrast matrix, as `airframe contrast --json`; v0.17.0) and `airframe_rules`; writes `airframe_token_set` and `airframe_component_set`, each going through edit, `fmt` and build, with a preview (`full` or `diff`), a `recordVersion` per record that refuses a conflicting `baseVersion`, and a refusal of any edit that would not load or build. `--read-only` offers only the reads. Results fence the project's text as untrusted data, and every call writes an audit line to stderr. See `docs/guides/agents.md`.

### 6.7 Roadmap

1. **Core** (v0.1.2): DTCG parsing, modes, source and invariant lint, `fmt`, CSS and JSON `build`, the gate protocol with self-test, the GitHub Action.
2. **Importer** (v0.2.0): `airframe import css`, with a semantic-equivalence check: for every mode combination, each custom property resolves to the same value in the old and generated CSS.
3. **Native emitters** (done: Apple, Android and Windows, each with its guide): Swift and asset-catalog colorsets (done: Apple, with per-app fan-out and gamut handling; see `docs/guides/apple.md`), Kotlin/Compose with an optional Material 3 scheme (done: Android, with per-app colour values; see `docs/guides/android.md`), and WinUI 3 XAML resource dictionaries with theme dictionaries and high-contrast system colours (done: Windows, with per-app dictionaries; see `docs/guides/windows.md`).
4. **Consumer rules,** with the wrapper map (done, v0.6.0: `reference-undeclared`, `token-owner-violation`, `primitive-read-by-consumer`, `fallback-literal` and `wrapper-unmapped`, with the component loader; see `docs/guides/consumers.md`).
5. **Components and retired treatments** (done, v0.7.0: the inventory, `component-unruled`, `component-incomplete`, `retired-used` and `show <component>`; see `docs/guides/components.md`).
6. **Reference commands** (done: `find`, `usages` and `diff` in v0.8.0, with `airframe schema find|usages|diff`; `rename`, `retire` and `specimen` in v0.9.0; see `docs/guides/reference.md`).
7. **Skills and MCP** (done, v0.10.0: the four skills, `skills install|list|hooks|mcp`, the `hook claude-code` command and `airframe mcp` with eight read and two write tools; see `docs/guides/agents.md`).
8. **PWA** (done in v0.11.0; see `docs/guides/app.md`), and the **website** that hosts it at `/app/` (built in v0.11.1; see `docs/releasing.md`), then **VS Code** (built in v0.12.0; see `docs/guides/vscode.md`), then **Tauri** (done in v0.13.0; see `docs/guides/desktop.md`).

All of it is in scope for 1.0.

### 6.8 Prior art

- **Declare** (davidtemkin/declarelang): findings carry a code and an applicable rewrite, and `airframe explain <rule|token>` follows the same idea. Declare's principle that every dependency must be *visible* to the compiler is the one behind declared owners and the wrapper map: never infer a read.
- No Declare theme emitter in v1. It is an easy emitter to add once someone needs it.

## 7 · Left to the implementer

- The gamut-mapping algorithm: state it; CSS Color 4's is the default.
- `find`'s ranking: token descriptions plus role-name matching are enough; no embeddings required.
- The codemod engine for `rename`: textual, driven by the naming table, per platform.
