// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The extension's entry point, ported from Gantry's web/vscode. It
// activates in a workspace holding an airframe.yaml, finds every project,
// lints each as you type, and answers for the token references in its
// consumer files: hover, colour swatches, go to definition, completion
// and the literal quick fix, plus the Usages, Show Token and Open App
// commands. Every answer comes from Airframe's core (airframe.wasm in a
// worker thread); the extension never runs a program and never writes a
// file.

import * as vscode from "vscode";

import { Commands } from "./commands.ts";
import { createCore } from "./core.ts";
import { Diagnostics } from "./diagnostics.ts";
import { CONFIG_GLOB, Projects } from "./projects.ts";
import { registerTokens } from "./tokens.ts";
import type { TokenProviders } from "./tokens.ts";

/** What activate returns, so the integration tests can see inside. */
export interface AirframeApi {
  projects: Projects;
  diagnostics: Diagnostics;
  providers: TokenProviders;
  commands: Commands;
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
  );
  await projects.refresh();
  return { projects, diagnostics, providers: tokens.providers, commands };
}

export function deactivate(): void {
  // context.subscriptions disposes everything.
}
