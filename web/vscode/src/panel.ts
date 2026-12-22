// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token panel (airframe.showTokens), ported from Gantry's panel.ts:
// web/app's own Tokens, Contrast and token edit views, built for a webview
// as dist-embed/ (web/app/src/embed.tsx), beside the editor. The page runs
// no core: every read, core call and write is a message
// (web/app/src/host/vscode-messages.ts), checked here before anything acts
// on it, and answered from the project's WorkspaceHost (unsaved buffers
// laid over the disk) and its core session, on the extension's own read of
// the project. A write is taken only when it is exactly the edit result
// this panel's core produced and still holds (HeldEdit), and it lands as
// one WorkspaceEdit that is never saved: the files show changed in the
// editor, for the user to review, save or undo. The panel follows the
// active editor's project, and tells the page when that project changes.

import { randomBytes } from "node:crypto";
import { lstat, realpath } from "node:fs/promises";
import { basename, dirname, isAbsolute, relative, sep } from "node:path";
import { isDeepStrictEqual } from "node:util";

import * as vscode from "vscode";

import type { ContrastRuleSetArgs, ComponentSetArgs, EditResult, Files, TokenSetArgs } from "@c65llc/airframe-core";

import { checkToExtension } from "../../app/src/host/vscode-messages.ts";
import type { ContrastTestFields, EmbedConfig, FromExtension, TestStatus, ToExtension, VariantControlAction, PropertyControlAction, ContractControlAction } from "../../app/src/host/vscode-messages.ts";

import { USAGES_COMMAND } from "./card.ts";
import { csp, pageHtml } from "./page.ts";
import type { PageParts } from "./page.ts";
import type { Project, Projects } from "./projects.ts";

// The page builders live in page.ts, which needs no editor, so the e2e harness builds the very page the panel serves.
export { csp, pageHtml };
export type { PageParts };

export const PANEL_VIEW_TYPE = "airframe.tokens";
/** Set by the integration tests' runner only: turns on the panel's test-only messages. */
export const PANEL_TEST_ENV = "AIRFRAME_PANEL_TEST";
/** How long after the last change to the project the page is told to check it again. */
const RELOAD_DELAY_MS = 300;
/** What the command says when there is no project to show. */
export const NO_PROJECT = "No Airframe project is open: open a folder holding airframe.yaml.";

/** A reply to one of the page's requests. */
export type Reply = Extract<FromExtension, { type: "reply" }>;

/** The page asked for a write the extension will not make. */
export class PanelRefusal extends Error {
  override name = "PanelRefusal";
}

/** The exact core operation that produced a preview; replay keeps its method. */
export type PanelEditOperation =
  | { method: "tokenSet"; args: TokenSetArgs }
  | { method: "componentSet"; args: ComponentSetArgs }
  | { method: "contrastRuleSet"; args: ContrastRuleSetArgs };

/**
 * HeldEdit is the one edit result the extension's own core produced and
 * still holds. A write from the page is taken only when it is exactly that
 * result for the same project, so the page can never write text the core
 * did not make. A new hold replaces the old, and the caller clears it
 * once the edit is written.
 */
export class HeldEdit {
  private held: { project: Project; base: Record<string, string | null>; result: EditResult; operation: PanelEditOperation } | undefined;

  /** hold snapshots the operation that produced result on sources whose text was base. */
  hold(project: Project, base: Record<string, string | null>, result: EditResult, operation: PanelEditOperation): void {
    this.held = { project, base, result, operation: structuredClone(operation) };
  }

  /** take returns the held edit when changes is exactly its files and generated outputs, else refuses. It does not consume it. */
  take(
    project: Project,
    changes: Record<string, string>,
  ): { base: Record<string, string | null>; result: EditResult; operation: PanelEditOperation } {
    const h = this.held;
    if (!h || h.project !== project) throw new PanelRefusal("The panel holds no such edit. Preview it again before applying.");
    const want: Record<string, string> = { ...h.result.files, ...h.result.generated };
    const keys = Object.keys(changes);
    if (keys.length !== Object.keys(want).length) throw new PanelRefusal("The write is not the edit the panel holds. Preview it again before applying.");
    for (const k of keys) {
      if (!Object.hasOwn(want, k) || want[k] !== changes[k]) {
        throw new PanelRefusal(`The write is not the edit the panel holds: ${k}. Preview it again before applying.`);
      }
    }
    return { base: h.base, result: h.result, operation: structuredClone(h.operation) };
  }

