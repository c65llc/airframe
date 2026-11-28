# Airframe 8c · The VS Code extension — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** a VS Code extension, `airframe-vscode`, that brings Airframe into the editor. It provides:
- hovers on every token reference, on every platform, showing the token's value per appearance and density with a swatch, its tier, owner and ruling;
- colour decorators on those references;
- completion that offers only the tokens the current file may read;
- lint diagnostics as you type;
- a quick fix that replaces a literal with the token whose value it matches;
- go-to-definition from a reference to the token's declaration.

The extension ships as a `.vsix` attached to each release.

**Architecture: port, don't reinvent.** Gantry, the sibling tool at `~/projects/gantry` (repository `c65llc/gantry`, same org and licence), ships the family's VS Code pattern in `web/vscode`. Port its structure with its tests, and change only what is Gantry-specific:

| Gantry | Airframe |
|---|---|
| `web/vscode/{esbuild.mjs,tsconfig.json,vitest.config.ts,package.json}` | `web/vscode/` (`airframe-vscode`) |
| `src/{core,worker,host,projects,diagnostics,glob,serial,ui}.ts` | the same files, on `@c65llc/airframe-core` and the `scope` bridge |
| `test/unit/*` with `vscode-stub.ts`; `test/integration/` with `@vscode/test-electron` | the same layout |
| `Makefile` `vscode-test`, `vscode-package`; `scripts/check-vsix.sh`; the `ci.yml` `vscode` job; release attachment | the same, adapted |
| `web/pnpm-workspace.yaml` entries for vscode (`allowBuilds`, `@vscode/vsce-sign: false`) | the same |

Pin exactly Gantry's versions of the extension's dependencies: `@types/vscode`, `@vscode/test-electron`, `@vscode/vsce` and `esbuild`. Use Gantry's `engines.vscode` floor, and run the integration tests in the same VS Code version as Gantry's CI.

The core stays the only logic. All of the features above come from the wasm core through the bridge. The extension never resolves a token, never computes a colour, and never matches a glob in TypeScript.

**Spec:** `docs/specs/2026-11-27-airframe-design.md` §6.6, the VS Code paragraph, and §6.7 item 8.

## Global Constraints

- SPDX headers on every source file.
- **Workspace trust.** In an untrusted workspace, the extension provides read-only features: hover, completion and diagnostics. The quick fix still edits only the open document, through VS Code's edit API. The extension never runs a binary and never writes a file outside the editor's edit API. Declare this with `capabilities.untrustedWorkspaces`, as Gantry does.
- **Performance.** On a project of about 600 tokens and 2,000 consumer files, a hover answers in under 300 ms once the project has loaded. The extension host is never blocked: core calls run in the worker thread.
- **Public repo.** No private names, paths or emails. No Gantry names in Airframe's extension, apart from provenance comments.

## Decisions

### New bridge functions (Task 1)

All of these are Go functions in `internal/wasmbridge`, each with a test against the consumer scanner or the CLI.

- **`refs`** takes `{files, file}` and returns every token reference in that one file, from the consumer scanner: `{line, col, endCol, raw, token, via, platform}`. A file outside every platform's consumers returns `[]`.
- **`complete`** takes `{files, file}` and returns the tokens `file` may read (`lint.CanRead`), each with the spelling the file's adapter uses:
  - CSS: `var(--x)`;
  - Swift and Kotlin: `<Type>.member`;
  - XAML: `{ThemeResource X}` for theme-varying tokens and `{StaticResource X}` otherwise;
  - C#: `Resources["X"]`.

  Each also carries `{tier, type, description, hex?}`.
- **`literals`** takes `{files, file, text}` and returns the tokens whose base-context value equals `text`, parsed as a CSS value with the same `cssvalue.Equal` that `fallback-literal` uses. They come readable first, each with the replacement spelling for this file's adapter.

Hover uses `show` plus `values` for the per-context grid, and the component's ruling status from `components`. Definition uses the `file:line` that `show` gives for the token's declaration.

### The extension (Tasks 2 and 3)

