// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. The Airframe projects in the workspace:
// one per airframe.yaml, each with its own core session and WorkspaceHost.
// A file belongs to the nearest project above it; a file under none
// belongs to no project. A project's files, and the model the providers
// read, are read once and kept until a file or buffer of it changes.

import * as vscode from "vscode";
import { watch } from "node:fs";
import type { FSWatcher } from "node:fs";

import type { AirframeCore, Files } from "@c65llc/airframe-core";

import { WorkspaceHost } from "./host.ts";
import { gridFor } from "./model.ts";
import type { Model } from "./model.ts";

export const CONFIG_GLOB = "**/airframe.yaml";
/** Installed packages hold other projects' fixtures, never this workspace's tokens. */
export const CONFIG_EXCLUDE = "**/node_modules/**";

export interface Project {
  /** The folder holding airframe.yaml. */
  root: vscode.Uri;
  core: AirframeCore;
  host: WorkspaceHost;
  /** The project's files as of now, while no change has come since they were read; see Projects.files. */
  filesCache?: Promise<Files> | undefined;
  /** The project's model as of its files now; see Projects.model. */
  modelCache?: Promise<Model> | undefined;
}

export class Projects implements vscode.Disposable {
  private readonly byRoot = new Map<string, Project>();
  private readonly configWatchers = new Map<string, vscode.Disposable>();
  private readonly changed = new vscode.EventEmitter<void>();
  /** Fires when refresh adds or removes a project. */
  readonly onDidChange = this.changed.event;
  private readonly invalidated = new vscode.EventEmitter<Project>();
  /** Fires, with the project, each time a file or buffer of it changes: its files and model are then stale. */
  readonly onDidInvalidate = this.invalidated.event;

  private readonly makeCore: () => AirframeCore;
  private readonly watchDirectory: typeof watch;
  /** The refresh running or last run. */
  private queue: Promise<void> = Promise.resolve();
  /** Set by dispose: a refresh still waiting on its listing then starts nothing. */
  private disposed = false;

  /** makeCore starts a session per project; watchDirectory belongs to the host filesystem. */
  constructor(makeCore: () => AirframeCore, watchDirectory: typeof watch = watch) {
    this.makeCore = makeCore;
    this.watchDirectory = watchDirectory;
  }

  /**
   * refresh finds every airframe.yaml in the workspace again, starting a
   * session for each new project and closing the session of each one that
   * is gone. Refreshes run one after another, so of two at once (a watcher
   * and a folder change) the later listing is the one that stands.
   */
  refresh(): Promise<void> {
    // A refresh that failed does not stop the ones after it.
    this.queue = this.queue.catch(() => undefined).then(() => this.find());
    return this.queue;
  }

  private async find(): Promise<void> {
    if (this.disposed) return;
    const found = await vscode.workspace.findFiles(CONFIG_GLOB, CONFIG_EXCLUDE);
    if (this.disposed) return;
    const roots = new Map(found.map((uri) => [key(parent(uri)), parent(uri)]));
    let changed = false;
    for (const [k, p] of this.byRoot) {
      if (roots.has(k)) continue;
      this.releaseConfigWatcher(k);
      p.core.close();
      this.byRoot.delete(k);
      changed = true;
    }
    for (const [k, root] of roots) {
      if (this.byRoot.has(k)) continue;
      const core = serial(this.makeCore());
      this.byRoot.set(k, { root, core, host: new WorkspaceHost(root, (files) => core.scope(files)) });
      this.watchConfig(k,root);
      changed = true;
    }
    if (changed) this.changed.fire();
  }

  private watchConfig(projectKey: string, root: vscode.Uri): void {
    // Virtual providers retain SDK discovery; only the local extension host can watch native paths.
    if (root.scheme !== "file") return;
    let watcher: FSWatcher | undefined;
    try {
      // VS Code 1.105 filters even focused SDK events through workspace includes (#345).
      watcher = this.watchDirectory(root.fsPath,{encoding:"utf8",persistent:false},(event,filename) => {
        if (event !== "rename" || (filename !== null && filename !== "airframe.yaml")) return;
        void this.refresh().catch(cause => console.error("Airframe could not refresh a deleted project; reload the workspace to retry.",{operation:"refresh-deleted-project",cause}));
      });
      const ownedWatcher = watcher;
      watcher.on("error",cause => console.error("Airframe lost config monitoring; check folder access, then reload the workspace.",{operation:"watch-project-config-events",cause}));
      this.configWatchers.set(projectKey,{dispose() {ownedWatcher.close();}});
    } catch (cause) {
      console.error("Airframe could not monitor a project config; reload the workspace to retry.",{operation:"watch-project-config",cause});
      try {watcher?.close();} catch (cleanupCause) {
        console.error("Airframe could not release a config watcher; reload the workspace to retry.",{operation:"dispose-project-config-watcher",cause:cleanupCause});
      }
    }
  }

  private releaseConfigWatcher(projectKey: string): void {
    const watcher = this.configWatchers.get(projectKey);
    this.configWatchers.delete(projectKey);
    try {watcher?.dispose();} catch (cause) {
      console.error("Airframe could not release a config watcher; reload the workspace to retry.",{operation:"dispose-project-config-watcher",cause});
    }
  }