  clear(): void {
    this.held = undefined;
  }
}

/**
 * named reports whether a path segment names folder ("git" for .git,
 * "vscode" for .vscode) however a file system may spell it: in any case;
 * with the trailing dots and spaces Windows ignores, as the desktop app's
 * confine.rs is_git does; or as NTFS's 8.3 short name (GIT~1). A segment
 * holding an invisible format character (\p{Cf}: the zero-width and
 * direction marks HFS+ and APFS ignore, as git's is_hfs_dotgit does, and
 * U+FEFF) is refused before this is asked (confinedPath).
 */
function named(segment: string, folder: string): boolean {
  const s = segment.normalize("NFC").replace(/[. ]+$/, "").toLowerCase();
  return s === `.${folder}` || new RegExp(`^${folder}~\\d+$`).test(s);
}

/** plain is segment as Windows reads it: NFC, lower case, without the trailing dots and spaces it ignores. */
function plain(segment: string): string {
  return segment.normalize("NFC").replace(/[. ]+$/, "").toLowerCase();
}

/** unreadable is why no request may name rel at all (a NUL, a drive), or undefined. */
function unreadable(rel: string): string | undefined {
  if (rel.includes("\0")) return "holds a NUL";
  if (/^[A-Za-z]:/.test(rel.split("/")[0] ?? "") || (process.platform === "win32" && rel.includes(":"))) return "names a drive";
  return undefined;
}

/**
 * statPath refuses, naming it, a path the page may not even stat: one with
 * a NUL or a drive (checkPath has refused the rest). A stat is metadata of
 * a file readAll already returned, so the write-only refusals (.git,
 * .vscode, invisible characters, short names) are not asked here: a
 * project's consumer file may well be named with a ZWNJ, as Persian and
 * Indic names are, and the panel must still open the project.
 */
export function statPath(rel: string): void {
  const reason = unreadable(rel);
  if (reason !== undefined) throw new PanelRefusal(`${rel} ${reason}, so the panel does not read it.`);
}

/** The refusal when a source changed in the editor (or on disk) since the edit was held. */
export const EDITED_NOTICE = "Not applied: the token file changed in the editor since the preview; preview again.";

/** why is the reason confinedPath refuses rel, or undefined when it does not. */
function why(rel: string): string | undefined {
  const segments = rel.split("/");
  const bad = unreadable(rel);
  if (bad !== undefined) return bad;
  if (segments.some((s) => /\p{Cf}/u.test(s.normalize("NFC")))) return "holds an invisible character";
  if (segments.some((s) => named(s, "git"))) return "is in a .git folder";
  if (segments.some((s) => named(s, "vscode"))) return "is in a .vscode folder";
  if (segments.length > 2 && named(segments[0] ?? "", "airframe") && plain(segments[1] ?? "") === "base") {
    return "is in the vendored copy of the base, which only airframe extends vendor writes";
  }
  return undefined;
}

/**
 * confinedPath refuses, naming it, a path the panel must never write
 * whatever the project's config says (its outputs come from an
 * airframe.yaml an untrusted repository writes): one with a segment that
 * is .git (a hook would run on the next commit) or .vscode (the editor's
 * own tasks and settings), one in the vendored base copy (.airframe/base/,
 * generated by the CLI), a NUL, a drive prefix such as C:, or on
 * Windows any ":". The rest of the desktop app's check_rel is
 * checkToExtension's checkPath, which every message's paths pass first.
 */
export function confinedPath(rel: string): void {
  const reason = why(rel);
  if (reason !== undefined) throw new PanelRefusal(`${rel} ${reason}, so the panel does not write it.`);
}

/** inScope refuses the first path that is not one of the project's scoped files. */
export function inScope(paths: string[], scoped: ReadonlySet<string>): void {
  for (const p of paths) {
    if (!scoped.has(p)) throw new PanelRefusal(`${p} is outside the project's scope.`);
  }
}

/** within is real relative to root as a slash path when it is root or under it, compared segment by segment; else undefined. */
function within(root: string, real: string): string | undefined {
  const rel = relative(root, real);
  if (rel !== "" && (isAbsolute(rel) || rel.split(sep).some((s) => s === ".."))) return undefined;
  return rel.split(sep).join("/");
}

