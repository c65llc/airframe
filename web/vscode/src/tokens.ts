// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Token references in consumer files: hover, colour swatches, go to
// definition, completion and the literal quick fix. The core answers
// every question: refs (where the references are, as lint's scanner finds
// them), values and components (the model: what each token is), complete
// (what this file may read, spelt for its adapter), triggers (where each
// adapter's references open, so completion knows no syntax of its own)
// and literals (which tokens a literal means). Nothing here resolves a
// token, computes a colour or matches a glob; it only places the core's
// answers.

import * as vscode from "vscode";

import type { Completion, Diagnostic as LintFinding, Literal, Ref, TriggersResult } from "@c65llc/airframe-core";

import { card, links } from "./card.ts";
import type { Finding } from "./card.ts";
import { findingOf, utf16Column } from "./diagnostics.ts";
import type { Model } from "./model.ts";
import type { Project, Projects } from "./projects.ts";

/** The documents the providers answer for: files on disk, in any language. */
export const SELECTOR: vscode.DocumentSelector = [{ scheme: "file" }];

/**
 * Where references open, as completion uses the core's triggers: the
 * characters that start it, and a test for the text before the cursor
 * where a reference could be being typed (an open, then a partial name).
 */
export interface Openers {
  triggers: string[];
  opens: RegExp;
}

/** A partial name after an open, as completionAt reads it. */
const NAME_SO_FAR = "[\\p{L}\\p{M}\\p{N}_-]*";

/**
 * openersOf is t as completion uses it: every adapter's opens and
 * triggers and the wrapper's, merged, since which adapter reads a file is
 * the core's to say (complete answers for it). The longest open is tried
 * first; with none, nothing opens.
 */
export function openersOf(t: TriggersResult): Openers {
  const all = [...t.adapters, t.wrapper];
  const opens = [...new Set(all.flatMap((a) => a.opens))].filter((o) => o !== "").sort((a, b) => b.length - a.length);
  const triggers = [...new Set(all.flatMap((a) => a.triggers))];
  const alt = opens.map((o) => o.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")).join("|");
  return { triggers, opens: opens.length > 0 ? new RegExp(`(?:${alt})${NAME_SO_FAR}$`, "u") : /(?!)/u };
}

/** A rule whose quick fix replaces a literal with a token. */
const FALLBACK_LITERAL = "fallback-literal";

/**
 * A per-key cache of one promise, dropped when a project changes: refs by
 * document version, complete by file, literals by file and text.
 */
class Cache<T> {
  private readonly entries = new Map<string, { stamp: string; value: Promise<T> }>();

  get(key: string, stamp: string, make: () => Promise<T>): Promise<T> {
    const hit = this.entries.get(key);
    if (hit && hit.stamp === stamp) return hit.value;
    const value = make();
    this.entries.set(key, { stamp, value });
    value.catch(() => {
      if (this.entries.get(key)?.value === value) this.entries.delete(key);
    });
    return value;
  }

  clear(): void {
    this.entries.clear();
  }

  drop(key: string): void {
    this.entries.delete(key);
  }
}

/** What a provider knows of a document: its project, path in it, and the project's files with the document's text laid over them. */
interface DocContext {
  project: Project;
  rel: string;
}

/** rangeOf is ref's span in the document: its line, from col to endCol (1-based UTF-16). */
export function rangeOf(ref: Ref): vscode.Range {
  return new vscode.Range(ref.line - 1, ref.col - 1, ref.line - 1, ref.endCol - 1);
}

/** refAt is the reference whose span holds pos, or undefined. */
export function refAt(refs: Ref[], pos: vscode.Position): Ref | undefined {
  return refs.find((r) => r.line - 1 === pos.line && pos.character >= r.col - 1 && pos.character <= r.endCol - 1);
}

/** The closing text of a spelling, which completion swallows when it already follows the cursor. */
function closer(spelling: string): string {
  return /(\)|\}|"\])$/.exec(spelling)?.[1] ?? "";
}

