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

Every answer comes from Airframe's own core, compiled to WebAssembly and
run inside the extension: the same code as the `airframe` CLI. The
[guide](https://github.com/c65llc/airframe/blob/main/docs/guides/vscode.md)
covers every feature and setting.

## Install

The extension is not on the Marketplace yet. Download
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

The extension only reads. In a workspace you have not trusted (Restricted
Mode) everything works as in a trusted one: it never runs a program, never
writes a file itself (a quick fix edits the open document, which you
save), and sends nothing anywhere.
