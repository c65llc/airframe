// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The commands. airframe.usages lists a token's usages (the core's
// usages) in a quick pick and opens the one chosen; airframe.showToken
// opens a token as `airframe show <token> --json` prints it (the core's
// show), in a read-only document; airframe.openApp opens the web app
// at airframe.uijig.com/app/. Each takes a token name, or uses
// the reference under the cursor, or asks. airframe.showTokens, the token
// panel, is registered by extension.ts (panel.ts).

import * as vscode from "vscode";

import type { Projects, Project } from "./projects.ts";
import type { TokenProviders } from "./tokens.ts";
import { refAt } from "./tokens.ts";

export const USAGES = "airframe.usages";
export const SHOW_TOKEN = "airframe.showToken";
export const OPEN_APP = "airframe.openApp";
export const SHOW_TOKENS = "airframe.showTokens";

/** The read-only documents showToken opens: airframe-token:/<project root path>/<token>.json. */
export const TOKEN_SCHEME = "airframe-token";

/** Where openApp goes: the web app, hosted on the website. */
export const APP_URL = "https://airframe.uijig.com/app/";

/** label is s as a quick pick shows it: a quick pick renders $(name) as an icon, so "$(" is broken. */
export function label(s: string): string {
  return s.replace(/\$\(/g, "$ (");
}

/** One location a quick pick offers. */
interface UsageItem extends vscode.QuickPickItem {
  uri: vscode.Uri;
  range: vscode.Range;
}

export class Commands implements vscode.Disposable {
  private readonly projects: Projects;
  private readonly providers: TokenProviders;
  private readonly subscriptions: vscode.Disposable[];

  constructor(projects: Projects, providers: TokenProviders) {
    this.projects = projects;
    this.providers = providers;
    this.subscriptions = [
      vscode.commands.registerCommand(USAGES, (token?: unknown, root?: unknown) => this.usages(token, root)),
      vscode.commands.registerCommand(SHOW_TOKEN, (token?: unknown) => this.showToken(token)),
      vscode.commands.registerCommand(OPEN_APP, () => vscode.env.openExternal(vscode.Uri.parse(APP_URL))),
      vscode.workspace.registerTextDocumentContentProvider(TOKEN_SCHEME, { provideTextDocumentContent: (uri) => this.tokenText(uri) }),
    ];
  }

  dispose(): void {
    for (const d of this.subscriptions) d.dispose();
  }

  /**
   * target is the project and token a command is about: the token given
   * (in the project whose root is root, as the token panel names its own,
   * else in the active editor's project, or the only one), else the
   * reference under the cursor, else one picked from the project's tokens.
   */
  private async target(arg: unknown, root?: unknown): Promise<{ project: Project; token: string } | undefined> {
    const editor = vscode.window.activeTextEditor;
    const all = this.projects.all();
    // Only a root that is one of the projects' counts.
    const named = typeof root === "string" ? all.find((p) => p.root.toString() === root) : undefined;
    const project = named ?? (editor && this.projects.projectFor(editor.document.uri)) ?? (all.length === 1 ? all[0] : undefined);
    if (!project) return undefined;
    if (typeof arg === "string" && arg !== "") return { project, token: arg };
    if (editor) {
      const ref = refAt(await this.providers.refs(editor.document), editor.selection.active);
      if (ref && ref.token !== "") return { project, token: ref.token };
    }
    const model = await this.projects.model(project);
    const picked = await vscode.window.showQuickPick(
      [...model.tokens.values()].map((t) => ({ label: label(t.name), description: label(t.tier), token: t.name })),
      { title: "Airframe: choose a token", matchOnDescription: true },
    );
    return picked ? { project, token: picked.token } : undefined;
  }

  async usages(arg: unknown, root?: unknown): Promise<void> {
    const target = await this.target(arg, root);
    if (!target) return;
    const { project, token } = target;
    const usages = await project.core.usages(await this.projects.files(project), token);
    const items: UsageItem[] = usages.references.map((r) => ({
      label: label(`${r.file}:${r.line}:${r.col}`),
      description: label(r.raw),
      detail: label(`${r.platform} · ${r.via}${r.owner === false ? " · not an owner" : ""}`),
      uri: vscode.Uri.joinPath(project.root, ...r.file.split("/")),
      // A byte column: exact on the ASCII a reference is written in.
      range: new vscode.Range(r.line - 1, r.col - 1, r.line - 1, r.col - 1 + r.raw.length),
    }));
    const picked = await vscode.window.showQuickPick(items, {
      title: label(`Airframe: ${usages.references.length} usage(s) of ${token}`),
      matchOnDescription: true,
      matchOnDetail: true,
    });
    if (picked) await vscode.window.showTextDocument(picked.uri, { selection: picked.range });
  }

  async showToken(arg: unknown): Promise<void> {
    const target = await this.target(arg);
    if (!target) return;
    const uri = vscode.Uri.from({
      scheme: TOKEN_SCHEME,
      path: `${target.project.root.path}/${target.token}.json`,
    });
    const doc = await vscode.workspace.openTextDocument(uri);
    await vscode.window.showTextDocument(doc, { preview: true });
  }

  /** tokenText is the token a showToken document names, as `airframe show --json` prints it. */
  private async tokenText(uri: vscode.Uri): Promise<string> {
    const at = uri.path.lastIndexOf("/");
    const root = vscode.Uri.file(uri.path.slice(0, at));
    const token = uri.path.slice(at + 1).replace(/\.json$/, "");
    const project = this.projects.all().find((p) => p.root.path === root.path);
    if (!project) return `No Airframe project at ${root.fsPath}.\n`;
    try {
      return `${JSON.stringify(await project.core.show(await this.projects.files(project), token), null, 2)}\n`;
    } catch (err) {
      return `${err instanceof Error ? err.message : String(err)}\n`;
    }
  }
}