  /** Every project, by root. */
  all(): Project[] {
    return [...this.byRoot.values()].sort((a, b) => key(a.root).localeCompare(key(b.root)));
  }

  /** projectFor is the project whose root is nearest above uri, or undefined. */
  projectFor(uri: vscode.Uri): Project | undefined {
    return this.projectsFor(uri)[0];
  }

  /**
   * projectsFor is every project whose root is above uri, nearest first. A
   * nested project's files can also be its outer project's (a consumer glob
   * reaching into it), so each of them reads the file.
   */
  projectsFor(uri: vscode.Uri): Project[] {
    return [...this.byRoot.values()]
      .filter((p) => inside(uri, p.root))
      .sort((a, b) => b.root.path.length - a.root.path.length);
  }

  /**
   * files is p's files, with the open buffers laid over them, read when
   * first asked for and kept until the project changes (invalidate), so
   * lint and the providers share one reading. An explicit panel refresh reads
   * the scope again, even if a delayed watcher has not invalidated the cache.
   */
  files(p: Project, fresh = false): Promise<Files> {
    if (fresh) {
      p.filesCache = undefined;
      p.modelCache = undefined;
    }
    if (p.filesCache) return p.filesCache;
    const read = p.host.readAll();
    p.filesCache = read;
    // A failed read is not kept, so the next ask tries again.
    read.catch(() => {
      if (p.filesCache === read) p.filesCache = undefined;
    });
    return read;
  }

  /**
   * model is what the providers read of p: its files, every token resolved
   * in the hover grid's contexts (values) and its components. It is read
   * when first asked for and kept until the project changes, so a hover
   * costs no core call while the editor is quiet.
   */
  model(p: Project): Promise<Model> {
    if (p.modelCache) return p.modelCache;
    const read = (async (): Promise<Model> => {
      const files = await this.files(p);
      const { axes } = await p.core.values(files, { contexts: [] });
      const grid = gridFor(axes);
      const [values, components] = await Promise.all([
        p.core.values(files, { contexts: grid.contexts }),
        p.core.components(files),
      ]);
      return {
        files,
        grid,
        tokens: new Map(values.tokens.map((t) => [t.name, t])),
        components: new Map(components.components.map((c) => [c.id, c])),
      };
    })();
    p.modelCache = read;
    read.catch(() => {
      if (p.modelCache === read) p.modelCache = undefined;
    });
    return read;
  }

  /** invalidate drops p's files and model: a file or buffer of it changed. */
  invalidate(p: Project): void {
    p.filesCache = undefined;
    p.modelCache = undefined;
    this.invalidated.fire(p);
  }

  /** relativePath is uri's slash path inside project's root. */
  relativePath(project: Project, uri: vscode.Uri): string {
    return uri.path.slice(trimmed(project.root.path).length + 1);
  }

  /** dispose closes every session; a refresh still in flight starts none. */
  dispose(): void {
    this.disposed = true;
    for (const projectKey of this.configWatchers.keys()) this.releaseConfigWatcher(projectKey);
    for (const p of this.byRoot.values()) p.core.close();
    this.byRoot.clear();
    this.changed.dispose();
    this.invalidated.dispose();
  }
}

function parent(uri: vscode.Uri): vscode.Uri {
  return vscode.Uri.joinPath(uri, "..");
}

function key(uri: vscode.Uri): string {
  return `${uri.scheme}://${uri.authority}${folded(uri.path)}`;
}

/**
 * folded is path trimmed, its Windows drive letter in lower case: VS
 * Code's workspace folders say /c:/…, while a Uri made from a path a user
 * or tool wrote keeps /C:/…, and both name the same file.
 */
function folded(path: string): string {
  return trimmed(path).replace(/^\/[A-Z]:/, (d) => d.toLowerCase());
}

function trimmed(path: string): string {
  return path.endsWith("/") ? path.slice(0, -1) : path;
}

/** inside reports whether uri lies under the folder root. */
function inside(uri: vscode.Uri, root: vscode.Uri): boolean {
  return (
    uri.scheme === root.scheme &&
    uri.authority === root.authority &&
    folded(uri.path).startsWith(`${folded(root.path)}/`)
  );
}

/**
 * serial is core with every call but close queued behind the one before
 * it, so a project's core runs one call at a time whoever asks: lint,
 * hover, completion. A call that fails does not stop the ones after it.
 * close is not queued: it must end a call that is stuck.
 */
export function serial(core: AirframeCore): AirframeCore {
  let tail: Promise<unknown> = Promise.resolve();
  return new Proxy(core, {
    get(target, prop) {
      const value: unknown = Reflect.get(target, prop);
      if (typeof value !== "function") return value;
      const fn = value as (...args: unknown[]) => unknown;
      if (prop === "close") return fn.bind(target);
      return (...args: unknown[]) => {
        const run = tail.then(() => fn.apply(target, args));
        tail = run.catch(() => undefined);
        return run;
      };
    },
  });
}
