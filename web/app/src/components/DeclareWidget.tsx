// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Declare Starboard Widget… dialog (widget-declare.ts): pick one of the
// Starboard project's widgets, see the tokens `airframe widget declare`
// would write, and declare them.

import { useEffect, useRef, useState } from "preact/hooks";
import type { DeclareWidgetResult, Files } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { app } from "../store.ts";
import { saveAs } from "../undo-steps.ts";
import { declarationChanges, declaredNotice, declareWidgetOpen, readStarboard } from "../widget-declare.ts";
import type { StarboardRead } from "../widget-declare.ts";

const message = (err: unknown) => (err instanceof Error && err.message ? err.message : String(err));

type Preview = { id: string; result: DeclareWidgetResult } | { id: string; error: string };

export function DeclareWidget() {
  const isOpen = declareWidgetOpen.value;
  const dialog = useRef<HTMLDialogElement>(null);
  const [read, setRead] = useState<StarboardRead | { error: string } | null>(null);
  const [id, setId] = useState("");
  const [preview, setPreview] = useState<Preview | null>(null);
  const [saving, setSaving] = useState(false);
  const files = app.files.value;

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (isOpen && !d.open) d.showModal();
    if (!isOpen && d.open) d.close();
  }, [isOpen]);

  // Another project opened while the dialog was open: its Starboard files
  // and widget were the old project's, so the dialog closes rather than
  // declare them into the new one.
  const openHost = app.host.value;
  useEffect(() => {
    declareWidgetOpen.value = false;
  }, [openHost]);

  useEffect(() => {
    const host = app.host.value;
    if (!isOpen || !host) return;
    setRead(null);
    setPreview(null);
    let live = true;
    readStarboard(getCore(), host, app.files.peek()).then(
      (r) => {
        if (!live) return;
        setRead(r);
        setId("widgets" in r ? (r.widgets[0]?.id ?? "") : "");
      },
      (err: unknown) => live && setRead({ error: message(err) }),
    );
    return () => {
      live = false;
    };
  }, [isOpen]);

  const starboard: Files | null = read && "starboard" in read ? read.starboard : null;
  useEffect(() => {
    if (!starboard || id === "") return;
    let live = true;
    declarationChanges(getCore(), files, starboard, id).then(
      ({ result }) => live && setPreview({ id, result }),
      (err: unknown) => live && setPreview({ id, error: message(err) }),
    );
    return () => {
      live = false;
    };
  }, [starboard, id, files]);

  async function declare(e: Event) {
    e.preventDefault();
    if (!starboard || id === "" || saving) return;
    setSaving(true);
    let result: DeclareWidgetResult | null = null;
    let error: unknown = null;
    const outcome = await saveAs("Declare Widget", () => app.applyEdit(async (f) => {
      try {
        const planned = await declarationChanges(getCore(), f, starboard, id);
        result = planned.result;
        return planned.changes;
      } catch (err) {
        error = err;
        return {};
      }
    }));
    setSaving(false);
    if (outcome === "discarded") return;
    if (error) app.notice.value = `Airframe could not declare widget ${id}: ${message(error)}. Fix it, then declare the widget again.`;
    else if (result) app.notice.value = declaredNotice(outcome, id, result) ?? app.notice.value;
    declareWidgetOpen.value = false;
  }

  const shown = preview && preview.id === id ? preview : null;
  const ready = shown !== null && "result" in shown && !saving;
  return (
    <dialog ref={dialog} class="declare-widget" aria-labelledby="declare-widget-title" onClose={() => (declareWidgetOpen.value = false)}>
      <form class="declare-widget__form" onSubmit={declare}>
        <h2 id="declare-widget-title">Declare Starboard Widget</h2>
        {read === null ? <p role="status">Reading the Starboard project…</p> : null}
        {read && "error" in read ? <p role="alert">Could not read the Starboard project: {read.error}</p> : null}
        {read && "missing" in read ? (
          <p role="status">
            No Starboard project here: Airframe looks for <code>{read.missing}</code> in this folder, as <code>airframe widget declare</code> does.
          </p>
        ) : null}
        {read && "widgets" in read && read.widgets.length === 0 ? <p role="status">The Starboard project defines no widgets.</p> : null}
        {read && "widgets" in read && read.widgets.length > 0 ? (
          <>
            <label class="declare-widget__field">
              <span>Widget</span>
              <select value={id} onChange={(e) => setId(e.currentTarget.value)}>
                {read.widgets.map((w) => (
                  <option key={w.id} value={w.id}>
                    {w.title ? `${w.title} (${w.id})` : w.id}
                  </option>
                ))}
              </select>
            </label>
            {shown === null ? <p role="status">Working out the tokens…</p> : null}
            {shown && "error" in shown ? <p role="alert">{shown.error}</p> : null}
            {shown && "result" in shown ? (
              <div role="status">
                <p>
                  {shown.result.minted?.length ?? 0} tokens in <code>{shown.result.file}</code>, each aliasing the token the widget picks:
                </p>
                <ul class="declare-widget__tokens">
                  {(shown.result.minted ?? []).map((t) => (
                    <li key={t.name}>
                      <code>{t.name}</code> → <code>{t.target}</code>
                      {t.component ? ` (listed in component ${t.component})` : ""}
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
          </>
        ) : null}
        <div class="declare-widget__actions">
          <button type="button" class="button" onClick={() => (declareWidgetOpen.value = false)}>
            Cancel
          </button>
          {read && "widgets" in read && read.widgets.length > 0 ? (
            <button type="submit" class="button button--primary" disabled={!ready}>
              Declare Widget
            </button>
          ) : null}
        </div>
      </form>
    </dialog>
  );
}