/**
 * resolvedUnder is where file is once every symbolic link on its path is
 * resolved, as a slash path relative to root's real path; for a file not
 * yet made, its nearest existing folder resolved, with the rest of the
 * path after it. It is undefined when that lies outside the root, or
 * cannot be resolved. (After Gantry's write.ts.) So a project whose output
 * folder is a link elsewhere cannot have the panel write through it, and
 * one whose folder links to its own .git can be refused by where it leads.
 */
export async function resolvedUnder(root: string, file: string): Promise<string | undefined> {
  let realRoot: string;
  try {
    realRoot = await realpath(root);
  } catch {
    return undefined;
  }
  const rest: string[] = [];
  for (let at = file; ; ) {
    try {
      const real = within(realRoot, await realpath(at));
      return real === undefined ? undefined : [real, ...rest].filter((s) => s !== "").join("/");
    } catch (err) {
      if ((err as NodeJS.ErrnoException).code !== "ENOENT") return undefined;
      // realpath says ENOENT for a link whose target is missing as for a
      // part not yet made; writing through such a link would create its
      // target (a fresh clone's .git/hooks/pre-commit), so it is refused,
      // as the desktop app's confine.rs does. Only a part that is truly
      // absent is one the write makes.
      if (await isLink(at)) {
        const name = relative(root, at).split(sep).join("/");
        throw new PanelRefusal(`${name} is a link to something that does not exist, so Airframe does not write through it.`);
      }
      const up = dirname(at);
      if (up === at) return undefined;
      rest.unshift(basename(at));
      at = up;
    }
  }
}

/** isLink reports whether path is itself a symbolic link (lstat, not following it). */
async function isLink(path: string): Promise<boolean> {
  try {
    return (await lstat(path)).isSymbolicLink();
  } catch {
    return false;
  }
}

/** resolvesUnder reports whether resolvedUnder finds file under root (a refused dangling link is not). */
export async function resolvesUnder(root: string, file: string): Promise<boolean> {
  try {
    return (await resolvedUnder(root, file)) !== undefined;
  } catch {
    return false;
  }
}

/** writes is what an edit result writes: its sources and the outputs it regenerates. */
function writes(r: EditResult): Files {
  return { ...r.files, ...r.generated };
}

/** nameOf is a project's name as the page shows it: its folder's. */
function nameOf(p: Project): string {
  return p.root.path.split("/").filter((s) => s !== "").pop() ?? "";
}

/** The panel: one per window, beside the editor. */
export class TokenPanel implements vscode.Disposable {
  private static open: TokenPanel | undefined;

  /** The open panel, if any. */
  static get current(): TokenPanel | undefined {
    return TokenPanel.open;
  }

  readonly panel: vscode.WebviewPanel;
  private readonly projects: Projects;
  private readonly embed: vscode.Uri;
  /** Whether the page's test-only messages are on: under the integration tests alone. */
  private readonly testing: boolean;
  /** The project shown; undefined once it is gone and no editor has named another. */
  private project: Project | undefined;
  /** Project embedded in the HTML, reused when VS Code recreates a hidden page. */
  private renderedProject: Project | undefined;
  private readonly held = new HeldEdit();
  /**
   * Bumped by every clear of the held edit for a reason the page did not
   * ask for (a switch, the panel hidden, re-rendered or closed): a core
   * call or write that started before it settles into nothing.
   */
  private generation = 0;
  private previewRequest = 0;
  private disposed = false;
  private reloadTimer: ReturnType<typeof setTimeout> | undefined;
  private readonly subscriptions: vscode.Disposable[] = [];
  /** What the page last reported, under the integration tests. */
  testStatus: TestStatus | undefined;
  /** How many previews the tests have asked this page for since it started. */
  private testDrives = 0;