- **Activation:** `workspaceContains:**/airframe.yaml`.
- **Multi-root:** one project per `airframe.yaml`. Each file is mapped to its project by the `scope` bridge, as Gantry's `projects.ts` does.
- **Diagnostics:** lint runs on change, debounced by `airframe.lint.debounceMs` (default 300). It uses the open documents' unsaved text, overlaid on the files on disk. Each diagnostic links to its rule page through `codeDescription.href`, the finding's `docs` URL.
- **Hover:** shows a Markdown table, one row per appearance, plus columns for density when the token varies on it. It includes a swatch for colours, using a data-URI SVG drawn from the core's hex, and the tier, the owning component with its ruling status, and the description, escaped. Links go to Usages, through the `airframe.usages` command, and to the rule page when the reference has a finding.
- **Colours:** a `DocumentColorProvider` places a swatch on each colour reference, read-only. The colour presentation offers no edits.
- **Completion:** triggered inside a reference context: `var(--`, `<Type>.`, `{ThemeResource `/`{StaticResource `, `Resources["`, or a wrapper root. It offers the `complete` list with readability already applied. The detail line shows tier and value.
- **Quick fix:** on a `fallback-literal` diagnostic, or on a selected literal in a consumer file, a code action "Replace with token …" comes from `literals`.
- **Commands:**
  - `airframe.usages` shows a token's usages in a QuickPick, where choosing one opens the location.
  - `airframe.showToken`.
  - `airframe.openApp` opens the docs link. The app isn't hosted, so this falls back to the guide.
- **No webview** in this plan. A panel that reuses the PWA's views is a follow-up issue.

### Packaging (Task 4)

- `make vscode-package` produces `web/vscode/airframe-vscode-<version>.vsix`. The version comes from the release tag, or `0.0.0-dev`.
- `scripts/check-vsix.sh` checks the contents: the wasm, the worker, no source maps, and no `node_modules` that aren't bundled.
- `release.yml` builds and attaches the vsix and its sha256. Publishing to the Marketplace is not part of this plan; it needs the user's publisher account and is a follow-up issue.

## Review Focus

1. **Hover equals the CLI.** A hover on `var(--surface)` in a CSS file shows the same values as `airframe show surface --json` for each appearance and density. → Task 3, integration test.
2. **Completion honours ownership.** In a file that doesn't own `button-*`, those tokens aren't offered. A primitive is never offered. → Task 1 Go test; Task 3 integration test.
3. **Unsaved edits.** Diagnostics reflect the unsaved buffer. A token renamed in an unsaved token file makes the references to it show `reference-undeclared` before save. → Task 2 integration test.
4. **Untrusted content.** A token description containing Markdown or HTML (`<img onerror>`, a `command:` link) renders inert in the hover: `MarkdownString.isTrusted = false` and the text is escaped. → Task 3 unit test.
5. **Restricted Mode.** In an untrusted workspace, every feature still works read-only, and nothing writes or executes. → Task 2 integration test with the workspace untrusted.

---

### Task 1: Bridge additions

Add `refs`, `complete` and `literals` to `internal/wasmbridge` and the `web/core` typed wrappers, with Go tests and core tests. Run the full suite and `make web-test`, and confirm they pass. Commit `feat(core): refs, complete and literals for the editor`.

### Task 2: Extension scaffold, projects and diagnostics

Port Gantry's scaffold, worker, host, projects, glob and serial, and its diagnostics. Add the workspace entry. Write unit tests and the first integration test (lint-as-you-type, Restricted Mode). Commit `feat(vscode): the extension, with lint as you type`.

### Task 3: Hover, colours, completion, quick fix, definition, commands

Add unit tests, with the vscode stub, and integration tests for Review Focus 1, 2 and 4. Commit `feat(vscode): hover, colours, completion and quick fixes`.

### Task 4: CI, packaging, docs

- Add the `ci.yml` `vscode` job (xvfb, the VS Code test cache), `make vscode-test vscode-package`, `check-vsix.sh`, and the release attachment.
- Write `docs/guides/vscode.md`: install from the release's vsix, each feature, settings, Restricted Mode and privacy. Add a docs test that pins its settings and commands to package.json.
- Update the README and docs_test, marking the extension "(next release)". Update the spec's §6.6 and §6.7.
- Open the follow-up issues "vscode: publish to the Marketplace" and "vscode: a panel reusing the PWA's views".

Commit `feat: the VS Code extension end to end`.
