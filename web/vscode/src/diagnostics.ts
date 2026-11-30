// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. Lint as you type. Each project is
// linted again when the text of one of its open files changes (debounced
// by airframe.lint.debounceMs), when it is saved or closed unsaved, and
// when a file in it is created, changed or deleted on disk. The findings go to one
// DiagnosticCollection, "airframe", each with its rule as the code and the
// rule's page (the finding's docs URL) as the code's target. A project
// runs one lint at a time; a change during a run asks for one more run
// after it, and the run that read the older text publishes nothing.
//
// Projects can nest, and an outer project can read a nested one's files.
// So a buffer is laid over every project above it, and each file shows
// the union of every project's findings on it, each project replacing only
// its own.

import * as vscode from "vscode";

import type { Diagnostic as Finding, LintReport } from "@c65llc/airframe-core";

import type { Project, Projects } from "./projects.ts";

/** How lint severities map to the editor's. */
const SEVERITY: Record<string, vscode.DiagnosticSeverity> = {
  error: vscode.DiagnosticSeverity.Error,
  warn: vscode.DiagnosticSeverity.Warning,
};

/** A finding with no file is about the project, so it goes on airframe.yaml. */
const PROJECT_FILE = "airframe.yaml";

/**
 * Folders whose changes on disk never re-lint: version control, installed
 * packages, and common build output that no consumer glob means to read.
 */
export const UNWATCHED_DIRS: ReadonlySet<string> = new Set([".git", "node_modules", ".next", "coverage"]);

/** unwatched reports whether the project-relative path lies under an UNWATCHED_DIRS folder. */
export function unwatched(path: string): boolean {
  return path.split("/").slice(0, -1).some((part) => UNWATCHED_DIRS.has(part));
}

interface State {
  timer?: ReturnType<typeof setTimeout> | undefined;
  running?: Promise<void> | undefined;
  /** A change arrived during the run, so it runs once more. */
  again: boolean;
  /** Counts the changes seen; a run publishes only if none came after it read the files. */
  generation: number;
  /** This project's findings, by file URI. */
  findings: Map<string, { uri: vscode.Uri; list: vscode.Diagnostic[] }>;
}

export interface DiagnosticsOptions {
  /** The wait after the last keystroke before linting, in ms. */
  debounceMs(): number;
  /** Where a lint that failed is reported. */
  log(message: string): void;
}

export class Diagnostics implements vscode.Disposable {
  readonly collection = vscode.languages.createDiagnosticCollection("airframe");
  private readonly state = new Map<Project, State>();
  private readonly subscriptions: vscode.Disposable[] = [];
  private readonly projects: Projects;
  private readonly opts: DiagnosticsOptions;
  private disposed = false;

  constructor(projects: Projects, opts: DiagnosticsOptions) {
    this.projects = projects;
    this.opts = opts;
    const watcher = vscode.workspace.createFileSystemWatcher("**/*");
    const onDisk = (uri: vscode.Uri) => this.changedOnDisk(uri);
    this.subscriptions.push(
      this.collection,
      watcher,
      watcher.onDidCreate(onDisk),
      // A change to an open file arrives as a document event (a save, or
      // the reload of an outside edit), so the watcher's copy of it would
      // only lint the same text twice.
      watcher.onDidChange((uri) => {
        if (!isOpen(uri)) onDisk(uri);
      }),
      watcher.onDidDelete(onDisk),
      vscode.workspace.onDidOpenTextDocument((doc) => this.track(doc, 0)),
      vscode.workspace.onDidChangeTextDocument((e) => this.track(e.document, opts.debounceMs())),
      vscode.workspace.onDidSaveTextDocument((doc) => this.track(doc, 0)),
      vscode.workspace.onDidCloseTextDocument((doc) => this.track(doc, 0, true)),
      projects.onDidChange(() => this.sync()),
    );
    this.sync();
  }

  /** settled resolves once no lint is waiting or running: for tests. */
  async settled(): Promise<void> {
    for (;;) {
      const busy = [...this.state.values()].filter((s) => s.timer !== undefined || s.running !== undefined);
      if (busy.length === 0) return;
      await Promise.all(busy.map((s) => s.running ?? new Promise((r) => setTimeout(r, 10))));
    }
  }

  dispose(): void {
    this.disposed = true;
    for (const s of this.state.values()) clearTimeout(s.timer);
    this.state.clear();
    for (const d of this.subscriptions) d.dispose();
  }

  /**
   * sync follows the project list: it drops the findings of a project that
   * is gone, and lints each new one with the open dirty buffers laid over it.
   */
  private sync(): void {
    const live = new Set(this.projects.all());
    for (const [p, s] of this.state) {
      if (live.has(p)) continue;
      clearTimeout(s.timer);
      this.state.delete(p);
      for (const { uri } of s.findings.values()) this.show(uri);
    }
    for (const p of live) {
      if (this.state.has(p)) continue;
      this.state.set(p, { again: false, generation: 0, findings: new Map() });
      for (const doc of vscode.workspace.textDocuments) this.overlay(doc, false);
      this.lintSoon(p, 0);
    }
  }

  /**
   * track lays doc's text over its file, in every project above it, while
   * it is dirty (closed: never), and lints after delay ms each project
   * whose buffers that changed. Opening a file, or closing one, that is
   * not dirty changes nothing, so it neither lints nor drops the model the
   * providers read.
   */
  private track(doc: vscode.TextDocument, delay: number, closed = false): void {
    for (const p of this.overlay(doc, closed)) this.lintSoon(p, delay);
  }