  /**
   * show reveals the panel, or opens one beside the editor, on the active
   * editor's project (else the panel's, else the workspace's first); with
   * token, on that token. With no project at all it says so and opens
   * nothing.
   */
  static async show(ctx: vscode.ExtensionContext, projects: Projects, token?: string): Promise<void> {
    const editor = vscode.window.activeTextEditor;
    const open = TokenPanel.open;
    const project = (editor && projects.projectFor(editor.document.uri)) ?? open?.project ?? projects.all()[0];
    if (!project) {
      await vscode.window.showInformationMessage(NO_PROJECT);
      return;
    }
    if (open) {
      if (project !== open.project) open.switchTo(project);
      // A token asked for: the page starts again on it.
      if (token !== undefined) open.render(token);
      open.panel.reveal(undefined, false);
      return;
    }
    TokenPanel.open = new TokenPanel(ctx, projects, project, token);
  }

  private constructor(ctx: vscode.ExtensionContext, projects: Projects, project: Project, token: string | undefined) {
    this.projects = projects;
    this.project = project;
    this.embed = vscode.Uri.joinPath(ctx.extensionUri, "dist-embed");
    this.testing = process.env[PANEL_TEST_ENV] === "1";
    this.panel = vscode.window.createWebviewPanel(PANEL_VIEW_TYPE, "Airframe Tokens", vscode.ViewColumn.Beside, {
      enableScripts: true,
      // The page reads nothing by URI but its own bundle, stylesheet and fonts.
      localResourceRoots: [this.embed],
    });
    this.subscriptions.push(
      this.panel.webview.onDidReceiveMessage((msg: unknown) => void this.receive(msg, (m) => this.post(m))),
      // Hidden, the page is gone (retainContextWhenHidden is off): so is its preview.
      this.panel.onDidChangeViewState((e) => {
        if (!e.webviewPanel.visible) this.drop();
      }),
      this.panel.onDidDispose(() => this.dispose()),
      projects.onDidInvalidate((p) => {
        if (p === this.project) this.reloadSoon();
      }),
      projects.onDidChange(() => {
        // A project that is gone leaves the panel with none, until the editor names one.
        if (this.project && !projects.all().includes(this.project)) this.switchTo(undefined);
      }),
      vscode.window.onDidChangeActiveTextEditor((e) => {
        const p = e && projects.projectFor(e.document.uri);
        // An editor in no project keeps the project shown.
        if (p && p !== this.project) this.switchTo(p);
      }),
    );
    this.render(token);
  }

  /** drop clears the held edit, and makes any core call or write in flight settle into nothing. */
  private drop(): void {
    // The replacement page reads afresh; old notifications must not reload it.
    clearTimeout(this.reloadTimer);
    this.generation++;
    this.held.clear();
  }

  /** current reports whether nothing has dropped the held edit since generation gen, for project p, and the page is there to see it. */
  private current(gen: number, p: Project): boolean {
    return gen === this.generation && this.project === p && !this.disposed && this.panel.visible;
  }

  /** render sets the page afresh: on token, or on the token list. */
  private render(token: string | undefined): void {
    this.drop();
    this.renderedProject = this.project;
    const webview = this.panel.webview;
    const config: EmbedConfig = {
      project: this.project ? nameOf(this.project) : "",
      route: token === undefined ? "tokens" : `tokens/${encodeURIComponent(token)}`,
      ...(this.testing ? { test: true } : {}),
    };
    webview.html = pageHtml({
      cspSource: webview.cspSource,
      nonce: randomBytes(16).toString("base64"),
      script: webview.asWebviewUri(vscode.Uri.joinPath(this.embed, "embed.js")).toString(),
      style: webview.asWebviewUri(vscode.Uri.joinPath(this.embed, "embed.css")).toString(),
      config,
    });
  }

  /** switchTo shows p (or no project): the held edit was another project's, and the page reads p afresh. */
  private switchTo(p: Project | undefined): void {
    this.drop();
    clearTimeout(this.reloadTimer);
    this.project = p;
    // The page reloads on project.
    this.post({ type: "project", name: p ? nameOf(p) : "" });
  }

  /**
   * post sends msg to the page. A panel closed meanwhile (a reply to a
   * request still in flight, a reload timer) has no page to tell: its
   * webview throws, or its postMessage rejects, and either is dropped.
   */
  private post(msg: FromExtension): void {
    try {
      this.panel.webview.postMessage(msg).then(undefined, () => undefined);
    } catch {
      // Disposed: nobody is listening.
    }
  }

  private reloadSoon(): void {
    clearTimeout(this.reloadTimer);
    this.reloadTimer = setTimeout(() => this.post({ type: "reload" }), RELOAD_DELAY_MS);
  }