/**
 * completionAt is where c applies on a line whose text before the cursor
 * is before: the stem of c typed (any of its stems) and the name so far,
 * from `from` to the cursor; or undefined when no stem of c ends there.
 */
export function completionAt(c: Completion, before: string): { from: number; stem: string } | undefined {
  for (const stem of c.stems) {
    const at = before.lastIndexOf(stem);
    if (at < 0) continue;
    const rest = before.slice(at + stem.length);
    if (/^[\p{L}\p{M}\p{N}_-]*$/u.test(rest)) return { from: at, stem };
  }
  return undefined;
}

/**
 * literalTarget is where finding f's literal (a fallback-literal finding's
 * fallback) stands in doc: from its byte column on its line, checked
 * against the text there now. It is undefined when f carries no literal
 * or position, or the text no longer holds it there.
 */
export function literalTarget(doc: vscode.TextDocument, f: LintFinding | undefined): { range: vscode.Range; text: string } | undefined {
  if (!f?.literal || f.line === undefined || f.line < 1 || f.col === undefined || f.col < 1) return undefined;
  const line = f.line - 1;
  if (line >= doc.lineCount) return undefined;
  const start = utf16Column(doc.lineAt(line).text, f.col);
  const range = new vscode.Range(line, start, line, start + f.literal.length);
  return doc.getText(range) === f.literal ? { range, text: f.literal } : undefined;
}

/**
 * fallbackSite is the var() whose fallback is the literal at literal in
 * doc: the custom property it reads (`--x`) and the range from the comma
 * after it to the literal's end, which dropping the fallback deletes. It
 * is undefined when the literal is not, on its line, the whole fallback
 * of a `var(--x, …)`.
 */
export function fallbackSite(doc: vscode.TextDocument, literal: vscode.Range): { property: string; fallback: vscode.Range } | undefined {
  const text = doc.lineAt(literal.start.line).text;
  const head = /var\(\s*(--[^\s,()]+)(\s*,\s*)$/.exec(text.slice(0, literal.start.character));
  if (!head?.[1] || head[2] === undefined) return undefined;
  if (!/^\s*\)/.test(text.slice(literal.end.character))) return undefined;
  const comma = literal.start.character - head[2].length;
  return { property: head[1], fallback: new vscode.Range(literal.start.line, comma, literal.start.line, literal.end.character) };
}

/** colorOf is a #rrggbb(aa) hex as the editor's colour, or undefined. */
export function colorOf(hex: string | undefined): vscode.Color | undefined {
  const m = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})?$/i.exec(hex ?? "");
  if (!m) return undefined;
  const [r, g, b, a] = [m[1], m[2], m[3], m[4] ?? "ff"].map((x) => parseInt(x ?? "0", 16) / 255);
  return new vscode.Color(r ?? 0, g ?? 0, b ?? 0, a ?? 1);
}