  /** overlay sets or clears doc's buffer on each project above it, and returns those it changed. */
  private overlay(doc: vscode.TextDocument, closed: boolean): Project[] {
    if (doc.uri.scheme !== "file") return [];
    return this.projects
      .projectsFor(doc.uri)
      .filter((p) => p.host.overlay(this.projects.relativePath(p, doc.uri), !closed && doc.isDirty ? doc.getText() : null));
  }

  /** changedOnDisk lints each project above a file that changed on disk, unless it is under UNWATCHED_DIRS. */
  private changedOnDisk(uri: vscode.Uri): void {
    for (const p of this.projects.projectsFor(uri)) {
      if (!unwatched(this.projects.relativePath(p, uri))) this.lintSoon(p, this.opts.debounceMs());
    }
  }

  /** lintSoon notes a change to p and lints it after delay ms. */
  private lintSoon(p: Project, delay: number): void {
    const s = this.state.get(p);
    if (!s) return;
    s.generation++;
    this.projects.invalidate(p);
    clearTimeout(s.timer);
    s.timer = setTimeout(() => {
      s.timer = undefined;
      this.run(p, s);
    }, delay);
  }

  private run(p: Project, s: State): void {
    if (s.running) {
      s.again = true;
      return;
    }
    s.running = (async () => {
      do {
        s.again = false;
        await this.lint(p, s);
      } while (s.again && this.live(p, s));
    })().finally(() => {
      s.running = undefined;
    });
  }

  /** live reports whether s is still p's state: the project was not removed, nor the extension disposed. */
  private live(p: Project, s: State): boolean {
    return !this.disposed && this.state.get(p) === s;
  }

  private async lint(p: Project, s: State): Promise<void> {
    const generation = s.generation;
    let report: LintReport;
    try {
      report = await p.core.lint(await this.projects.files(p));
    } catch (err) {
      // A project removed mid-run had its session closed under it: no news.
      if (this.live(p, s)) {
        this.opts.log(`Linting ${p.root.fsPath} failed: ${err instanceof Error ? err.message : String(err)}`);
      }
      return;
    }
    // Gone, or a newer change is waiting on its own run: these findings are stale.
    if (!this.live(p, s) || s.generation !== generation) return;
    this.publish(p, s, [...report.errors, ...report.warnings]);
  }

  /** publish replaces p's findings, and shows every file whose findings changed. */
  private publish(p: Project, s: State, findings: Finding[]): void {
    const before = s.findings;
    s.findings = new Map();
    for (const f of findings) {
      const uri = vscode.Uri.joinPath(p.root, ...(f.file || PROJECT_FILE).split("/"));
      const entry = s.findings.get(uri.toString()) ?? { uri, list: [] };
      entry.list.push(toDiagnostic(f, uri));
      s.findings.set(uri.toString(), entry);
    }
    const touched = new Map([...before, ...s.findings]);
    for (const { uri } of touched.values()) this.show(uri);
  }

  /** show sets uri's diagnostics to every live project's findings on it, or deletes them when there are none. */
  private show(uri: vscode.Uri): void {
    const key = uri.toString();
    const list = [...this.state.values()].flatMap((s) => s.findings.get(key)?.list ?? []);
    if (list.length > 0) this.collection.set(uri, list);
    else this.collection.delete(uri);
  }
}

/** isOpen reports whether uri is open as a text document. */
function isOpen(uri: vscode.Uri): boolean {
  const key = uri.toString();
  return vscode.workspace.textDocuments.some((d) => d.uri.toString() === key);
}

/**
 * The finding behind each diagnostic toDiagnostic made, so a code action
 * reads its structured fields (a fallback-literal finding's literal)
 * instead of its message. The editor hands a code action provider the
 * very diagnostics the collection holds; one it did not get from here
 * (a copy, or another source's) has no finding.
 */
const FINDINGS = new WeakMap<vscode.Diagnostic, Finding>();

/** findingOf is the finding d shows, when toDiagnostic made d. */
export function findingOf(d: vscode.Diagnostic): Finding | undefined {
  return FINDINGS.get(d);
}

/** toDiagnostic is f as the editor shows it on the file at uri. */
export function toDiagnostic(f: Finding, uri: vscode.Uri): vscode.Diagnostic {
  const d = new vscode.Diagnostic(rangeOf(f, uri), f.message, SEVERITY[f.severity] ?? vscode.DiagnosticSeverity.Error);
  d.source = "airframe";
  d.code = f.docs ? { value: f.rule, target: vscode.Uri.parse(f.docs) } : f.rule;
  FINDINGS.set(d, f);
  return d;
}

/**
 * rangeOf is the line f names: from its column (a byte column, counted in
 * the open document's UTF-16 units) or else its first non-blank character,
 * to its end, when the file is open; the whole line when it is not; and
 * the file's first character when f names no line.
 */
function rangeOf(f: Finding, uri: vscode.Uri): vscode.Range {
  if (f.line === undefined || f.line < 1) return new vscode.Range(0, 0, 0, 0);
  const line = f.line - 1;
  const doc = vscode.workspace.textDocuments.find((d) => d.uri.toString() === uri.toString());
  if (doc && line < doc.lineCount) {
    const l = doc.lineAt(line);
    const start = f.col !== undefined && f.col > 0 ? utf16Column(l.text, f.col) : l.firstNonWhitespaceCharacterIndex;
    return new vscode.Range(line, Math.min(start, l.text.length), line, l.text.length);
  }
  return new vscode.Range(line, 0, line, Number.MAX_SAFE_INTEGER);
}

/** utf16Column is the 0-based UTF-16 offset in text of 1-based byte column col. */
export function utf16Column(text: string, col: number): number {
  const bytes = new TextEncoder().encode(text);
  return new TextDecoder().decode(bytes.subarray(0, Math.max(0, col - 1))).length;
}
