// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The extension's entry point, ported from Gantry's web/vscode. It
// activates in a workspace holding an airframe.yaml, finds every project,
// lints each as you type, and answers for the token references in its
// consumer files: hover, colour swatches, go to definition, completion
// and the literal quick fix, plus the Usages, Show Token and Open App
// commands, and Show Tokens, the token panel. Every answer comes from
// Airframe's core (airframe.wasm in a worker thread); the extension never
// runs a program and saves nothing: an edit applied in the token panel
// stays unsaved in the editor for the user to review.

import * as vscode from "vscode";

import { Commands, SHOW_TOKENS } from "./commands.ts";
import { createCore } from "./core.ts";
import { Diagnostics } from "./diagnostics.ts";
import { TokenPanel } from "./panel.ts";
import { CONFIG_GLOB, Projects } from "./projects.ts";
import { registerTokens } from "./tokens.ts";
import type { TokenProviders } from "./tokens.ts";

/** What activate returns, so the integration tests can see inside. */
export interface AirframeApi {
  projects: Projects;
  diagnostics: Diagnostics;
  providers: TokenProviders;
  commands: Commands;
  /** The open token panel, if any. */
  tokenPanel(): TokenPanel | undefined;
}

export async function activate(context: vscode.ExtensionContext): Promise<AirframeApi> {
  const dist = vscode.Uri.joinPath(context.extensionUri, "dist").fsPath;
  const output = vscode.window.createOutputChannel("Airframe");
  const projects = new Projects(() => createCore(dist));
  const diagnostics = new Diagnostics(projects, {
    debounceMs: () => vscode.workspace.getConfiguration("airframe").get<number>("lint.debounceMs", 300),
    log: (message) => output.appendLine(message),
  });
  const tokens = registerTokens(projects);
  const commands = new Commands(projects, tokens.providers);

  // An airframe.yaml created or deleted, or a folder added to the
  // workspace, can add or remove a project.
  const configs = vscode.workspace.createFileSystemWatcher(CONFIG_GLOB);
  const refresh = () => void projects.refresh();
  context.subscriptions.push(
    output,
    diagnostics,
    tokens.disposable,
    commands,
    projects,
    configs,
    configs.onDidCreate(refresh),
    configs.onDidDelete(refresh),
    vscode.workspace.onDidChangeWorkspaceFolders(refresh),
    vscode.commands.registerCommand(SHOW_TOKENS, (token?: unknown) =>
      TokenPanel.show(context, projects, typeof token === "string" && token !== "" ? token : undefined),
    ),
    { dispose: () => TokenPanel.current?.dispose() },
  );
  await projects.refresh();
  return { projects, diagnostics, providers: tokens.providers, commands, tokenPanel: () => TokenPanel.current };
}

export function deactivate(): void {
  // context.subscriptions disposes everything.
}
