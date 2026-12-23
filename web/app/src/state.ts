// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The app's state, as signals, ported from Starboard's: the open host, its
// files, the lint core derives from them, and what is not yet saved.
// Every change goes edit (in core) → files → host.write, and each write is
// preceded by a stat of the files it touches: if one changed on disk since
// it was read (an agent or an editor wrote it), the app reloads instead of
// overwriting it and says "Reloaded: changed on disk".
//
// Saves, reloads and the focus check run one at a time, in order, through
// one queue: otherwise a focus check could stat a file between a save's
// write and its re-stamp and mistake the app's own write for an outside
// one, or two edits could start from the same files and the later one
// drop the earlier. Opening a project is not queued; it bumps generation,
// and queued work checks generation after every await and stops touching
// state once it has moved on.

import { batch, signal } from "@preact/signals";
import type { AirframeCore, Files, LintReport } from "@c65llc/airframe-core";

import type { Host, SaveAbout, Stamp } from "./host/host.ts";
import { blockedBy, checkShown, blockedNotice, createUndoSteps, menuTitle, saveLabel, sides, textIn } from "./undo-steps.ts";
import type { Direction, Texts, UndoStep } from "./undo-steps.ts";

/** The part of core the state calls. */
export type StateCore = Pick<AirframeCore, "lint">;

export const RELOADED_NOTICE = "Reloaded: changed on disk";

/** The notice when a record's source changed under an edit: nothing was written (applyRecordEdit). */
export const CHANGED_NOTICE = "Not written: the record changed on disk; reload, then make the edit again.";

/**
 * saved: written. pending: kept for download (view-only host). reloaded: a
 * file had changed on disk, nothing written. failed: the host refused the
 * write, or a stat before or after it threw (the notice says whether the
 * write landed); the change stays in files, dirty and unsaved for retrySave.
 * discarded: another project was opened before the edit finished.
 * refused: the record's source changed since the edit read it; nothing was
 * applied or written (applyRecordEdit).
 */
export type EditOutcome = "saved" | "pending" | "reloaded" | "failed" | "discarded" | "refused";

/** changedOnly is the texts of written that differ from what f holds. */
export function changedOnly(f: Files, written: Record<string, string>): Record<string, string> {
  return Object.fromEntries(Object.entries(written).filter(([p, text]) => f[p] !== text));
}

/** What goes with an edit but is in no file, such as drafts that follow a renamed token: apply runs once it is saved or redone, revert once it is undone. After a failed write, that is once Save again lands it. */
export interface Beside {
  apply(): void;
  revert(): void;
}

/** Where an edit was made, for undo to go back to, and what goes with it. */
export interface Place {
  /** What the app said it was showing (StateOptions.showing). */
  showing: unknown;
  beside?: Beside | undefined;
}

/** The content root of a project whose airframe.yaml names none (internal/config). */
const DEFAULT_CONTENT = "design-system";

/** What the state asks the rest of the app for, each left out where the core lacks it (the VS Code panel's). */
export interface StateOptions {
  /**
   * f's content root ("" when its config does not load), whose files History
   * keeps, and the paths of the files build makes from f: undo does not hold
   * them to what they were, and History keeps none.
   */
  scope?(f: Files): Promise<{ content: string; outputs: Iterable<string> }>;
  /** The outputs f's sources make, where they differ from f's; rejects, saying why, when they do not build. */
  rebuild?(f: Files): Promise<Files>;
  /** What is showing as an edit is asked for. */
  showing?(): unknown;
  /** Whether there is a History to send the user to. */
  hasHistory?(): boolean;
}

const capital = (s: string): string => s.charAt(0).toUpperCase() + s.slice(1);

function reason(err: unknown): string {
  return err instanceof Error && err.message ? err.message : String(err);
}

/** The notice when a write fails, with the host's reason. */
export function notSavedNotice(err: unknown): string {
  return `Not saved: ${reason(err)} Your change is kept; fix the cause, then save again.`;
}

/**
 * The notice when a write landed but the stat after it failed, so the app
 * could not take the files' new stamps. Save again reads them back.
 */
