// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Rename Token dialog (token-rename.ts): a new name, the plan
// `airframe rename` would make for it, and the rename.

import { useEffect, useRef, useState } from "preact/hooks";
import type { RenameResult } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { moveTokenDrafts } from "../drafts.ts";
import { navigate } from "../router.ts";
import { app } from "../store.ts";
import { planSummary, renameChanges, renamedNotice, renameTarget } from "../token-rename.ts";

const message = (err: unknown) => (err instanceof Error && err.message ? err.message : String(err));

type Preview = { key: string; result: RenameResult; changes: number } | { key: string; error: string };

export function RenameToken() {
  const old = renameTarget.value;
  const dialog = useRef<HTMLDialogElement>(null);
  const [name, setName] = useState("");
  const [path, setPath] = useState("");
  const [allowManual, setAllowManual] = useState(false);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [saving, setSaving] = useState(false);
  const files = app.files.value;

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (old !== null && !d.open) d.showModal();
    if (old === null && d.open) d.close();
    setName(old ?? "");
    setPath("");
    setAllowManual(false);
    setPreview(null);
  }, [old]);

  // Another project opened while the dialog was open: the token was the
  // old project's, so the dialog closes rather than rename in the new one.
  const openHost = app.host.value;
  useEffect(() => {
    renameTarget.value = null;
  }, [openHost]);

  const wanted = name.trim();
  const key = `${old}\u0000${wanted}\u0000${path.trim()}`;
  useEffect(() => {
    if (old === null || wanted === "" || wanted === old) return;
    let live = true;
    // The preview always shows manual items; whether to write them is the checkbox's.
    const timer = setTimeout(() => {
      renameChanges(getCore(), files, { old, new: wanted, path: path.trim(), allowManual: true }).then(
        ({ result, changes }) => live && setPreview({ key, result, changes: Object.keys(changes).length }),
        (err: unknown) => live && setPreview({ key, error: message(err) }),
      );
    }, 200);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [old, wanted, path, files]);

  const close = () => (renameTarget.value = null);

  async function rename(e: Event) {
    e.preventDefault();
    if (old === null || saving) return;
    setSaving(true);
    let result: RenameResult | null = null;
    let error: unknown = null;
    const ask = { old, new: wanted, path: path.trim(), allowManual };
    const outcome = await app.applyEdit(async (f) => {
      try {
        const planned = await renameChanges(getCore(), f, ask);
        result = planned.result;
        return planned.changes;
      } catch (err) {
        error = err;
        return {};
      }
    }, {
      apply: () => {
        if (result) moveTokenDrafts(result);
      },
      revert: () => {
        if (result) moveTokenDrafts({ old: result.new, new: result.old, oldPath: result.newPath, newPath: result.oldPath });
      },
    });
    setSaving(false);
    if (outcome === "discarded") return;
    if (error) {
      app.notice.value = `Airframe could not rename ${old} to ${wanted}: ${message(error)}. Fix it, then rename again.`;
      return;
    }
    const done: RenameResult | null = result;
    if (done) app.notice.value = renamedNotice(outcome, done) ?? app.notice.value;
    close();
    // A view-only folder's rename is pending download but already in the app's files: open the new name either way.
    if (done && (outcome === "saved" || outcome === "pending")) navigate({ name: "tokens", token: wanted });
  }

  const shown = preview && preview.key === key ? preview : null;
  const plan = shown && "result" in shown ? shown : null;
  const manual = plan?.result.manual ?? [];
  const ready = plan !== null && plan.changes > 0 && (manual.length === 0 || allowManual) && !saving;
  return (
    <dialog ref={dialog} class="rename-token" aria-labelledby="rename-token-title" onClose={close}>
      <form class="rename-token__form" onSubmit={rename}>
        <h2 id="rename-token-title">
          Rename <code>{old}</code>
        </h2>
        <p class="rename-token__note">
          Updates every reference: aliases, <code>airframe.yaml</code>, components, invariants and each platform&rsquo;s consumer files, then
          rebuilds the outputs.
        </p>
        <label class="rename-token__field">
          <span>New name</span>
          <input type="text" value={name} spellcheck={false} autocomplete="off" onInput={(e) => setName(e.currentTarget.value)} />
        </label>
        <label class="rename-token__field">
          <span>
            Path <span class="rename-token__hint">(optional; dotted, as in the token file)</span>
          </span>
          <input type="text" value={path} spellcheck={false} autocomplete="off" placeholder="from the name" onInput={(e) => setPath(e.currentTarget.value)} />
        </label>
        {wanted === "" || wanted === old ? null : shown === null ? (
          <p role="status">Planning the rename…</p>
        ) : "error" in shown ? (
          <p role="alert">{shown.error}</p>
        ) : (
          <div role="status" class="rename-token__plan">
            <p>
              {plan?.result.oldPath} → {plan?.result.newPath}: {plan ? planSummary(plan.result, plan.changes) : null}
            </p>
            {manual.length > 0 ? (
              <>
                <ul class="rename-token__manual">
                  {manual.map((m) => (
                    <li key={`${m.file}:${m.line}:${m.message}`}>
                      <code>
                        {m.file}:{m.line}
                      </code>{" "}
                      {m.message}
                    </li>
                  ))}
                </ul>
                <label class="rename-token__check">
                  <input type="checkbox" checked={allowManual} onChange={(e) => setAllowManual(e.currentTarget.checked)} />
                  Rename anyway, and finish these by hand
                </label>
              </>
            ) : null}
            {plan && plan.result.stale.length > 0 ? (
              <p>
                The build will no longer write {plan.result.stale.map((s) => <code key={s}>{s} </code>)}; Airframe deletes nothing, so delete it yourself
                after the rename.
              </p>
            ) : null}
            {plan && plan.result.kept.length > 0 ? (
              <p>
                The build will no longer write{" "}
                {plan.result.kept.map((k) => (
                  <span key={k.dir}>
                    <code>{k.dir}</code> (it holds {k.foreign.join(", ")}){" "}
                  </span>
                ))}
                but it holds files Airframe did not write, so check it by hand rather than delete it.
              </p>
            ) : null}
          </div>
        )}
        <div class="rename-token__actions">
          <button type="button" class="button" onClick={close}>
            Cancel
          </button>
          <button type="submit" class="button button--primary" disabled={!ready}>
            Rename
          </button>
        </div>
      </form>
    </dialog>
  );
}
