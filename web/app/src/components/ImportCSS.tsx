// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Import CSS… dialog (css-import.ts): choose stylesheets, see what
// `airframe import css` makes of them (its findings, its summary and the
// token files it writes), and import them.

import { useEffect, useRef, useState } from "preact/hooks";
import type { Diagnostic, ImportCSSResult } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { blocker, importChanges, importCSSOpen, importedNotice, readSheets, type Sheets } from "../css-import.ts";
import { app } from "../store.ts";
import { saveAs } from "../undo-steps.ts";

const message = (err: unknown) => (err instanceof Error && err.message ? err.message : String(err));

/** The findings shown before "and N more". */
const SHOWN = 8;

const where = (d: Diagnostic) => (d.line ? `${d.file}:${d.line}` : d.file);

type Preview = { sheets: Sheets; result: ImportCSSResult } | { error: string };

export function ImportCSS() {
  const isOpen = importCSSOpen.value;
  const dialog = useRef<HTMLDialogElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const [sheets, setSheets] = useState<Sheets | null>(null);
  // Bumped by each pick and each open or close, so a slow read of an earlier pick cannot land over a later one.
  const picking = useRef(0);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [replace, setReplace] = useState(false);
  const [saving, setSaving] = useState(false);
  const files = app.files.value;

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    picking.current++;
    if (isOpen && !d.open) {
      setSheets(null);
      setPreview(null);
      setReplace(false);
      // The input keeps its last pick while the dialog stays mounted, and picking the same file again fires no change.
      if (input.current) input.current.value = "";
      d.showModal();
    }
    if (!isOpen && d.open) d.close();
  }, [isOpen]);

  // The import is planned against the open project: another project closes it.
  const openHost = app.host.value;
  useEffect(() => {
    importCSSOpen.value = false;
  }, [openHost]);

  useEffect(() => {
    if (!isOpen || sheets === null) return;
    let live = true;
    getCore()
      .importCSS(files, sheets.text, sheets.order)
      .then(
        (result) => live && setPreview({ sheets, result }),
        (err: unknown) => live && setPreview({ error: message(err) }),
      );
    return () => {
      live = false;
    };
  }, [isOpen, sheets, files]);

  async function choose(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const picked = [...(input.files ?? [])];
    const pick = ++picking.current;
    setPreview(null);
    setSheets(null);
    if (picked.length === 0) return;
    try {
      const read = await readSheets(picked);
      if (pick === picking.current) setSheets(read);
    } catch (err) {
      if (pick === picking.current) setPreview({ error: message(err) });
    }
  }

  async function submit(e: Event) {
    e.preventDefault();
    if (sheets === null || saving) return;
    setSaving(true);
    let result: ImportCSSResult | null = null;
    let error: unknown = null;
    const outcome = await saveAs("Import CSS", () => app.applyEdit(async (f) => {
      try {
        const planned = await importChanges(getCore(), f, sheets, replace);
        result = planned.result;
        return planned.changes;
      } catch (err) {
        error = err;
        return {};
      }
    }));
    setSaving(false);
    if (outcome === "discarded") return;
    if (error) app.notice.value = `Airframe could not import the stylesheets: ${message(error)}`;
    else if (result) app.notice.value = importedNotice(outcome, result) ?? app.notice.value;
    importCSSOpen.value = false;
  }

  const shown = preview && "result" in preview && preview.sheets === sheets ? preview.result : null;
  const findings = shown ? [...shown.diagnostics.errors, ...shown.diagnostics.warnings] : [];
  const why = shown ? blocker(shown, replace) : null;
  return (
    <dialog ref={dialog} class="import-css" aria-labelledby="import-css-title" onClose={() => (importCSSOpen.value = false)}>
      <form class="import-css__form" onSubmit={submit}>
        <h2 id="import-css-title">Import CSS</h2>
        <p>
          Airframe reads the custom properties (<code>--name: value</code>) in the stylesheets, maps their selectors and media queries onto the
          project's modes, and writes primitive and semantic token files, once the CSS it would generate is proved to match.
        </p>
        <label class="import-css__field">
          <span>Stylesheets</span>
          <input ref={input} type="file" accept=".css,text/css" multiple onChange={choose} />
        </label>
        {preview && "error" in preview ? <p role="alert">{preview.error}</p> : null}
        {sheets !== null && preview === null ? <p role="status">Checking the import…</p> : null}
        {shown ? (
          <div role="status" class="import-css__result">
            {sheets !== null && sheets.order.length > 1 ? <p>Read in the order picked, later ones winning: {sheets.order.join(", ")}.</p> : null}
            <p>{shown.summary}.</p>
            {findings.length > 0 ? (
              <ul class="import-css__findings" aria-label="Findings">
                {findings.slice(0, SHOWN).map((d, i) => (
                  <li key={i} class={`import-css__finding import-css__finding--${d.severity}`}>
                    {where(d)}: {d.severity} {d.rule}: {d.message}
                  </li>
                ))}
                {findings.length > SHOWN ? <li>… and {findings.length - SHOWN} more</li> : null}
              </ul>
            ) : null}
            {!shown.failed ? (
              <p>
                Writes{" "}
                {Object.keys(shown.files)
                  .sort()
                  .map((p, i) => (
                    <span key={p}>
                      {i > 0 ? " and " : ""}
                      <code>{p}</code>
                    </span>
                  ))}
                .
              </p>
            ) : null}
            {shown.existing.length > 0 && shown.stale.length === 0 && !shown.failed ? (
              <label class="import-css__replace">
                <input type="checkbox" checked={replace} onChange={(e) => setReplace(e.currentTarget.checked)} /> Replace {shown.existing.join(" and ")}
              </label>
            ) : null}
            {why !== null && !(shown.existing.length > 0 && !replace && shown.stale.length === 0 && !shown.failed) ? <p class="import-css__why">{why}</p> : null}
          </div>
        ) : null}
        <div class="import-css__actions">
          <button type="button" class="button" onClick={() => (importCSSOpen.value = false)}>
            Cancel
          </button>
          <button type="submit" class="button button--primary" disabled={shown === null || why !== null || saving}>
            Import
          </button>
        </div>
      </form>
    </dialog>
  );
}