export function notConfirmedNotice(err: unknown): string {
  return (
    `Saved, not confirmed: ${reason(err)} The change reached the folder, but Airframe could not check it; ` +
    `save again to confirm.`
  );
}

/** needsRetry reports whether notice is one Save again (retrySave) answers. */
export function needsRetry(notice: string | null): boolean {
  return notice !== null && (notice.startsWith("Not saved:") || notice.startsWith("Saved, not confirmed:"));
}

/** The notice when checking the files on disk (on focus) fails, with the host's reason. */
export function checkFailedNotice(err: unknown): string {
  return (
    `Could not check the files on disk: ${reason(err)} Airframe checks again before each save; ` +
    `if this goes on, reconnect the folder.`
  );
}

function same(a: Stamp | null, b: Stamp | null): boolean {
  return a === b || (a !== null && b !== null && a.mtime === b.mtime && a.size === b.size);
}

/** What hears a step once it has happened, and why what is generated could not be made again; null when it was. */
export type OnStep = (step: UndoStep<Place>, unmade: string | null) => void;

/** unmadeNotice says that an undo, a redo or a restore could not make the outputs again, why, and what to do. */
export function unmadeNotice(cause: string): string {
  return `The outputs were left as they were: ${cause.replace(/\.$/, "")}. Fix that, then choose Build Outputs.`;
}