  /** testPreview has the page fill token's edit form with fields and preview it, under the integration tests alone. */
  testPreview(token: string, fields: Record<string, string>, variation?: Record<string, string>): void {
    this.mustTest();
    this.drive({ type: "test-preview", token, fields, ...(variation ? { variation } : {}) });
  }

  /** testComponentPreview drives the existing labelled default controls under native integration tests alone. */
  testComponentPreview(component: string, defaults: Record<string, string | boolean>, reset?: boolean): void {
    this.mustTest();
    this.drive({ type: "test-component-preview", component, defaults, ...(reset === undefined ? {} : { reset }) });
  }

  /** Drive bounded semantic property controls; the existing Apply path owns all writes. */
  testComponentProperties(component: string, properties: PropertyControlAction[], defaults: Record<string, string | boolean> = {}, reset?: boolean): void {
    this.mustTest();
    this.drive({type:"test-component-preview",component,defaults,properties,...(reset === undefined ? {} : {reset})});
  }

  /** Drive bounded state/event controls; existing Preview/Apply owns writes. */
  testComponentContract(component:string,contract:ContractControlAction[],reset?:boolean):void {
    this.mustTest();
    this.drive({type:"test-component-preview",component,defaults:{},contract,...(reset===undefined ? {} : {reset})});
  }

  /** testComponentVariants drives fixed labelled controls under native tests only. */
  testComponentVariants(component: string, actions: VariantControlAction[]): void {
    this.mustTest();
    this.drive({type: "test-component-variants", component, actions});
  }

  /** Drive bounded contrast controls under integration tests; normal Preview/Apply owns writes. */
  testContrastPreview(rule: string | undefined, fields: ContrastTestFields): void {
    this.mustTest();
    this.drive({type: "test-contrast-preview", ...(rule === undefined ? {} : {rule}), fields});
  }

  /** drive posts msg, which has the page fill a form, and drops what the page showed before it. */
  private drive(msg: FromExtension): void {
    // A new asynchronous action must not inherit the previous Preview result.
    this.testStatus = undefined;
    this.testDrives++;
    this.post(msg);
  }

  /** testApply has the page press Apply, under the integration tests alone. */
  testApply(): void {
    this.mustTest();
    this.post({ type: "test-apply" });
  }

  /** testRequest answers raw as if the page had sent it, and resolves with the reply: the tests' forged page. */
  testRequest(raw: unknown): Promise<Reply> {
    this.mustTest();
    return new Promise((resolve) => void this.receive(raw, (m) => m.type === "reply" && resolve(m)));
  }

  /** testReceive acts on raw as if the page had sent it, for a message with no reply. */
  async testReceive(raw: unknown): Promise<void> {
    this.mustTest();
    await this.receive(raw, () => undefined);
  }

  private mustTest(): void {
    if (!this.testing) throw new Error(`the token panel's test messages are off: ${PANEL_TEST_ENV} is not set`);
  }

  private async receive(raw: unknown, reply: (msg: FromExtension) => void): Promise<void> {
    const checked = checkToExtension(raw);
    if (!checked.ok) {
      // A request that carried an id is answered, so the page does not wait on it.
      const id = (raw as { id?: unknown } | null)?.id;
      if (typeof id === "number" && Number.isSafeInteger(id)) {
        reply({ type: "reply", id, ok: false, error: `Refused: ${checked.error}.`, name: "PanelRefusal" });
      }
      return;
    }
    const msg: ToExtension = checked.value;
    switch (msg.type) {
      case "ready":
        // A page starting again has done none of the previews asked of the last one.
        this.testDrives = 0;
        // Project messages sent while a webview loads are dropped. Reconcile
        // against its HTML snapshot once its listener is ready, including none.
        if (this.project !== this.renderedProject) {
          this.post({ type: "project", name: this.project ? nameOf(this.project) : "" });
        }
        return;
      case "test-status":
        // The page may report, or have reported, the view an earlier preview
        // left before it reaches the one just asked for: that one's Apply is stale.
        if (this.testing && (msg.drives ?? 0) >= this.testDrives) {
          const { project, route, status, notice, text, preview, defaults, canApply } = msg;
          this.testStatus = { project, route, status, notice, text, preview, ...(defaults ? { defaults } : {}), ...(canApply === undefined ? {} : {canApply}) };
        }
        return;
      case "usages": {
        const p = this.project;
        if (!p) return;
        // The Usages command's quick pick, on the panel's project; it settles when the user picks.
        void vscode.commands.executeCommand(USAGES_COMMAND, msg.token, p.root.toString()).then(undefined, () => undefined);
        return;
      }
      default:
        try {
          const value = await this.run(msg);
          reply({ type: "reply", id: msg.id, ok: true, value });
        } catch (err) {
          const e = err instanceof Error ? err : new Error(String(err));
          reply({ type: "reply", id: msg.id, ok: false, error: e.message || String(err), name: e.name });
          return;
        }
        // The applied edit changed the editor's files: the page reads them again.
        if (msg.type === "write") this.post({ type: "reload" });
    }
  }

