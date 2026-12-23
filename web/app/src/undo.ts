// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Undo and Redo as the menus, the edit page's button and the keyboard run
// them: first what is typed and not saved in the record showing
// (drafts.ts), then the saved edits the state keeps (state.ts), going back
// to the record the edit was made on. The notice says what happened, and
// offers the way back.

import { computed, signal } from "@preact/signals";

import { arrivalFor, recordOf } from "./arrival.ts";
import { getCore } from "./core.ts";
import { canUndoDraft, colourDraftKey, editDraftKey, undoDraft } from "./drafts.ts";
import { hrefFor, navigate, route } from "./router.ts";
import type { Route } from "./router.ts";
import { unmadeNotice } from "./state.ts";
import type { Place } from "./state.ts";
import { app } from "./store.ts";
import { undoKey } from "./undo-steps.ts";
import type { Direction, UndoStep } from "./undo-steps.ts";

type Outcome = Awaited<ReturnType<typeof app.undo>>;

/** The notice of the last undo or redo, and the way back it offers. */
export const stepNotice = signal<{ notice: string; offers: Direction } | null>(null);

/** isShowing reports whether key is what a draft of the record showing, or an axis of the modes showing, is kept under. */
function isShowing(key: string): boolean {
  if (route.value.name === "modes") return key.startsWith(editDraftKey("axis "));
  if (route.value.name === "contrastEdit" && route.value.rule === undefined) return key === editDraftKey("contrast rule new");
  const record = recordOf(route.value);
  return record !== null && (key === editDraftKey(`${record.kind} ${record.id}`) || (record.kind === "token" && key === colourDraftKey(record.id)));
}

const hasDraftStep = computed(() => app.host.value !== null && app.host.value.kind !== "vscode" && canUndoDraft(isShowing));

export const canUndo = computed(() => hasDraftStep.value || app.canUndo.value);
export const canRedo = computed(() => app.canRedo.value);
/** What Undo would take: the draft's last change, or a saved edit by its name. */
export const undoLabel = computed(() => (hasDraftStep.value ? "Unsaved Change" : app.undoLabel.value));
export const redoLabel = computed(() => app.redoLabel.value);

/** isSameRecord reports whether a and b show one record, whichever view of it. */
function isSameRecord(a: Route, b: Route): boolean {
  const [x, y] = [recordOf(a), recordOf(b)];
  return x !== null && y !== null && x.kind === y.kind && x.id === y.id;
}

/** goBack shows the record step was made on, where it names one that is still there and it is not showing. */
async function goBack(step: UndoStep<Place>): Promise<void> {
  const at = step.place.showing as Route | undefined;
  const host = app.host.value;
  const from = route.value;
  if (!at || recordOf(at) === null || isSameRecord(at, from)) return;
  const { to } = await arrivalFor(at, getCore(), app.files.value);
  // Whoever has gone on to somewhere else meanwhile keeps their place.
  if (app.host.value === host && route.value === from && hrefFor(to) === hrefFor(at)) navigate(at);
}

/** run takes one step, says what it was, and goes back to where it was made. */
async function run(dir: Direction): Promise<Outcome> {
  let taken: UndoStep<Place> | undefined;
  let unmade: string | null = null;
  const outcome = await app[dir]((step, cause) => { taken = step; unmade = cause; });
  if (outcome === null && !taken) {
    if (app.notice.value === null) app.notice.value = `Nothing to ${dir}.`;
    return outcome;
  }
  if (!taken) return outcome;
  if (outcome === "saved" || outcome === "pending") {
    const notice = `${dir === "undo" ? "Undid" : "Redid"} ${taken.label}.${unmade === null ? "" : ` ${unmadeNotice(unmade)}`}`;
    stepNotice.value = { notice, offers: dir === "undo" ? "redo" : "undo" };
    app.notice.value = notice;
  }
  await goBack(taken);
  return outcome;
}

/** undo takes back the last change to the draft showing, or the last saved edit, its generated files included. */
export async function undo(): Promise<Outcome> {
  if (hasDraftStep.peek() && undoDraft(isShowing)) return null;
  return run("undo");
}

/** redo makes the last undone edit again. */
export function redo(): Promise<Outcome> {
  return run("redo");
}

/**
 * listenUndo undoes and redoes from the keyboard (undoKey), outside text
 * fields, whose own undo those keys are. The desktop menu's Undo and Redo
 * press the same keys (host/desktop-edit.ts). It returns the way to stop.
 */
export function listenUndo(target: Document): () => void {
  const listen = (event: KeyboardEvent) => {
    const what = undoKey(event);
    if (what === "undo" && canUndo.peek()) void undo();
    else if (what === "redo" && canRedo.peek()) void redo();
    else return;
    event.preventDefault();
  };
  target.addEventListener("keydown", listen);
  return () => target.removeEventListener("keydown", listen);
}
