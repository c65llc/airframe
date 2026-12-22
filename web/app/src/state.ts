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

import { batch, computed, signal } from "@preact/signals";
import type { AirframeCore, Files, LintReport } from "@c65llc/airframe-core";

import type { Host, Stamp } from "./host/host.ts";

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

/** One saved edit: every text it changed, as it was and as it became. */
interface Undoable {
  before: Record<string, string>;
  after: Record<string, string>;
  beside?: Beside | undefined;
}

/** What goes with an edit but is in no file, such as drafts that follow a renamed token: apply runs once it is saved or redone, revert once it is undone. After a failed write, that is once Save again lands it. */
export interface Beside {
  apply(): void;
  revert(): void;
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

export function createState(core: StateCore) {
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

  /** Saved edits Undo can take back, the newest last, and those Undo took back, which Redo makes again. */
  const undone = signal<readonly Undoable[]>([]);
  const done = signal<readonly Undoable[]>([]);
  const canUndo = computed(() => done.value.length > 0);
  const canRedo = computed(() => undone.value.length > 0);
  const forgetHistory = () => batch(() => {
    done.value = [];
    undone.value = [];
  });

  /**
   * remember records an edit that landed. One that made a file cannot be
   * taken back (a host never deletes), and neither can any before it, since
   * their old texts would undo parts of it. In VS Code the editor's own
   * undo covers the app's edits.
   */
  function remember(h: Host, before: Files, changes: Record<string, string | null>, outcome: EditOutcome, beside?: Beside): void {
    if (h.kind === "vscode") return;
    if (outcome !== "saved" && outcome !== "pending") {
      // A failed write is kept for Save again: what it changed is no longer one clean step.
      if (outcome === "failed") forgetHistory();
      return;
    }
    const paths = Object.keys(changes).filter((p) => before[p] !== (changes[p] ?? undefined));
    if (paths.length === 0) return;
    if (paths.some((p) => !Object.hasOwn(before, p) || changes[p] === null)) return forgetHistory();
    const step: Undoable = {
      before: Object.fromEntries(paths.map((p) => [p, before[p] as string])),
      after: Object.fromEntries(paths.map((p) => [p, changes[p] as string])),
      beside,
    };
    batch(() => {
      done.value = [...done.value, step];
      undone.value = [];
    });
  }

  /**
   * step writes one side of the newest of from back and moves it to to; null
   * when there is none. Which is newest is asked in the edit's own turn, so
   * that two presses in a row take back two edits.
   */
  async function step(from: typeof done, to: typeof done, side: (u: Undoable) => { now: Record<string, string>; then: Record<string, string> }): Promise<EditOutcome | null> {
    let last: Undoable | undefined;
    if (from.value.length === 0) return null;
    const outcome = await edit(
      () => Promise.resolve(last ? side(last).then : {}),
      () => {
        last = from.value.at(-1);
        return last ? side(last).now : null;
      },
      (_host, _before, _changes, landed) => {
        const moved = last;
        // As for any edit: a failed write is kept for Save again, and is no longer one clean step.
        if (landed === "failed") {
          const beside = moved?.beside;
          if (beside) owed.push(() => (from === done ? beside.revert() : beside.apply()));
          return forgetHistory();
        }
        if (moved === undefined || (landed !== "saved" && landed !== "pending")) return;
        batch(() => {
          from.value = from.value.filter((u) => u !== moved);
          to.value = [...to.value, moved];
          if (from === done) moved.beside?.revert();
          else moved.beside?.apply();
        });
      },
    );
    return last ? outcome : null;
  }

  /** undo takes back the last saved edit, unless one of its files changed since. */
  const undo = () => step(done, undone, (u) => ({ now: u.after, then: u.before }));

  /** redo makes the last undone edit again. */
  const redo = () => step(undone, done, (u) => ({ now: u.before, then: u.after }));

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

  /** derive lints f, unless something newer has started meanwhile. */
  async function derive(f: Files, gen: number): Promise<void> {
    const l = await core.lint(f);
    if (gen !== generation) return;
    lint.value = l;
  }

  /** load reads h afresh, as generation gen. */
  async function load(h: Host, gen: number): Promise<boolean> {
    const f = await h.readAll();
    const s = await stampAll(h, f);
    if (gen !== generation) return false;
    stamps = s;
    loaded = new Set(Object.keys(f));
    unverified = new Map();
    unsaved = {};
    owed = [];
    forgetHistory();
    batch(() => {
      host.value = h;
      files.value = f;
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
  async function save(h: Host, gen: number, changes: Record<string, string | null>): Promise<EditOutcome> {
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
      const studioReceipt = all["airframe.lock.json"];
      if (h.kind !== "vscode" && typeof studioReceipt === "string" && studioReceipt.includes('"tokensStudio"') && paths.length > 1) {
        // File-writing hosts may leave a partial batch. Install the receipt
        // only after every source and output write succeeds. VS Code verifies
        // the entire held edit and applies it with a single WorkspaceEdit.
        const outputs = { ...all };
        delete outputs["airframe.lock.json"];
        await h.write(outputs);
        if (gen !== generation) return "discarded";
        await h.write({ "airframe.lock.json": studioReceipt });
      } else {
        await h.write(all);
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
   * given outright. The host refuses a null (Airframe never deletes).
   * beside is what goes with it, and is undone and redone with it.
   */
  function applyEdit(make: (f: Files) => Promise<Record<string, string | null>>, beside?: Beside): Promise<EditOutcome> {
    return edit(make, null, (h, before, changes, outcome) => {
      remember(h, before, changes, outcome, beside);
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
   * again lands it, which the outcome here cannot say.
   */
  function applyRecordEdit(
    base: Record<string, string | null>,
    make: (f: Files) => Promise<Record<string, string | null>>,
    onRetried?: () => void,
  ): Promise<EditOutcome> {
    return edit(make, base, (h, before, changes, outcome) => {
      remember(h, before, changes, outcome);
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
    landed: typeof remember = remember,
  ): Promise<EditOutcome> {
    const h = host.value;
    if (!h) return Promise.reject(new Error("No project is open; open one, then edit it."));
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
      batch(() => {
        const merged = { ...files.value, ...changes };
        files.value = Object.fromEntries(
          Object.entries(merged).filter((e): e is [string, string] => e[1] !== null),
        );
        dirty.value = new Set([...dirty.value, ...Object.keys(changes)]);
      });
      const outcome = await save(h, gen, changes);
      // Another project opened during the write has its own history, which this step is no part of.
      if (owner === projectGeneration && host.value === h) landed(h, before, changes, outcome);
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

  /** retrySave writes the changes a failed save kept. */
  function retrySave(): Promise<EditOutcome> {
    const h = host.value;
    if (!h) return Promise.reject(new Error("No project is open; open one, then edit it."));
    const gen = generation;
    return serial(() => (gen !== generation ? Promise.resolve<EditOutcome>("discarded") : save(h, gen, {})));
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
    forgetHistory();
    batch(() => {
      host.value = null;
      files.value = {};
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
    canUndo,
    canRedo,
    undo,
    redo,
    retrySave,
    checkDisk,
    markDownloaded,
    close,
  };
}

export type AppState = ReturnType<typeof createState>;
