---
title: "VS Code"
---

# VS Code

The Airframe extension for VS Code (`airframe-vscode`) brings the design
system to the line you are writing. In a consumer file it shows what a
token reference is, offers only the tokens the file may read, lints the
project as you type, and offers to replace a literal with the token it
equals.

It answers exactly as the CLI does. The extension runs Airframe's own Go
core, compiled to WebAssembly, in a worker thread beside the editor: the
references, values, swatch colours, readability, findings and literal
matches are all the core's, never a second implementation in TypeScript.
It never runs a program, saves nothing itself (edits from the token panel
stay unsaved for you to review), and sends nothing anywhere.

The extension ships with v0.12.0, attached to it as
`airframe-vscode-<version>.vsix`.

## Install

Find `c65llc.airframe-vscode` in the [Visual Studio Marketplace](https://marketplace.visualstudio.com/items?itemName=c65llc.airframe-vscode) when a Marketplace release is available, or run `code --install-extension c65llc.airframe-vscode`. From the
[latest release](https://github.com/c65llc/airframe/releases/latest),
download `airframe-vscode-<version>.vsix` and `airframe-vscode.sha256`,
check one against the other, and install the extension:

```bash
sha256sum -c airframe-vscode.sha256     # macOS: shasum -a 256 -c airframe-vscode.sha256
code --install-extension airframe-vscode-<version>.vsix
```

Or, in VS Code, run **Extensions: Install from VSIX…** and choose the file.
It needs VS Code 1.105 or newer.

## Projects

The extension activates in a workspace that holds an `airframe.yaml`.
Every `airframe.yaml` in the workspace (outside `node_modules`) is a
project, with its own copy of the core, so a multi-root workspace or a
repository with several design systems works; a file belongs to the
nearest project above it. The extension reads each project as the web app
does: the core says which files the project reaches (`airframe.yaml`, the
content root, each platform's consumer files, the build outputs, the
Gantry rulings), and only those are read, never `.git` or
`node_modules`.

It follows the editor, not the disk: a file you have changed and not saved
is read as it is in the editor, by lint and by every feature below.

## Hover

Hover on a token reference in a consumer file, on any platform:
`var(--surface)` in CSS or a web component, `DesignTokens.surface` in Swift
or Kotlin, `{ThemeResource DesignSurface}` in XAML, `Resources["DesignSurface"]`
in C#, or a read through a declared wrapper root such as
`theme.space.small`. The card shows:

- the token's name, tier and type;
- its value per appearance, one row each, and per density, one column
  each, when it varies on density; a colour has a swatch beside its value.
  The values are the ones `airframe show <token> --json` resolves, in the
  same layout as the web app's token table;
- the component that owns it, with the component's ruling and that
  ruling's status;
- its description;
- the rule page of each finding on the reference;
- a **Usages** link, which runs **Airframe: Show Token Usages**.

An undeclared reference has no card: its `reference-undeclared` finding
says what is wrong.

## Colours

Every reference to a colour token has a swatch beside it, the token's value
in the first appearance, at every other axis's base. The swatches are
read-only: the colour picker they open changes nothing. To change a
colour, edit the token (or use the web app).

## Completion

Completion opens inside a reference: after `var(--` in CSS, after
`DesignTokens.` (the naming template's type) in Swift or Kotlin, after
`{ThemeResource ` or `{StaticResource ` in XAML, after `Resources["` in C#,
and after a wrapper root's `.`. It offers **only the tokens this file may
read**, as `airframe find --file` and the `airframe_can_read` tool decide:
a component's tokens only in the files its owners name (or everywhere, for
a shared component), never a primitive, never a retired token. Each item
is written as the file's platform spells it (a XAML colour as a
`ThemeResource`, any other resource as a `StaticResource`), and its detail
line shows the tier and the value.

## Lint as you type

The findings `airframe lint` reports appear in the Problems panel and on
the lines they name, as you type, each with its rule as the code and the
rule's page (`https://airframe.uijig.com/rules/<rule>/`) as its link. Lint
runs again once you pause typing (see `airframe.lint.debounceMs`), and
when a file of the project changes on disk. Rename a token in its token
file and, before you save, every reference to the old name shows
`reference-undeclared`.

## Quick fix

On a `fallback-literal` finding (`var(--x, #fff)`), or on a literal you
select in a consumer file, the light bulb offers **Replace with token …**
for each token whose base value equals the literal, by the same comparison
`fallback-literal` makes (`#fff` and `#ffffff` are the same colour; `8px` and
`0.5rem` are not the same length). Only tokens the
file may read are offered. On a finding, the token the `var()` already
reads is never offered as its own fallback, and **Drop the fallback**
turns `var(--x, #fff)` into `var(--x)`; it is the preferred fix when no
other token equals the literal. The fix edits the open document; nothing
is saved until you save it.

## Go to definition

**Go to Definition** (F12) on a reference opens the token's base
declaration in its token file.

## The token panel

**Airframe: Show Tokens** (`airframe.showTokens`), or the **Open in the
token panel** link on a token's hover, opens the panel beside the editor.
There is one panel per window, and it follows the project of the active
file. It reuses the web app's views, answered by the same core, and shows
three:

- **Tokens**: the project's tokens, each with its values per appearance and
  density. Its **Usages** button runs **Airframe: Show Token Usages**.
- **Contrast**: the readability of each foreground and background pair, per
  appearance.
- **Token edit**: change a token's value and preview what the change
  regenerates.

**Apply** makes one edit to the workspace: the token file and every
output Airframe regenerates from it. Nothing is saved. The panel reads
"Applied: changed N files. They are unsaved: save them with File: Save
All, or undo." Save them with **File: Save All**, or undo the edit as you
would any other. An output that does not exist yet is created empty on disk
and holds its content only in the editor until you save it.

Outputs are regenerated, not merged: if you have typed into an output
file and not saved, Apply overwrites those unsaved changes. Save or undo
your own edits to an output before you apply.

The panel applies only an edit its own core computed, to files inside the
project; it never writes into `.git` or `.vscode`, or outside the
project, and never deletes a file. When a file of the project changes
under it, the panel reloads and says "Reloaded: the editor's files
changed".

## Commands

| Command | ID | What it does |
| --- | --- | --- |
| Airframe: Show Tokens | `airframe.showTokens` | Opens the token panel beside the editor. |
| Airframe: Show Token Usages | `airframe.usages` | Lists every read of a token on every platform, as `airframe usages` does; choose one to open it. It asks about the reference under the cursor, or asks you to choose a token. |
| Airframe: Show Token | `airframe.showToken` | Opens the token as `airframe show <token> --json` prints it, in a read-only document. |
| Airframe: Open the Airframe App | `airframe.openApp` | Opens the web app, <https://airframe.uijig.com/app/>, in your browser. |

## Settings

| Setting | Default | What it does |
| --- | --- | --- |
| `airframe.lint.debounceMs` | `300` | How long, in milliseconds, the extension waits after your last keystroke before it lints the project again. |

## Restricted Mode and privacy

The extension supports
[Restricted Mode](https://code.visualstudio.com/docs/editor/workspace-trust)
fully: in a workspace you have not trusted, hover, colours, completion,
lint, the quick fix, the token panel and the commands work exactly as in
a trusted one, because none of them needs trust. The extension never
runs a program (not even the `airframe` CLI), saves nothing itself (a
quick fix edits the open document; the token panel's Apply edits the
token file and every output it regenerates in the editor, whether or
not a tab shows them, and creates a missing output empty on disk with
its text unsaved; you save, review or undo them), and has no
setting that names a program or a path.

A token's description and a component's ruling come from the project, so
the hover card treats them as untrusted: it is rendered as untrusted
Markdown with HTML off, and every piece of project text is escaped, so a
description cannot add a link, a command or an image. The two command
links, **Usages** and **Open in the token panel**, are the extension's own.

Nothing leaves your machine: the core runs inside VS Code's extension host,
and the extension makes no network request. **Airframe: Open the Airframe
App** opens a web page in your browser only when you run it.
