# Airframe for VS Code

Airframe's design tokens in the editor. Open a folder that holds an
`airframe.yaml` and, in every consumer file your platforms declare (CSS and
web components, Swift, Kotlin, XAML and C#):

- **Hover** on a token reference (`var(--surface)`, `DesignTokens.surface`,
  `{ThemeResource DesignSurface}`, a wrapper read) shows its value per
  appearance and density, with a swatch for a colour, its tier, the
  component that owns it and that component's ruling, its description, and
  a link to its usages.
- **Colour swatches** sit beside every colour reference.
- **Completion** offers only the tokens this file may read, so a component's
  tokens appear only in its owners' files and a primitive never does.
- **Lint as you type**: the findings `airframe lint` reports, on the lines
  they name, each linked to its rule's page, following your unsaved edits.
- **A quick fix** replaces a literal, or a `fallback-literal` fallback,
  with the token whose value it equals.
- **Go to definition** opens the token's declaration.
- **The token panel** (**Airframe: Show Tokens**, or the hover's "Open in the
  token panel" link) shows the project's tokens and their contrast, and
  edits a token, beside the editor.

Every answer comes from Airframe's own core, compiled to WebAssembly and
run inside the extension: the same code as the `airframe` CLI. The
[guide](https://github.com/c65llc/airframe/blob/main/docs/guides/vscode.md)
covers every feature and setting.

## Install

Find `c65llc.airframe-vscode` in the [Visual Studio Marketplace](https://marketplace.visualstudio.com/items?itemName=c65llc.airframe-vscode) when a Marketplace release is available, or run `code --install-extension c65llc.airframe-vscode`. You can also download
`airframe-vscode-<version>.vsix` from the
[latest release](https://github.com/c65llc/airframe/releases/latest), check
it against `airframe-vscode.sha256`, and install it:

```bash
sha256sum -c airframe-vscode.sha256
code --install-extension airframe-vscode-<version>.vsix
```

It needs VS Code 1.105 or newer, and activates in a workspace that holds an
`airframe.yaml`.

## Trust and privacy

The extension never runs a program and saves nothing itself. In a workspace
you have not trusted (Restricted Mode) everything works as in a trusted
one. A quick fix edits the open document, and the token panel's Apply
edits the token file and the outputs it regenerates in the editor, open
in a tab or not, creating a missing output empty on disk; none of them is
saved, so you review and save them, or undo. Nothing is sent anywhere.