  private uri(p: Project, path: string): vscode.Uri {
    return vscode.Uri.joinPath(p.root, ...path.split("/"));
  }

  private async run(req: Extract<ToExtension, { id: number }>): Promise<unknown> {
    const p = this.project;
    if (!p) throw new PanelRefusal("No Airframe project is open.");
    switch (req.type) {
      case "readAll":
        // The webview explicitly reloads its project before a new draft.
        return this.projects.files(p, true);
      case "stat":
        statPath(req.path);
        return stampOf(this.uri(p, req.path));
      case "core": {
        // Core speaks only of the files the extension reads itself, now;
        // the page's arguments are those checkToExtension let through.
        const gen = this.generation;
        const previewRequest = req.fn === "tokenSet" || req.fn === "componentSet" || req.fn === "contrastRuleSet" ? ++this.previewRequest : null;
        if (previewRequest !== null) this.held.clear();
        const files = await this.projects.files(p);
        const fn = p.core[req.fn] as (...args: unknown[]) => Promise<unknown>;
        const value = await fn.call(p.core, files, ...req.args);
        if (req.fn === "tokenSet" || req.fn === "componentSet" || req.fn === "contrastRuleSet") {
          const result = value as EditResult;
          const operation: PanelEditOperation = req.fn === "tokenSet"
            ? { method: "tokenSet", args: req.args[0] as TokenSetArgs }
            : req.fn === "componentSet" ? { method: "componentSet", args: req.args[0] as ComponentSetArgs }
              : { method: "contrastRuleSet", args: req.args[0] as ContrastRuleSetArgs };
          if (!this.current(gen, p) || previewRequest !== this.previewRequest) {
            // A newer draft or a different page owns authorization now.
          } else if (result.refused === undefined) {
            // The base of each source is the text core edited.
            const base: Record<string, string | null> = {};
            for (const path of Object.keys(result.files)) base[path] = Object.hasOwn(files, path) ? (files[path] as string) : null;
            this.held.hold(p, base, result, operation);
          } else {
            this.held.clear();
          }
        }
        return value;
      }
      case "write":
        await this.write(p, req.changes);
        return null;
    }
  }