export class TokenProviders
  implements
    vscode.HoverProvider,
    vscode.DefinitionProvider,
    vscode.DocumentColorProvider,
    vscode.CompletionItemProvider,
    vscode.CodeActionProvider
{
  static readonly codeActionKinds = [vscode.CodeActionKind.QuickFix];

  private readonly projects: Projects;
  private readonly refsCache = new Cache<Ref[]>();
  private readonly completeCache = new Cache<Completion[]>();
  private readonly literalsCache = new Cache<Literal[]>();
  /** The core's triggers, the same for every project; see openers. */
  private openersCache: Promise<Openers> | undefined;
  /** Bumped when any project changes, so a cached answer from older files is not reused. */
  private generation = 0;

  constructor(projects: Projects) {
    this.projects = projects;
  }

  /** invalidated drops what a project's change made stale. */
  invalidated(): void {
    this.generation++;
    this.completeCache.clear();
    this.literalsCache.clear();
  }

  /**
   * warm reads ahead what a hover in doc will need, its references and its
   * project's model, so the first hover after a file opens costs no core
   * call. A failure is left for the provider that asks to report.
   */
  warm(doc: vscode.TextDocument): void {
    const ctx = this.context(doc);
    if (!ctx) return;
    this.refs(doc).catch(() => undefined);
    this.projects.model(ctx.project).catch(() => undefined);
  }

  /**
   * openers is where references open, as the core reports it (triggers),
   * asked of project's core, or the first project's, once: it is the same
   * for every project and every version of the files. A failure is not
   * kept, so the next ask tries again. Undefined while there is no project.
   */
  openers(project: Project | undefined = this.projects.all()[0]): Promise<Openers> | undefined {
    if (this.openersCache) return this.openersCache;
    if (!project) return undefined;
    const read = project.core.triggers().then(openersOf);
    this.openersCache = read;
    read.catch(() => {
      if (this.openersCache === read) this.openersCache = undefined;
    });
    return read;
  }

  /** closed forgets a document's references. */
  closed(doc: vscode.TextDocument): void {
    this.refsCache.drop(doc.uri.toString());
  }

  private context(doc: vscode.TextDocument): DocContext | undefined {
    if (doc.uri.scheme !== "file") return undefined;
    const project = this.projects.projectFor(doc.uri);
    if (!project) return undefined;
    return { project, rel: this.projects.relativePath(project, doc.uri) };
  }

  /** files is the project's files with doc's text, as the editor holds it now, laid over its file. */
  private async files(ctx: DocContext, doc: vscode.TextDocument): Promise<Record<string, string>> {
    const files = await this.projects.files(ctx.project);
    return files[ctx.rel] === doc.getText() ? files : { ...files, [ctx.rel]: doc.getText() };
  }

  /** refs is doc's references, read once per version of it (and of its project). */
  refs(doc: vscode.TextDocument): Promise<Ref[]> {
    const ctx = this.context(doc);
    if (!ctx) return Promise.resolve([]);
    return this.refsCache.get(doc.uri.toString(), `${doc.version}:${this.generation}`, async () =>
      ctx.project.core.refs(await this.files(ctx, doc), ctx.rel),
    );
  }

  private async at(doc: vscode.TextDocument, pos: vscode.Position): Promise<{ ctx: DocContext; ref: Ref; model: Model } | undefined> {
    const ctx = this.context(doc);
    if (!ctx) return undefined;
    const ref = refAt(await this.refs(doc), pos);
    if (!ref || ref.token === "") return undefined;
    const model = await this.projects.model(ctx.project);
    return { ctx, ref, model };
  }

  async provideHover(doc: vscode.TextDocument, pos: vscode.Position): Promise<vscode.Hover | undefined> {
    const hit = await this.at(doc, pos).catch(() => undefined);
    if (!hit) return undefined;
    const t = hit.model.tokens.get(hit.ref.token);
    if (!t) return undefined;
    const range = rangeOf(hit.ref);
    const findings: Finding[] = vscode.languages
      .getDiagnostics(doc.uri)
      .filter((d) => d.source === "airframe" && d.range.intersection(range) !== undefined)
      .map((d) =>
        typeof d.code === "object" ? { rule: String(d.code.value), docs: d.code.target.toString() } : { rule: String(d.code), docs: undefined },
      );
    return new vscode.Hover([card(hit.model, t, findings), links(t.name)], range);
  }

  async provideDefinition(doc: vscode.TextDocument, pos: vscode.Position): Promise<vscode.Location | undefined> {
    const hit = await this.at(doc, pos).catch(() => undefined);
    const t = hit?.model.tokens.get(hit.ref.token);
    if (!hit || !t || t.file === "") return undefined;
    const uri = vscode.Uri.joinPath(hit.ctx.project.root, ...t.file.split("/"));
    return new vscode.Location(uri, new vscode.Position(Math.max(0, t.line - 1), 0));
  }

  async provideDocumentColors(doc: vscode.TextDocument): Promise<vscode.ColorInformation[]> {
    const ctx = this.context(doc);
    if (!ctx) return [];
    try {
      const refs = await this.refs(doc);
      if (!refs.some((r) => r.token !== "")) return [];
      const model = await this.projects.model(ctx.project);
      const out: vscode.ColorInformation[] = [];
      for (const r of refs) {
        const t = model.tokens.get(r.token);
        // The base cell: the first row (appearance) at every other axis's base.
        const color = t?.type === "color" ? colorOf(t.values[0]?.hex) : undefined;
        if (color) out.push(new vscode.ColorInformation(rangeOf(r), color));
      }
      return out;
    } catch {
      return [];
    }
  }

  /** The swatches are read-only: picking a colour edits nothing. */
  provideColorPresentations(): vscode.ColorPresentation[] {
    return [];
  }

  async provideCompletionItems(doc: vscode.TextDocument, pos: vscode.Position): Promise<vscode.CompletionItem[] | undefined> {
    const ctx = this.context(doc);
    if (!ctx) return undefined;
    const line = doc.lineAt(pos.line).text;
    const before = line.slice(0, pos.character);
    const after = line.slice(pos.character);
    // Ask the core only where some reference could open: every stem
    // complete gives ends in one of the core's opens, followed by the name
    // so far.
    let openers: Openers | undefined;
    try {
      openers = await this.openers(ctx.project);
    } catch {
      return undefined;
    }
    if (!openers?.opens.test(before)) return undefined;
    let list: Completion[];
    try {
      list = await this.completeCache.get(ctx.rel, String(this.generation), async () =>
        ctx.project.core.complete(await this.files(ctx, doc), ctx.rel),
      );
    } catch {
      return undefined;
    }
    const items: vscode.CompletionItem[] = [];
    for (const c of list) {
      const at = completionAt(c, before);
      if (!at) continue;
      const own = c.stems.find((s) => c.spelling.startsWith(s)) ?? at.stem;
      const end = after.startsWith(closer(c.spelling)) ? pos.character + closer(c.spelling).length : pos.character;
      const item = new vscode.CompletionItem(
        { label: c.token, description: c.via === "direct" ? c.tier : `${c.tier} · ${c.via.slice("wrapper:".length)}` },
        c.type === "color" ? vscode.CompletionItemKind.Color : vscode.CompletionItemKind.Constant,
      );
      item.insertText = c.spelling;
      item.filterText = at.stem + c.spelling.slice(own.length);
      item.range = new vscode.Range(pos.line, at.from, pos.line, end);
      item.detail = `${c.tier} · ${c.value}`;
      // A colour item's documentation is its hex, which the list shows as a swatch.
      if (c.type === "color" && c.hex) item.documentation = c.hex;
      else if (c.description) item.documentation = new vscode.MarkdownString().appendText(c.description);
      item.sortText = `${c.via === "direct" ? 0 : 1}${c.token}`;
      items.push(item);
    }
    return items;
  }

  async provideCodeActions(
    doc: vscode.TextDocument,
    range: vscode.Range | vscode.Selection,
    context: vscode.CodeActionContext,
  ): Promise<vscode.CodeAction[]> {
    const ctx = this.context(doc);
    if (!ctx) return [];
    // What to replace: each fallback-literal finding's literal, and a
    // selected literal on one line.
    const targets: { range: vscode.Range; text: string; diagnostic?: vscode.Diagnostic }[] = [];
    for (const d of context.diagnostics) {
      const code = typeof d.code === "object" ? String(d.code.value) : String(d.code);
      if (d.source !== "airframe" || code !== FALLBACK_LITERAL) continue;
      const target = literalTarget(doc, findingOf(d));
      if (target) targets.push({ ...target, diagnostic: d });
    }
    if (!range.isEmpty && range.isSingleLine && targets.length === 0) {
      const text = doc.getText(range);
      if (text.trim() !== "") targets.push({ range, text });
    }
    const actions: vscode.CodeAction[] = [];
    for (const target of targets) {
      // A finding's fallback: never offer the token its var() already
      // reads (var(--x, var(--x)) only hides the same missing token), and
      // offer to drop the fallback instead.
      const site = target.diagnostic ? fallbackSite(doc, target.range) : undefined;
      let found: Literal[];
      try {
        found = await this.literalsCache.get(`${ctx.rel}\u0000${target.text}`, `${this.generation}:${doc.version}`, async () =>
          ctx.project.core.literals(await this.files(ctx, doc), ctx.rel, target.text),
        );
      } catch {
        continue;
      }
      const replaces: vscode.CodeAction[] = [];
      for (const l of found.filter((x) => x.readable.allowed && !(site && reads(x, site.property)))) {
        const action = new vscode.CodeAction(`Replace with token ${l.token} (${l.spelling})`, vscode.CodeActionKind.QuickFix);
        action.edit = new vscode.WorkspaceEdit();
        action.edit.replace(doc.uri, target.range, l.spelling);
        if (target.diagnostic) action.diagnostics = [target.diagnostic];
        replaces.push(action);
      }
      // Preferred (applied by Auto Fix) only when the choice is not a
      // guess: exactly one readable token matches, or, on a finding's
      // fallback, none does and dropping it is the fix.
      const [only] = replaces;
      if (only && replaces.length === 1) only.isPreferred = true;
      actions.push(...replaces);
      if (site && target.diagnostic) {
        const drop = new vscode.CodeAction("Drop the fallback", vscode.CodeActionKind.QuickFix);
        drop.edit = new vscode.WorkspaceEdit();
        drop.edit.replace(doc.uri, site.fallback, "");
        drop.diagnostics = [target.diagnostic];
        if (replaces.length === 0) drop.isPreferred = true;
        actions.push(drop);
      }
    }
    return actions;
  }
}