export function createState(core: StateCore, options: StateOptions = {}) {
  const host = signal<Host | null>(null);
  const files = signal<Files>({});
  const lint = signal<LintReport | null>(null);
  /** Paths changed but not yet on disk: being written, or pending download. */
  const dirty = signal<ReadonlySet<string>>(new Set());
  const notice = signal<string | null>(null);
  /**
   * Counts each fresh read of the host (open, reload), not saves: an editor
   * holding its own draft drops it when this moves, since the draft is of
   * files that are gone.
   */
  const reads = signal(0);

  /** The files the build makes from the others, as the files last stood. */
  const outputs = signal<ReadonlySet<string>>(new Set());

  /** The content root, as the files last stood. */
  const content = signal(DEFAULT_CONTENT);

  /** The saved edits Undo can take back and those Redo can make again (undo-steps.ts), for the open project. */
  const steps = createUndoSteps<Place>();

  /** scopeOf is f's content root and the outputs its sources make; as last known when they cannot be told. */
  async function scopeOf(f: Files): Promise<{ content: string; outputs: ReadonlySet<string> }> {
    const known = { content: content.value, outputs: outputs.value };
    try {
      const scope = await options.scope?.(f);
      return scope ? { content: scope.content || known.content, outputs: new Set(scope.outputs) } : known;
    } catch {
      return known; // lint says what is wrong with the files
    }
  }

  /**
   * remember records an edit that landed as a step. One whose write failed
   * is in the files too, for Save again, so it is a step as well. In VS Code
   * the editor's own undo covers the app's edits.
   */
  function remember(h: Host, before: Files, changes: Record<string, string | null>, outcome: EditOutcome, label: string, place: Place): void {
    if (h.kind === "vscode" || (outcome !== "saved" && outcome !== "pending" && outcome !== "failed")) return;
    steps.record({ label, before: Object.fromEntries(Object.keys(changes).map((p) => [p, textIn(before, p)])), after: { ...changes }, place });
  }

  /** withOutputs is written, with the outputs the sources of f make once it holds that; when they do not build, it is sources, the part of written that is no output, and onUnmade hears why. */
  async function withOutputs(f: Files, written: Texts, sources: Texts, onUnmade: (cause: string) => void): Promise<Record<string, string | null>> {
    const next = Object.fromEntries(Object.entries({ ...f, ...written }).filter((e): e is [string, string] => e[1] !== null));
    try {
      return { ...written, ...(await options.rebuild?.(next)) };
    } catch (err) {
      onUnmade(reason(err));
      return { ...sources };
    }
  }

  /**
   * step takes the newest step back (undo) or makes it again (redo); null
   * when there is none, or when a file it touches changed since, which the
   * notice says: that step is forgotten, the ones under it stay, and
   * nothing is written. An output is not held to that: the outputs are built
   * from the sources as the step leaves them, since one it does not touch
   * may have changed meanwhile. Which step is newest is asked in the edit's own turn,
   * so that two presses in a row take back two edits. onStep hears the step
   * once it has happened, and why its outputs could not be built, if they couldn't.
   */
  async function step(dir: Direction, onStep?: OnStep): Promise<EditOutcome | null> {
    if (!steps.next(dir)) return null;
    let taking: UndoStep<Place> | undefined;
    let unmade: string | null = null;
    const outcome = await edit(
      async (f) => {
        const next = steps.next(dir);
        if (!next) return {};
        const path = blockedBy(dir, next, f, (p) => outputs.value.has(p));
        if (path !== null) {
          steps.drop(next);
          notice.value = blockedNotice(dir, next.label, path, options.hasHistory?.() ?? false);
          return {};
        }
        taking = next;
        const { from, to } = sides(dir, next);
        const sources = Object.fromEntries(Object.entries(to).filter(([p]) => !outputs.value.has(p)));
        const count = Object.keys(sources).length;
        const isAsLeft = Object.keys(to).every((p) => textIn(f, p) === from[p]);
        // A step of outputs alone is taken back as it was, since building again would undo nothing; one that touched none leaves them be.
        if (isAsLeft && (count === 0 || count === Object.keys(to).length)) return { ...to };
        return withOutputs(f, isAsLeft ? to : sources, sources, (cause) => { unmade = cause; });
      },
      () => ({}),
      (_host, _before, _changes, landed) => {
        const took = taking;
        if (!took || (landed !== "saved" && landed !== "pending" && landed !== "failed")) return;
        const { beside } = took.place;
        const follow = () => (dir === "undo" ? beside?.revert() : beside?.apply());
        batch(() => {
          steps.took(dir, took);
          // A failed write is kept for Save again, and what goes beside it is owed until then.
          if (landed === "failed") owed.push(follow);
          else follow();
        });
        onStep?.(took, unmade);
      },
      () => (taking ? menuTitle(dir, taking.label) : "Edit"),
    );
    return taking ? outcome : null;
  }

  /** undo takes back the last saved edit (step). */
  const undo = (onStep?: OnStep) => step("undo", onStep);

  /** redo makes the last undone edit again (step). */
  const redo = (onStep?: OnStep) => step("redo", onStep);

  // The stamp of each file as last read or written. Files the host lists by
  // name only (Host.listedOnly) are not stamped: they are never written,
  // and stating every file under a root would be slow. An empty file read
  // in full is stamped like any other. loaded is every path read, so an
  // unstamped one is not mistaken for a new file.
  let stamps = new Map<string, Stamp | null>();
  let loaded = new Set<string>();
  // What the app wrote, or tried to, whose stamp it could not take: a write
  // that failed part way, or a stat after a write that threw. Their stamps
  // stay as before the write; when a stat then differs, the file is read
  // back, and only text other than the app's own counts as changed on disk.
  let unverified = new Map<string, string | null>();
  // Bumped by every open, reload and close, so a late answer for an older
  // project or an older read never overwrites a newer one.
  let generation = 0;
  // A record preview survives a same-project reload only after checking its exact source.
  let projectGeneration = 0;
  // The generation of an open still reading its host, if any: a queued
  // focus check or reload then has nothing to do (the open reads afresh),
  // and must not compare the old host's files or reload it over the open.
  let opening: number | null = null;
  // Changes whose write failed, kept until a later write lands.
  let unsaved: Record<string, string | null> = {};
  // What goes beside those changes, owed once they are written.
  let owed: (() => void)[] = [];
  // The tail of the queue saves, reloads and focus checks run on.
  let tail: Promise<unknown> = Promise.resolve();

  /** serial runs task after everything queued before it, whatever they did. */
  function serial<T>(task: () => Promise<T>): Promise<T> {
    const run = tail.then(task, task);
    tail = run.catch(() => undefined);
    return run;
  }

  async function stampAll(h: Host, f: Files): Promise<Map<string, Stamp | null>> {
    const listed = h.listedOnly?.() ?? new Set<string>();
    const paths = Object.keys(f).filter((p) => !listed.has(p));
    const got = await Promise.all(paths.map((p) => h.stat(p)));
    return new Map(paths.map((p, i) => [p, got[i] ?? null]));
  }

  /** derive lints f and says which of its files are outputs, unless something newer has started meanwhile. */
  async function derive(f: Files, gen: number): Promise<void> {
    const [l, scope] = await Promise.all([core.lint(f), scopeOf(f)]);
    if (gen !== generation) return;
    batch(() => {
      lint.value = l;
      content.value = scope.content;
      outputs.value = scope.outputs;
    });
  }

  /** load reads h afresh, as generation gen. */
  async function load(h: Host, gen: number): Promise<boolean> {
    const f = await h.readAll();
    const [s, scope] = await Promise.all([stampAll(h, f), scopeOf(f)]);
    if (gen !== generation) return false;
    stamps = s;
    loaded = new Set(Object.keys(f));
    unverified = new Map();
    unsaved = {};
    owed = [];
    // Another project's steps are not this one's; a reload keeps them, each checked against the files when its turn comes.
    if (h !== host.value) steps.clear();
    batch(() => {
      host.value = h;
      files.value = f;
      content.value = scope.content;
      outputs.value = scope.outputs;
      dirty.value = new Set();
      reads.value++;
    });
    await derive(f, gen);
    return true;
  }

  /** open makes h the project, replacing any open one. */
  async function open(h: Host): Promise<void> {
    projectGeneration++;
    const gen = ++generation;
    opening = gen;
    notice.value = null;
    try {
      await load(h, gen);
    } finally {
      if (opening === gen) opening = null;
    }
  }

  /** reloadNow reads the open host again and shows the changed-on-disk notice; callers hold the queue. */
  async function reloadNow(): Promise<void> {
    const h = host.value;
    if (!h || opening !== null) return;
    const gen = ++generation;
    if (await load(h, gen)) notice.value = h.reloadedNotice ?? RELOADED_NOTICE;
  }

  /**
   * reload reads the open host again, after any save in progress, unless
   * another project was opened (or the host read afresh) meanwhile.
   */
  function reload(): Promise<void> {
    const gen = generation;
    return serial(() => (gen === generation ? reloadNow() : Promise.resolve()));
  }

  /**
   * changedOnDisk reports whether any of paths differs from its stamp.
   * Unstamped files have no stamp to differ from. A differing file the app
   * itself wrote unverified is read back (alone, when the host can read one
   * file): holding the app's text, it takes the new stamp; holding anything
   * else, it has changed. Once generation moves past gen it stops, touching
   * nothing, and reports false; its callers check generation themselves.
   */
  async function changedOnDisk(h: Host, paths: string[], gen: number): Promise<boolean> {
    let disk: Files | undefined;
    for (const path of paths) {
      if (!stamps.has(path) && loaded.has(path) && !unverified.has(path)) continue;
      const now = await h.stat(path);
      if (gen !== generation) return false;
      if (same(now, stamps.get(path) ?? null)) continue;
      if (!unverified.has(path)) return true;
      let text: string | null;
      if (h.read) {
        text = await h.read(path);
      } else {
        disk ??= await h.readAll();
        text = Object.hasOwn(disk, path) ? (disk[path] as string) : null;
      }
      if (gen !== generation) return false;
      if (text !== unverified.get(path)) return true;
      stamps.set(path, now);
      unverified.delete(path);
    }
    return false;
  }

  /**
   * save writes changes plus any earlier unsaved ones, as generation gen
   * on host h, after checking none changed on disk. Callers hold the queue.
   */
  async function save(h: Host, gen: number, changes: Record<string, string | null>, label: string): Promise<EditOutcome> {
    const all = { ...unsaved, ...changes };
    const paths = Object.keys(all);
    // Anything that goes wrong keeps the change for retrySave and says so,
    // whether the write itself failed or a stat around it threw (access
    // revoked mid-session, say).
    const fail = (err: unknown, say = notSavedNotice): EditOutcome => {
      if (gen !== generation) return "discarded";
      unsaved = all;
      notice.value = say(err);
      return "failed";
    };
    let changed: boolean;
    try {
      changed = await changedOnDisk(h, paths, gen);
    } catch (err) {
      return fail(err);
    }
    if (gen !== generation) return "discarded";
    if (changed) {
      await reloadNow();
      return "reloaded";
    }
    // If the write fails part way (a host writes file by file) or the stat
    // after it throws, every path keeps its stamp from before the write and
    // is marked unverified: the next check reads back any whose stat moved,
    // so the app's own write is not taken for an outside one, and an
    // outside edit made meanwhile still reloads instead of being overwritten.
    const markUnverified = () => {
      if (gen === generation) for (const p of paths) unverified.set(p, all[p] ?? null);
    };
    try {
      const about: SaveAbout = { label, kept: paths.filter((p) => !outputs.value.has(p)) };
      const studioReceipt = all["airframe.lock.json"];
      if (h.kind !== "vscode" && typeof studioReceipt === "string" && studioReceipt.includes('"tokensStudio"') && paths.length > 1) {
        // File-writing hosts may leave a partial batch. Install the receipt
        // only after every source and output write succeeds. VS Code verifies
        // the entire held edit and applies it with a single WorkspaceEdit.
        const rest = { ...all };
        delete rest["airframe.lock.json"];
        await h.write(rest, about);
        if (gen !== generation) return "discarded";
        await h.write({ "airframe.lock.json": studioReceipt }, { label, kept: [] });
      } else {
        await h.write(all, about);
      }
    } catch (err) {
      markUnverified();
      return fail(err);
    }
    let now: (Stamp | null)[];
    try {
      now = await Promise.all(paths.map((p) => h.stat(p)));
    } catch (err) {
      markUnverified();
      return fail(err, notConfirmedNotice);
    }
    if (gen !== generation) return "discarded";
    paths.forEach((p, i) => {
      stamps.set(p, now[i] ?? null);
      unverified.delete(p);
    });
    unsaved = {};
    const settled = owed;
    owed = [];
    batch(() => settled.forEach((run) => run()));
    if (needsRetry(notice.value)) notice.value = null;
    if (h.canWrite) {
      const left = new Set(dirty.value);
      for (const p of paths) left.delete(p);
      dirty.value = left;
    }
    await derive(files.value, gen);
    return h.canWrite ? "saved" : "pending";
  }

  /**
   * change queues a save of the changes make computes from the files as
   * they stand once everything before it has run: core's tokenSet or
   * componentSet (the files and the outputs they regenerate), or texts
   * given outright. The host refuses a null, but for a file it made.
   * beside is what goes with it, and is undone and redone with it. The step
   * is named by saveAs (undo-steps.ts).
   */
  function applyEdit(make: (f: Files) => Promise<Record<string, string | null>>, beside?: Beside): Promise<EditOutcome> {
    const place: Place = { showing: options.showing?.(), beside };
    return edit(make, null, (h, before, changes, outcome, label) => {
      remember(h, before, changes, outcome, label, place);
      if (outcome === "saved" || outcome === "pending") beside?.apply();
      else if (outcome === "failed" && beside) owed.push(() => beside.apply());
    });
  }

  /**
   * applyRecordEdit is applyEdit for an edit made from one record's source
   * files as base holds them (null: a file the edit creates). Before
   * anything is applied, it reads each again through the host, and from
   * the app's own files: if either differs from base, someone changed the
   * record since the edit read it, so it writes nothing, says so
   * (CHANGED_NOTICE) and leaves the reload to the user, whose form was
   * filled from the old record. onRetried runs if its write fails and Save
   * again lands it, which the outcome here cannot say. beside is undone and
   * redone with the edit; what goes with its first landing is the caller's.
   */
  function applyRecordEdit(
    base: Record<string, string | null>,
    make: (f: Files) => Promise<Record<string, string | null>>,
    onRetried?: () => void,
    beside?: Beside,
  ): Promise<EditOutcome> {
    const place: Place = { showing: options.showing?.(), beside };
    return edit(make, base, (h, before, changes, outcome, label) => {
      remember(h, before, changes, outcome, label, place);
      if (outcome === "failed" && onRetried) owed.push(onRetried);
    });
  }

  /** sourceNow is each of paths as the host has it now, null when absent. */
  async function sourceNow(h: Host, paths: string[]): Promise<Record<string, string | null>> {
    const out: Record<string, string | null> = {};
    if (h.read) {
      for (const p of paths) out[p] = await h.read(p);
      return out;
    }
    const all = await h.readAll();
    for (const p of paths) out[p] = Object.hasOwn(all, p) ? (all[p] as string) : null;
    return out;
  }

  function edit(
    make: (f: Files) => Promise<Record<string, string | null>>,
    basedOn: Record<string, string | null> | null | (() => Record<string, string | null> | null),
    landed: (h: Host, before: Files, changes: Record<string, string | null>, outcome: EditOutcome, label: string) => void,
    named?: () => string,
  ): Promise<EditOutcome> {
    const h = host.value;
    if (!h) return Promise.reject(new Error("No project is open; open one, then edit it."));
    const asked = saveLabel("Edit");
    const queued = generation;
    const owner = projectGeneration;
    if (opening !== null) return Promise.resolve("discarded");
    return serial(async () => {
      if (owner !== projectGeneration || host.value !== h || opening !== null || (basedOn === null && queued !== generation)) return "discarded";
      const base = typeof basedOn === "function" ? basedOn() : basedOn;
      if (base === null && basedOn !== null) return "discarded";
      const gen = generation;
      if (base) {
        const paths = Object.keys(base);
        let disk: Record<string, string | null>;
        try {
          disk = await sourceNow(h, paths);
        } catch (err) {
          if (gen !== generation) return "discarded";
          notice.value = notSavedNotice(err);
          return "failed";
        }
        if (gen !== generation) return "discarded";
        const read = (p: string) => (Object.hasOwn(files.value, p) ? (files.value[p] as string) : null);
        if (paths.some((p) => disk[p] !== base[p] || read(p) !== base[p])) {
          notice.value = CHANGED_NOTICE;
          return "refused";
        }
      }
      const changes = await make(files.value);
      if (gen !== generation) return "discarded";
      const before = files.value;
      const label = named?.() ?? asked;
      batch(() => {
        const merged = { ...files.value, ...changes };
        files.value = Object.fromEntries(
          Object.entries(merged).filter((e): e is [string, string] => e[1] !== null),
        );
        dirty.value = new Set([...dirty.value, ...Object.keys(changes)]);
      });
      const outcome = await save(h, gen, changes, label);
      // Another project opened during the write has its own history, which this step is no part of.
      if (owner === projectGeneration && host.value === h) landed(h, before, changes, outcome, label);
      return outcome;
    });
  }

  /**
   * applyChanges saves texts as given, after any save in progress: the
   * Source tab's way to mend a file core cannot parse, and so cannot edit.
   */
  function applyChanges(changes: Record<string, string | null>): Promise<EditOutcome> {
    return applyEdit(() => Promise.resolve(changes));
  }

  /**
   * tidy writes, as one change, what make gives (the texts a command would
   * write) where they differ from the files, and says how it went in the
   * notice: how many files were written, that none needed it, or why
   * nothing was (what the command refused, as `Not <done>:`). The Project
   * menu's Format Files and Build Outputs (project-commands.ts) run on it.
   */
  async function applyTidy(done: string, make: (f: Files) => Promise<Record<string, string>>): Promise<EditOutcome> {
    let count = 0;
    // A command from a project since closed must not speak over the open one.
    const gen = generation;
    try {
      const outcome = await applyEdit(async (f) => {
        const changes = changedOnly(f, await make(f));
        count = Object.keys(changes).length;
        return changes;
      });
      if (gen !== generation) return "discarded";
      if (outcome === "saved" || outcome === "pending") {
        notice.value = count === 0 ? `Nothing to change: already ${done}.` : `${capital(done)} ${count} ${count === 1 ? "file" : "files"}.`;
      }
      return outcome;
    } catch (err) {
      if (gen !== generation) return "discarded";
      notice.value = `Not ${done}: ${reason(err)}`;
      return "failed";
    }
  }

  /** applyRestore gives files the older texts History or git has of them, as one change, and makes the outputs again; the notice says when it can't. It rejects, writing nothing, when a file no longer holds its text of shown (checkShown). */
  async function applyRestore(texts: Files, shown: Files): Promise<EditOutcome> {
    let unmade: string | null = null;
    const outcome = await applyEdit(async (f) => {
      checkShown(f, shown, texts);
      return withOutputs(f, texts, texts, (cause) => { unmade = cause; });
    });
    if (unmade !== null && (outcome === "saved" || outcome === "pending")) notice.value = `Restored. ${unmadeNotice(unmade)}`;
    return outcome;
  }

  /** newErrors is what lint would report as errors with texts in place, and doesn't now: the outputs aside, which a restore makes again. */
  async function newErrors(texts: Files): Promise<string[]> {
    const said = (r: LintReport) => r.errors.filter((d) => !outputs.value.has(d.file)).map((d) => `${d.file}: ${d.message}`);
    const [now, then] = await Promise.all([core.lint(files.value), core.lint({ ...files.value, ...texts })]);
    const known = new Set(said(now));
    return [...new Set(said(then))].filter((problem) => !known.has(problem));
  }

  /** retrySave writes the changes a failed save kept. */
  function retrySave(): Promise<EditOutcome> {
    const h = host.value;
    if (!h) return Promise.reject(new Error("No project is open; open one, then edit it."));
    const gen = generation;
    return serial(() => (gen !== generation ? Promise.resolve<EditOutcome>("discarded") : save(h, gen, {}, "Edit")));
  }

  /**
   * checkDisk stats every file read (on window focus, say) and reloads if
   * any changed, after any save in progress. It reports whether it
   * reloaded, and never rejects: a failure becomes the notice.
   */
  function checkDisk(): Promise<boolean> {
    const queued = generation;
    return serial(async () => {
      const h = host.value;
      const gen = generation;
      // Nothing to check when the host was read afresh since this was asked
      // for, or an open is reading one now.
      if (!h || gen !== queued || opening !== null) return false;
      try {
        const changed = await changedOnDisk(h, [...new Set([...stamps.keys(), ...unverified.keys()])], gen);
        if (!changed || gen !== generation) return false;
        await reloadNow();
        return true;
      } catch (err) {
        if (gen === generation) notice.value = checkFailedNotice(err);
        return false;
      }
    });
  }

  /** markDownloaded clears dirty once a view-only host's changes are downloaded. */
  function markDownloaded(): void {
    dirty.value = new Set();
  }

  function close(): void {
    projectGeneration++;
    generation++;
    opening = null;
    stamps = new Map();
    loaded = new Set();
    unverified = new Map();
    unsaved = {};
    owed = [];
    steps.clear();
    batch(() => {
      host.value = null;
      files.value = {};
      content.value = DEFAULT_CONTENT;
      outputs.value = new Set();
      lint.value = null;
      dirty.value = new Set();
      notice.value = null;
    });
  }

  return {
    host,
    files,
    lint,
    dirty,
    notice,
    reads,
    open,
    reload,
    applyEdit,
    applyRecordEdit,
    applyChanges,
    applyTidy,
    applyRestore,
    newErrors,
    content,
    outputs,
    canUndo: steps.canUndo,
    canRedo: steps.canRedo,
    undoLabel: steps.undoLabel,
    redoLabel: steps.redoLabel,
    undo,
    redo,
    retrySave,
    checkDisk,
    markDownloaded,
    close,
  };
}

export type AppState = ReturnType<typeof createState>;
