// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Undo and Redo of saved edits, as the project menu, the edit page and the
// keyboard run them: the state (state.ts) keeps the steps, and this says
// what happened in the notice.

import { app } from "./store.ts";

/** What an undone and a redone edit say, which the notice offers the other step for. */
export const UNDONE = "Undid the last edit.";
export const REDONE = "Made the edit again.";

type Outcome = Awaited<ReturnType<typeof app.undo>>;

/** say reports a step that landed; one that did not has its own notice from the state. */
function say(outcome: Outcome, done: string, none: string): Outcome {
  if (outcome === null) app.notice.value = none;
  else if (outcome === "saved" || outcome === "pending") app.notice.value = done;
  return outcome;
}

/** undo takes back the last saved edit, its generated files included. */
export async function undo(): Promise<Outcome> {
  return say(await app.undo(), UNDONE, "Nothing to undo.");
}

/** redo makes the last undone edit again. */
export async function redo(): Promise<Outcome> {
  return say(await app.redo(), REDONE, "Nothing to redo.");
}

const isTyping = (target: EventTarget | null): boolean =>
  target instanceof HTMLElement && (target.isContentEditable || target.closest("input:not([type=checkbox]):not([type=radio]):not([type=range]), textarea, select, dialog, .cm-editor") !== null);

/**
 * listenUndo undoes and redoes saved edits from the keyboard (⌘Z and ⇧⌘Z,
 * or Ctrl+Z and Ctrl+Y) outside text fields, whose own undo those keys are.
 * It returns the way to stop.
 */
export function listenUndo(target: Document): () => void {
  const listen = (event: KeyboardEvent) => {
    if (event.defaultPrevented || event.repeat || event.altKey || !(event.metaKey || event.ctrlKey) || isTyping(event.composedPath()[0] ?? event.target)) return;
    const key = event.key.toLowerCase();
    const isUndo = key === "z" && !event.shiftKey;
    const isRedo = (key === "z" && event.shiftKey) || (key === "y" && event.ctrlKey && !event.metaKey);
    if (isUndo && app.canUndo.peek()) void undo();
    else if (isRedo && app.canRedo.peek()) void redo();
    else return;
    event.preventDefault();
  };
  target.addEventListener("keydown", listen);
  return () => target.removeEventListener("keydown", listen);
}
