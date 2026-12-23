---
art:
  image: /tutorials/tokens/inspect.webp
  tools: [airframe]
  alt: "The Airframe web app with the Tokens view and a token in the Inspector."
---

# The web app

Airframe's web app opens a project folder in the browser and lets you
browse, check and edit its design system: the tokens with their values in
every appearance and density, the contrast pairs, the components, who reads
each token, what changed since another version, and the specimen sheets.

It shows exactly what the CLI computes. The app runs Airframe's own Go
core, compiled to WebAssembly, in a worker: lint, resolution, contrast,
naming, diff and every edit are the core's, never a second implementation
in the browser. Nothing leaves your machine. There is no server, no
account and no telemetry, and the app uses your system's own fonts. Only if you set up the [Agent panel](agent-panel.md) does the app send anything: the project's files go to the AI provider or coding agent you chose, as the agent reads them.

The app ships in v0.11.0. The website publishes it at
`https://airframe.uijig.com/app/` with each release after v0.11.0; you can
also run it from this repository (see
[Running it locally](#running-it-locally)).

## Opening a project

The start screen (`#/`) shows the app's icon, name and tagline, and
offers four ways in:

- **Open Folder…** (Chromium browsers: Chrome, Edge, Arc, Brave). Choose
  the folder that holds `airframe.yaml`. The browser asks once whether
  Airframe may edit the files in it; the app then reads and writes them in
  place. The folder is listed under Recent, so you can reopen it in one
  click; the browser asks again for access when you do.
- **Open Folder (View Only)…** (Firefox and Safari, which cannot write to a
  folder), or drop the folder on the page. You can browse and edit, and
  your changes are collected for you to download (see
  [Saving](#saving-by-browser)).
- **New Project…** (Chromium browsers and the desktop app; also File →
  New Project…) is `airframe init`. Pick a profile, **App design system**
  (`minimal`, the default) or **Shared base** (`base`, a project other
  apps extend), then **Choose Empty Folder…**. Airframe writes the files
  `airframe init --profile` writes, `airframe.yaml` last, so a folder it
  could not finish never looks like a project, and opens the new project.
  A folder that holds anything, hidden files included, is refused and
  nothing is written. If a write fails part way, the message says to
  delete what was written and retry in an empty folder.
- **Open Example Project**: the `testdata/demo` project from this
  repository, held in memory: two platforms, appearance and density, a
  ruled component and two contrast invariants. It lints clean but for one
  contrast pair it fails on purpose, so each view has something to show.

### What the app reads

The app asks the core which files the project reaches, the same way the
CLI decides what to load, and reads only those:

- `airframe.yaml` and everything under the content root (token files,
  `invariants.yaml`, components, retired treatments);
- each platform's consumer files, as its `consumers` globs match them;
- `gantry.yaml` and its rulings, when the project uses Gantry;
- the build outputs, so lint can tell whether they are stale. An output
  over 1 MiB is left out, and lint then reports it as stale;
- the files components name as their implementations, by name only: lint
  only checks that they exist.

A project whose `airframe.yaml` has an [`extends`](extends.md) block is
read with its base from the vendored copy in `.airframe/base/<name>/`,
with `airframe.lock.json`, which it checks the copy against: the app has
no git to fetch the base with. `airframe extends vendor` writes the copy
([In the web, desktop and VS Code apps](extends.md#in-the-web-desktop-and-vs-code-apps));
without one, the project reports `extends-unsupported` and does not load.
Base tokens are read-only in the app, and nothing is written into the copy.

It never reads `.git` or `node_modules`. This is the one place the app and
the CLI can differ: a consumer glob that reaches into `node_modules` is
scanned by the CLI and not by the app.

A project opens in a window with three parts. The **sidebar** on the left
holds the current view's navigator (on Tokens: Find, the tiers and their
groups with counts, and Readable by file). The **toolbar** holds the
project menu (the project's name, with whether your changes are saved
under it), the view switcher, the problems indicator (the error or
warning count, linking to the lint findings) and the Agent and Inspector
toggles. The **right pane** shows the Inspector or the Agent panel. There
is no footer.

The project menu has **Import CSS…**, Open Folder…, the recent projects, **Format Files**
(`airframe fmt`) and **Build Outputs** (`airframe build`), which write
only the files they change, **Export for Figma**, **Export Specimen
Sheets**, **Declare Starboard Widget…**, **Retire Treatment…**, **Extract Patterns…**, About Airframe (the
version, the license, and the docs and source) and **Close Project**,
which goes back to the start screen. Export for Figma writes the folder
Figma's variables import reads into the project, at the out of the
platform that emits `figma` or at `<content>/generated/figma/` when none
does; in a view-only folder it waits with your other changes for download
([Figma](figma.md)). Export Specimen Sheets is `airframe specimen`: it
writes the colour, type and spacing sheets, one set per fan-out value, as
SVG to `<content>/generated/specimen/`, each only when it changed.
Declare Starboard Widget… is `airframe widget declare`: it reads the Starboard project in the same folder, lists its
widgets, shows the tokens declaring one would mint, and saves the widget's
token file and component, refusing while that would leave the project with
errors.
Retire Treatment… is `airframe retire --treatment`: give the treatment's
id, its spellings (an adapter and an RE2 pattern each) and optionally the
ruling and the exemption marker; it lists the uses lint's `retired-used`
will then report, and adds the entry to `retired.yaml`. A token is retired
from its edit form. Extract Patterns… is `airframe extract`: it lists the HTML boards the
`comps:` globs in `airframe.yaml` match and, for the one you pick, each class
the board repeats, its kind, whether a component models it, and what each of
its properties reads (a token, a custom property that is not a token, or a
hardcoded value). It writes nothing.
Import CSS… is `airframe import css`: choose one or more stylesheets
and the dialog shows what the import makes of them (its findings, the
summary line the CLI prints, and the token files it writes); **Import**
writes `<content>/tokens/primitive.tokens.json` and
`semantic.tokens.json` once the CSS Airframe would generate is proved to
match the stylesheets. Stylesheets are read in the order you picked them,
a later one's declaration winning, as with the CLI's arguments; two with
the same name are refused. Existing token files are replaced only when you
tick **Replace**; an import that would leave an earlier import's file
behind is refused, as the app never deletes a file (delete it yourself,
or run `airframe import css --force`). The start screen is the only screen
with the app's name; the version is only in About.

## The views

<figure class="shot">
  <a href="/tutorials/tokens/table.webp"><img src="/tutorials/tokens/table.webp" width="1400" height="880" alt="The Tokens view of the Greenhouse example: primitives with light and dark columns." loading="lazy" decoding="async"></a>
  <figcaption>The Tokens view. The views across the top are listed below; the Inspector and Agent share the right pane.</figcaption>
</figure>

- **Tokens** (`#/tokens`): every token, in sections by tier (primitive,
  semantic, component) and grouped by the first segment of its path.
  - Each appearance value has its own column, side by side. When a token
    varies on density, a group of density columns shows each density's
    value.
  - A colour is a swatch with its hex and OKLCH written beside it; any
    other value is its CSS value.
  - **Build and accent** sets the axes that are not side by side: the
    build-bound and fan-out axes, and `group: accent` axes. The values
    follow.
  - **Find** searches the tokens by what they are for, as `airframe find`
    does, while you type, and lists the best match first.
  - A mode column none of the shown tokens varies on is left out; **Show
    every mode column** brings it back.
  - The tier and group chosen in the sidebar are in the address
    (`#/tokens?in=primitive/sand`), so a link opens the same rows.
  - **Readable by file** takes a consumer file, such as
    `web/src/App.tsx`, and keeps the tokens it may read, each with the
    reason; uncheck "Show only the tokens it may read" to see the refusals
    too.
  - A token's name opens the inspector (`#/tokens/<name>`): its value in
    each mode, with the alias chain behind it, the names each platform's
    emitter writes for it, and links to its usages and its edit page.
  - **Rename…** in the inspector is `airframe rename`: give a new name (and
    a dotted path when the name alone cannot say where it goes) and it
    shows the plan, with each file and line under **Where it changes**, then
    writes the token files, `airframe.yaml`,
    components, invariants, every platform's consumer files and the rebuilt
    outputs as one change. It refuses what the command refuses. References
    it cannot rewrite (a pattern wrapper's read) are listed, and it writes
    the rest only once you check that you will finish those by hand, as
    `--allow-manual`. A colorset the rename leaves stale is named for you to
    delete, since the app deletes nothing. Gantry rulings that cite the
    token keep the old name: the dialog lists each one, with a link to
    amend it in Gantry. **Undo**, beside the message, puts a rename back.
    Following a base's rename
    (`--base`) stays a command, run after `airframe extends update`. Not in
    the VS Code panel.
- **Contrast** (`#/contrast`): every contrast pair `invariants.yaml`
  declares, measured in each context it applies to (appearance under each
  accent value). Each cell gives the ratio as lint writes it, the minimum,
  and pass or fail in words. A failing one links to the foreground
  token's editor, which offers the nearest token that passes, or, for a
    primitive, the nearest passing colour. Filter to the
  failing checks, or to one rule, here or in the sidebar. The rules
  themselves follow the matrix.
- **Components** (`#/components`): each component's noun, rulings and
  their status, and on each platform its implementation, its `n/a` reason, or
  **missing**. A component's page (`#/components/<id>`) adds its
  description and variants, and lists the tokens it owns, its owners and hosts, and the files that read its tokens on
  each platform, with counts.
- **Usages** (`#/usages/<token>`): every read of a token, by platform, at
  file, line and column: the text as written, whether it is direct or
  through a declared wrapper, and, for a component's token, whether the
  reader owns it. Then the tokens that alias it.
- **Diff** (`#/diff`): see [Diff](#diff).
- **Lint** (`#/lint`): every finding, errors first, each linking to its
  rule's page and to the token or component it names.
- **Specimen** (`#/specimen`): the sheets `airframe specimen` draws
  (colours, type and spacing), with a variant picker for a project that
  fans out.

## Editing

A token's edit page (`#/tokens/<name>/edit`) opens with its value, a
colour's light value beside its dark one. Each has a menu of the tokens it
can alias and fields for a value of its own: a number and unit for a
dimension or duration, a named or drawn curve for an easing, a duration,
delay and easing for a transition, with a preview to play. **As written in
the file** shows the same value as DTCG JSON, an alias in quotes, such as
`"{gray.50}"`, or a literal object; type there if you would rather, or for
a value with no fields, such as a calculation. Folded below are the density
values, other variations, type, tier and outputs (with a dimension's XAML
resource type, `xaml`, see the [Windows guide](windows.md)) and its name in
each output. A component's (`#/components/<id>/edit`) has its noun,
description, rulings (one per line), tokens, variants, owners, host, shared
flag, an implementation for each platform and its runtime contract.

Under a colour's value, **Contrast** lists every declared pair the colour
is in, or that your change affects: its ratio as it would be, the least it
needs, and what it was. **Use sand-500: 5.28:1** puts the nearest one that
passes in the field. While the colour picker is open it says how many of
those checks the colour being chosen would fail.

What you type is kept until you save or discard it, also while you look at
another page: the toolbar says **Unsaved changes** and the sidebar marks the
record **Not saved**. A saved edit can be taken back with **Undo** beside
the message, **Undo** in the project menu, which names the edit, or ⌘Z (Ctrl+Z) outside
a text field, while the project is open. ⌘Z on a page with something typed
and not saved takes that back first. When another program changed a file
since, the app says which and writes nothing. The desktop app also keeps a
[History](desktop.md#undo-and-history).

An empty dark value shows the colour it takes from the base. A transition
whose easing is a spring says so: iOS and Android play the spring's own
physics, so its Duration changes only the web and platforms without springs.

### The colour picker

A colour token's value fields (its value, and each density and mode
value) have **Pick a colour**. The picker starts from the field's OKLCH
literal or, for an alias, the token's resolved value. Set lightness,
chroma, hue and alpha, or take a colour from your system's picker (sRGB),
which opens on the nearest sRGB colour.
It shows the colour's OKLCH, whether it fits sRGB and Display P3, and a
row for each platform format that writes a colour (CSS, Apple colorsets,
Kotlin, XAML): the gamut option that maps it, the value exactly as
`airframe build` would write it, and, where the colour lies outside the
space that format writes, a warning with the colour difference (ΔE, in
OKLab) between your colour and what is written. **Use this colour** puts
the colour into the field as a DTCG OKLCH object; Preview and Save as for
any edit. Every conversion is the core's (its `gamut` function): the
picker computes no colour itself. The desktop app has the same picker.

The form starts from the record as it is, and an edit changes only the
fields you change. **Preview** shows what the edit would do, as the CLI's
`airframe mcp` tools compute it: the unified diff of every file it writes,
the outputs it regenerates, and the lint findings it would add or resolve.
An edit that would leave the project not loading or not building is
refused, and the preview says why. You can also save straight away:
**Save** says when the edit adds lint errors ("Save with 2 contrast
errors"). The preview opens beside the form, or under it in a narrow
window. The record's source file is shown below the form, read-only.

### Saving, by browser

**Save** writes the edited sources and the regenerated outputs together,
formatted as `airframe fmt` formats them.

- **Chromium**, with a folder opened in place: the files are written to
  the folder.
- **Firefox and Safari**, or any folder opened view only: the changes are
  kept, and the toolbar says **Not saved to disk** with their count. Open it
  and choose **Download changes**: one file downloads as itself, several
  as a zip of project-relative paths. Copy them into the project.
- **The example** lives in memory: saving changes it for the session.

### Changed on disk

The app never writes over someone else's change. Before it saves an edit,
it reads the record's source file again; if an editor, an agent or a `git
checkout` changed it since your preview, nothing is written and the app
says **the record changed on disk; reload**. Choose **Reload**, check the
record as it is now, and make your edit again. Separately, every save
checks each file it writes, and coming back to the window checks them
all: a file changed outside the app is reloaded ("Reloaded: changed on
disk") rather than overwritten.

## Diff

The diff shows how the open project's tokens differ from another version
of them: added, removed, possibly renamed (a removed and an added token
with the same values everywhere) and changed tokens, each changed value
with its before and after swatch in each context. Two ways to get the
other version:

- **Compare with a folder…**: open a second folder, such as a checkout of
  another branch or tag. It is read view only, with the same rules as
  opening a project.
- **Import a diff JSON…**: the report `airframe diff --format json`
  printed, shown as the CLI wrote it.

A browser cannot read git, so comparing with a git ref is the CLI's:
`airframe diff main`, or `airframe diff main --format json > diff.json` to
import the result here. The [desktop app](desktop.md) compares git refs
itself.

After comparing, **Download review notes** exports the comparison, provenance,
mode-specific changes and a fresh lint snapshot for the current open project.
The notes identify the lint snapshot separately from the compared revisions.

On desktop with a local coding agent selected, **Prepare PR request** opens an
editable, unsent request in Agent. Existing unsent text is preserved. Review it
and press Send to ask the agent to inspect actual repository changes, run checks
and prepare a concrete draft PR proposal before publication approval. Changing
projects clears queued requests and unsent agent text.

## Offline and privacy

After its first load the app works offline: a service worker keeps the
app, the core and the example. When a new version is
available, the app says so and reloads when you choose.

Installed as an app (from the browser's install button), its window's
title bar and its splash screen are white: the web app manifest has one
theme colour. The window the app draws is neutral grey, light or dark as
your system is, with no colour of its own: the only colours on screen are
your design system's (and the red and amber of error and warning glyphs).

Your project never leaves the browser. The app makes no request to any
other origin (its Content-Security-Policy forbids it), has no account and
collects nothing. Recent folders are remembered in the browser's own
storage, on this machine only.

## Running it locally

From the repository root, with Go and Node (the version in `web/.nvmrc`)
and corepack's pnpm:

1. `make wasm web-install` builds the core to WebAssembly and installs the
   web workspace from its lockfile.
2. `pnpm -C web build` builds the core's client and the app.
3. Either `pnpm -C web/app dev` for the development server, or
   `pnpm -C web/app preview` to serve the production build, which is what
   works offline. Open the address it prints, under `/app/`.

The `pnpm -C …` commands run from the repository root, where corepack
does not see `web/package.json`'s `packageManager` pin and runs your
default pnpm, which must then be that version. Inside `web/` corepack uses
the pin itself, as the `make` targets do: there, `pnpm build` and
`pnpm --dir app dev` are the same steps.

`make web-test` runs the web workspace's lint, build and tests, and
`make web-e2e` its end-to-end tests in Chromium, WebKit and Firefox.

## Runtime contracts and mode axes

Open a component's Edit form to change its runtime properties, named state presets
and event payload references. Each has fields of its own and its JSON object as written in the file, and validates
against the component contract before Save. Token properties continue to use the
typed token editor and its variation/inheritance controls.

Open Modes to edit an axis, or name a new one and choose **Add axis**. Edit its values
(named, or read from a token file), base, when a mode is chosen (while the app runs, or
when it is built), group and how a web page picks a mode.
Preview validates the whole project, including every token mode and native emitter.
A runtime axis needs its base value. Remove this axis is refused when existing
records still reference it. Save uses the same conflict guard and regenerated-output
transaction as component/token edits; unrelated configuration fields are preserved.

Inherited mode axes open with their complete effective definition in Modes. Editing
only the web selector spelling creates a valid local override while preserving the
inherited values, base, binding and group. Save/reopen retains the override and does
not write into the vendored base.

### Downstream token impact

On a token's Usages page, select **Show downstream impact** to see the tokens
that depend on it, the chain to each dependent and the consumer locations that
read that dependent. Results are grouped by effective mode context, including
composite-property references and relative colors. A dependency means a value
may change; the edit preview's lint delta reports actual invariant regressions.
Turn the option off to return to direct reads and aliases.