  /**
   * write applies the held edit when changes is exactly it: every path in
   * the project's scope and under its root, the edit run again on the
   * project now giving the same result, and each source still holding the
   * text core edited. Then one WorkspaceEdit, never saved. Anything else
   * is refused, with nothing applied.
   */
  private async write(p: Project, changes: Record<string, string>): Promise<void> {
    const { base, result, operation } = this.held.take(p, changes);
    // Taken: a second write, even one in flight now, finds nothing held.
    this.held.clear();
    const gen = this.generation;
    const want = writes(result);
    const paths = Object.keys(want);
    for (const path of paths) confinedPath(path);
    const files = await this.projects.files(p);
    const again = operation.method === "tokenSet"
      ? await p.core.tokenSet(files, operation.args)
      : operation.method === "componentSet" ? await p.core.componentSet(files, operation.args)
        : await p.core.contrastRuleSet(files, operation.args);
    if (again.refused !== undefined || !isDeepStrictEqual(writes(again), want)) {
      throw new PanelRefusal("The edit no longer gives what the preview showed: preview it again.");
    }
    // Only the core's freshly reproduced creation may introduce a source path.
    // A webview-supplied map never expands the project's write scope.
    const scopeFiles = (operation.method === "componentSet" || operation.method === "contrastRuleSet") && operation.args.create === true
      ? { ...files, ...again.files }
      : files;
    const scope = await p.core.scope(scopeFiles);
    inScope(paths, new Set([...scope.read, ...scope.outputs]));
    if (p.root.scheme === "file") {
      for (const path of paths) {
        // Known, accepted limit: a local process that swaps a link between this check and applyEdit is not stopped.
        const real = await resolvedUnder(p.root.fsPath, this.uri(p, path).fsPath);
        if (real === undefined) throw new PanelRefusal(`${path} leads outside the project through a symbolic link.`);
        // Where it leads, not only how it is spelled: a folder may link to the project's own .git.
        const reason = why(real);
        if (reason !== undefined) throw new PanelRefusal(`${path} leads to ${real}, which ${reason}, so the panel does not write it.`);
      }
    }
    // Each file as the editor has it now: its document, opened if need be,
    // or none when it is not on disk (a document may outlive its file).
    const docs = new Map<string, vscode.TextDocument | undefined>();
    const onDisk = new Map<string, boolean>();
    for (const path of paths) {
      const uri = this.uri(p, path);
      onDisk.set(path, await exists(uri));
      docs.set(path, onDisk.get(path) ? await vscode.workspace.openTextDocument(uri) : open(uri));
    }
    if (!this.current(gen, p)) throw new PanelRefusal("The panel switched project, or was hidden or closed, so nothing was applied.");
    // Checked and built with no await between, so no keystroke lands in between.
    for (const [path, was] of Object.entries(base)) {
      const now = onDisk.get(path) || docs.get(path)?.isDirty ? (docs.get(path)?.getText() ?? null) : null;
      if (now !== was) throw new PanelRefusal(EDITED_NOTICE);
    }
    const edit = new vscode.WorkspaceEdit();
    for (const [path, text] of Object.entries(want)) {
      const uri = this.uri(p, path);
      const doc = docs.get(path);
      // The whole of a document's text; one left open after its file was deleted still holds it.
      const all = doc ? new vscode.Range(new vscode.Position(0, 0), doc.lineAt(doc.lineCount - 1).range.end) : new vscode.Range(0, 0, 0, 0);
      if (onDisk.get(path)) {
        edit.replace(uri, all, text);
      } else {
        // Created empty on disk at once; its text stays unsaved, and undo removes it.
        edit.createFile(uri, { ignoreIfExists: false });
        edit.set(uri, [vscode.TextEdit.setEndOfLine(vscode.EndOfLine.LF), vscode.TextEdit.replace(all, text)]);
      }
    }
    if (!(await vscode.workspace.applyEdit(edit))) throw new PanelRefusal("The editor refused the change, so nothing was applied.");
  }

  dispose(): void {
    if (TokenPanel.open === this) TokenPanel.open = undefined;
    this.disposed = true;
    clearTimeout(this.reloadTimer);
    this.drop();
    for (const d of this.subscriptions.splice(0)) d.dispose();
    this.panel.dispose();
  }
}

/** open is the document open at uri, if any. */
function open(uri: vscode.Uri): vscode.TextDocument | undefined {
  return vscode.workspace.textDocuments.find((d) => d.uri.toString() === uri.toString());
}

/** exists reports whether uri is a file on disk. */
async function exists(uri: vscode.Uri): Promise<boolean> {
  try {
    await vscode.workspace.fs.stat(uri);
    return true;
  } catch {
    return false;
  }
}

/**
 * stampOf is the stamp of the file at uri: a dirty buffer's version, else
 * the file's mtime and size, or null when there is neither. (Gantry's.)
 */
async function stampOf(uri: vscode.Uri): Promise<{ mtime: number; size: number } | null> {
  const doc = vscode.workspace.textDocuments.find((d) => d.uri.toString() === uri.toString());
  if (doc?.isDirty) {
    // A buffer has no mtime; its version, negated so it is never a time,
    // moves with every keystroke, so it alone is the stamp.
    return { mtime: -doc.version, size: 0 };
  }
  try {
    const s = await vscode.workspace.fs.stat(uri);
    return { mtime: s.mtime, size: s.size };
  } catch (err) {
    if (err instanceof vscode.FileSystemError && err.code === "FileNotFound") return null;
    throw err;
  }
}
