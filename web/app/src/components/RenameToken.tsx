// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Rename Token dialog (token-rename.ts): a new name, the plan
// `airframe rename` would make for it, and the rename.

import { useEffect, useRef, useState } from "preact/hooks";
import type { RenameResult } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { moveTokenDrafts } from "../drafts.ts";
import { navigate, replaceRoute, route } from "../router.ts";
import { app } from "../store.ts";
import { saveAs } from "../undo-steps.ts";
import { RulingLink } from "./RulingRefs.tsx";
import { changedPlaces, inThisDialog, planSummary, renameChanges, renamedCitations, renamedNotice, renameTarget, rulingCitations, suggestedPath } from "../token-rename.ts";

const message = (err: unknown) => (err instanceof Error && err.message ? err.message : String(err));

/** followRename keeps the address on the token from once it is called to: the page would say there is no such token. */
function followRename(from: string, to: string): void {
  const now = route.value;
  if ((now.name === "tokens" || now.name === "tokenEdit" || now.name === "usages") && now.token === from) replaceRoute({ ...now, token: to });
}

type Preview = { key: string; result: RenameResult; changes: number } | { key: string; error: string };

/** RenameToken is the dialog; name and path are the inspected token's, which says where a renamed one goes. */
export function RenameToken({ name: inspected, path: inspectedPath }: { name: string; path: readonly string[] }) {
  const old = renameTarget.value;
  const dialog = useRef<HTMLDialogElement>(null);
  const [name, setName] = useState("");
  const [typedPath, setPath] = useState<string | null>(null);
  const [allowManual, setAllowManual] = useState(false);
  const [preview, setPreview] = useState<Preview | null>(null);
  const [saving, setSaving] = useState(false);
  const files = app.files.value;
  const citations = old === null ? [] : rulingCitations(files, old);

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (old !== null && !d.open) d.showModal();
    if (old === null && d.open) d.close();
    setName(old ?? "");
    setPath(null);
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
  const path = typedPath ?? (old === inspected ? suggestedPath(inspectedPath, inspected, wanted) : "");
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
    const outcome = await saveAs("Rename Token", () => app.applyEdit(async (f) => {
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
        if (!result) return;
        moveTokenDrafts(result);
        followRename(result.old, result.new);
      },
      revert: () => {
        if (!result) return;
        moveTokenDrafts({ old: result.new, new: result.old, oldPath: result.newPath, newPath: result.oldPath });
        followRename(result.new, result.old);
      },
    }));
    setSaving(false);
    if (outcome === "discarded") return;
    if (error) {
      app.notice.value = `Airframe could not rename ${old} to ${wanted}: ${message(error)}. Fix it, then rename again.`;
      return;
    }
    const done: RenameResult | null = result;
    const notice = done ? renamedNotice(outcome, done, citations) : null;
    if (notice !== null) {
      renamedCitations.value = { notice, rulings: [...new Set(citations.map((c) => c.ruling))] };
      app.notice.value = notice;
    }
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
          Updates every reference in this design system: aliases, <code>airframe.yaml</code>, components, contrast rules and each platform&rsquo;s
          code, then rebuilds the outputs. What Gantry and Starboard record keeps the old name.
        </p>
        <label class="rename-token__field">
          <span>New name</span>
          <input type="text" value={name} spellcheck={false} autocomplete="off" onInput={(e) => setName(e.currentTarget.value)} />
        </label>
        <label class="rename-token__field">
          <span>
            Place in the token file <span class="rename-token__hint">(groups and name, joined by dots)</span>
          </span>
          <input type="text" value={path} spellcheck={false} autocomplete="off" placeholder="Worked out from the name" onInput={(e) => setPath(e.currentTarget.value)} />
        </label>
        {wanted === "" || wanted === old ? null : shown === null ? (
          <p role="status">Planning the rename…</p>
        ) : "error" in shown ? (
          <p role="alert">{inThisDialog(shown.error)}</p>
        ) : (
          <div role="status" class="rename-token__plan">
            <p>
              {plan?.result.oldPath} → {plan?.result.newPath}: {plan ? planSummary(plan.result, plan.changes) : null}
            </p>
            {plan && changedPlaces(plan.result).length > 0 ? (
              <details class="rename-token__places">
                <summary>Where it changes</summary>
                <ul>
                  {changedPlaces(plan.result).map(({ file, lines }) => (
                    <li key={file}>
                      <code>{file}</code> {lines.length === 1 ? "line" : "lines"} {lines.join(", ")}
                    </li>
                  ))}
                </ul>
              </details>
            ) : null}
            {citations.length > 0 ? (
              <div class="rename-token__left">
                <p>Not updated: {citations.length === 1 ? "a Gantry ruling cites" : "Gantry rulings cite"} <code>{old}</code>. Amend {citations.length === 1 ? "it" : "them"} in Gantry after the rename.</p>
                <ul>
                  {citations.map((c) => (
                    <li key={`${c.file}:${c.line}`}>
                      <RulingLink id={c.ruling}><code>{c.ruling}</code></RulingLink> · <code>{c.file}:{c.line}</code>
                    </li>
                  ))}
                </ul>
                <p>Replace <code>@token:{old}</code> with <code>@token:{wanted}</code>, then run <code>gantry lint --strict</code>.</p>
              </div>
            ) : !Object.keys(files).some(file => /(^|\/)gantry\.yaml$/.test(file)) ? (
              <p>Gantry references unchecked. Open the folder containing both projects to check ruling citations.</p>
            ) : null}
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