/** reads reports whether literal l's token is the custom property a var() reads. */
function reads(l: Literal, property: string): boolean {
  return l.spelling === `var(${property})` || `--${l.token}` === property;
}

/**
 * registerCompletion registers providers' completion through register,
 * which takes the trigger characters. VS Code fixes those at registration,
 * and the core that knows them loads after activation, so it registers
 * first with none (invoking completion works, and waits for the core) and
 * again, once, with the core's triggers when it has them: when a project
 * appears or changes, or at once if one already has.
 */
export function registerCompletion(
  providers: TokenProviders,
  projects: Projects,
  register: (triggers: string[]) => vscode.Disposable,
): vscode.Disposable {
  let current = register([]);
  let learnt = false;
  let disposed = false;
  const learn = () => {
    if (learnt || disposed) return;
    providers.openers()?.then(
      (o) => {
        if (learnt || disposed) return;
        learnt = true;
        current.dispose();
        current = register(o.triggers);
      },
      () => undefined, // asked again on the next change
    );
  };
  const subscriptions = [projects.onDidChange(learn), projects.onDidInvalidate(learn)];
  learn();
  return {
    dispose() {
      disposed = true;
      for (const s of subscriptions) s.dispose();
      current.dispose();
    },
  };
}

/** registerTokens registers the providers over every file, and keeps their caches in step with the projects. */
export function registerTokens(projects: Projects): { providers: TokenProviders; disposable: vscode.Disposable } {
  const providers = new TokenProviders(projects);
  const subscriptions = [
    vscode.languages.registerHoverProvider(SELECTOR, providers),
    vscode.languages.registerDefinitionProvider(SELECTOR, providers),
    vscode.languages.registerColorProvider(SELECTOR, providers),
    registerCompletion(providers, projects, (triggers) =>
      vscode.languages.registerCompletionItemProvider(SELECTOR, providers, ...triggers),
    ),
    vscode.languages.registerCodeActionsProvider(SELECTOR, providers, { providedCodeActionKinds: TokenProviders.codeActionKinds }),
    projects.onDidInvalidate(() => providers.invalidated()),
    projects.onDidChange(() => providers.invalidated()),
    vscode.workspace.onDidCloseTextDocument((doc) => providers.closed(doc)),
    vscode.workspace.onDidOpenTextDocument((doc) => providers.warm(doc)),
    vscode.window.onDidChangeVisibleTextEditors((editors) => {
      for (const e of editors) providers.warm(e.document);
    }),
    projects.onDidChange(() => {
      for (const e of vscode.window.visibleTextEditors) providers.warm(e.document);
    }),
  ];
  return { providers, disposable: vscode.Disposable.from(...subscriptions) };
}
