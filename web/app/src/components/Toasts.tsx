// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Polite announcements in the corner: "Reloaded: changed on disk", a save
// the folder refused (with Save again), an edit refused because its record
// changed on disk (with Reload), and the service worker's "Update
// available".

import { app } from "../store.ts";
import { applyUpdate, dismissUpdate, updateAvailable } from "../pwa.ts";
import { CHANGED_NOTICE, needsRetry } from "../state.ts";
import { renamedCitations } from "../token-rename.ts";
import { canRedo, canUndo, redo, stepNotice, undo } from "../undo.ts";
import { RulingLink } from "./RulingRefs.tsx";

export function Toasts() {
  const notice = app.notice.value;
  const renamed = notice !== null && renamedCitations.value?.notice === notice ? renamedCitations.value : null;
  const offers = notice !== null && stepNotice.value?.notice === notice ? stepNotice.value.offers : null;
  return (
    <div class="toasts" role="status" aria-live="polite">
      {notice ? (
        <div class="toast">
          <span class="toast__text">{notice}</span>
          {renamed?.rulings.map((id) => <RulingLink key={id} id={id}>Open {id}</RulingLink>)}
          {(offers === "undo" || renamed) && canUndo.value ? (
            <button type="button" class="button button--small" onClick={() => void undo()}>Undo</button>
          ) : null}
          {offers === "redo" && canRedo.value ? (
            <button type="button" class="button button--small" onClick={() => void redo()}>Redo</button>
          ) : null}
          {needsRetry(notice) ? (
            <button type="button" class="button button--small button--primary" onClick={() => void app.retrySave()}>
              Save again
            </button>
          ) : null}
          {notice === CHANGED_NOTICE ? (
            <button type="button" class="button button--small button--primary" onClick={() => void app.reload()}>
              Reload
            </button>
          ) : null}
          <button
            type="button"
            class="button button--small"
            onClick={() => {
              app.notice.value = null;
            }}
          >
            Dismiss
          </button>
        </div>
      ) : null}
      {updateAvailable.value ? (
        <div class="toast">
          <span class="toast__text">Update available</span>
          <button type="button" class="button button--small button--primary" onClick={applyUpdate}>
            Reload
          </button>
          <button type="button" class="button button--small" onClick={dismissUpdate}>
            Later
          </button>
        </div>
      ) : null}
    </div>
  );
}
