// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Retire Treatment dialog (treatment-retire.ts): a treatment's id and
// the spellings it goes by, the uses lint will then report, and the entry
// written to retired.yaml.

import { useEffect, useRef, useState } from "preact/hooks";
import type { RetireTreatmentResult } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { app } from "../store.ts";
import {
  ADAPTERS,
  requestFrom,
  retiredNotice,
  retirementChanges,
  retireTreatmentOpen,
  usesSummary,
} from "../treatment-retire.ts";

const message = (err: unknown) =>
  err instanceof Error && err.message ? err.message : String(err);

type Spelling = { adapter: string; pattern: string };
type Preview =
  | { key: string; result: RetireTreatmentResult }
  | { key: string; error: string };

export function RetireTreatment() {
  const isOpen = retireTreatmentOpen.value;
  const dialog = useRef<HTMLDialogElement>(null);
  const [id, setId] = useState("");
  const [spellings, setSpellings] = useState<Spelling[]>([
    { adapter: "css", pattern: "" },
  ]);
  const [ruling, setRuling] = useState("");
  const [marker, setMarker] = useState("");
  const [preview, setPreview] = useState<Preview | null>(null);
  const [saving, setSaving] = useState(false);
  const files = app.files.value;

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (isOpen && !d.open) {
      setId("");
      setSpellings([{ adapter: "css", pattern: "" }]);
      setRuling("");
      setMarker("");
      setPreview(null);
      d.showModal();
    }
    if (!isOpen && d.open) d.close();
  }, [isOpen]);

  const req = requestFrom(id, spellings, ruling, marker);
  const key = JSON.stringify(req);
  const complete = req.id !== "" && req.spellings.length > 0;
  useEffect(() => {
    if (!isOpen || !complete) return;
    let live = true;
    const timer = setTimeout(() => {
      retirementChanges(getCore(), files, req).then(
        ({ result }) => live && setPreview({ key, result }),
        (err: unknown) => live && setPreview({ key, error: message(err) }),
      );
    }, 200);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [isOpen, key, files]);

  const close = () => (retireTreatmentOpen.value = false);
  const setSpelling = (i: number, change: Partial<Spelling>) =>
    setSpellings(spellings.map((s, j) => (j === i ? { ...s, ...change } : s)));

  async function retire(e: Event) {
    e.preventDefault();
    if (!complete || saving) return;
    setSaving(true);
    let result: RetireTreatmentResult | null = null;
    let error: unknown = null;
    const outcome = await app.applyEdit(async (f) => {
      try {
        const planned = await retirementChanges(getCore(), f, req);
        result = planned.result;
        return planned.changes;
      } catch (err) {
        error = err;
        return {};
      }
    });
    setSaving(false);
    if (outcome === "discarded") return;
    if (error) {
      app.notice.value = `Airframe could not retire treatment ${req.id}: ${message(error)}. Fix it, then retire it again.`;
      return;
    }
    const done: RetireTreatmentResult | null = result;
    if (done)
      app.notice.value =
        retiredNotice(outcome, req.id, done) ?? app.notice.value;
    close();
  }

  const shown = complete && preview && preview.key === key ? preview : null;
  const ready = shown !== null && "result" in shown && !saving;
  return (
    <dialog
      ref={dialog}
      class="retire-treatment"
      aria-labelledby="retire-treatment-title"
      onClose={close}
    >
      <form class="retire-treatment__form" onSubmit={retire}>
        <h2 id="retire-treatment-title">Retire Treatment</h2>
        <p class="retire-treatment__note">
          Records a styling idiom the design system no longer allows in{" "}
          <code>retired.yaml</code>; lint then reports each use in consumer code
          (<code>retired-used</code>).
        </p>
        <label class="retire-treatment__field">
          <span>Id</span>
          <input
            type="text"
            value={id}
            spellcheck={false}
            autocomplete="off"
            placeholder="hairline-shadow"
            onInput={(e) => setId(e.currentTarget.value)}
          />
        </label>
        <fieldset class="retire-treatment__spellings">
          <legend>Spellings (RE2 patterns)</legend>
          {spellings.map((s, i) => (
            <div class="retire-treatment__spelling" key={i}>
              <select
                aria-label={`Spelling ${i + 1} adapter`}
                value={s.adapter}
                onChange={(e) =>
                  setSpelling(i, { adapter: e.currentTarget.value })
                }
              >
                {ADAPTERS.map((a) => (
                  <option key={a} value={a}>
                    {a}
                  </option>
                ))}
              </select>
              <input
                type="text"
                aria-label={`Spelling ${i + 1} pattern`}
                value={s.pattern}
                spellcheck={false}
                autocomplete="off"
                onInput={(e) =>
                  setSpelling(i, { pattern: e.currentTarget.value })
                }
              />
              {spellings.length > 1 ? (
                <button
                  type="button"
                  class="button button--small"
                  onClick={() =>
                    setSpellings(spellings.filter((_, j) => j !== i))
                  }
                >
                  Remove<span class="visually-hidden"> spelling {i + 1}</span>
                </button>
              ) : null}
            </div>
          ))}
          <button
            type="button"
            class="button button--small"
            onClick={() =>
              setSpellings([
                ...spellings,
                { adapter: spellings.at(-1)?.adapter ?? "css", pattern: "" },
              ])
            }
          >
            Add Spelling
          </button>
        </fieldset>
        <label class="retire-treatment__field">
          <span>
            Ruling <span class="retire-treatment__hint">(optional)</span>
          </span>
          <input
            type="text"
            value={ruling}
            spellcheck={false}
            autocomplete="off"
            placeholder="@ruling:…"
            onInput={(e) => setRuling(e.currentTarget.value)}
          />
        </label>
        <label class="retire-treatment__field">
          <span>
            Exemption marker{" "}
            <span class="retire-treatment__hint">
              (optional; a use marked &ldquo;marker: reason&rdquo; is allowed)
            </span>
          </span>
          <input
            type="text"
            value={marker}
            spellcheck={false}
            autocomplete="off"
            onInput={(e) => setMarker(e.currentTarget.value)}
          />
        </label>
        {!complete ? null : shown === null ? (
          <p role="status">Checking the consumer code…</p>
        ) : "error" in shown ? (
          <p role="alert">{shown.error}</p>
        ) : (
          <div role="status">
            <p>{usesSummary(shown.result)}</p>
            {shown.result.uses.length > 0 ? (
              <ul class="retire-treatment__uses">
                {shown.result.uses.map((u) => (
                  <li key={`${u.file}:${u.line}:${u.col}`}>
                    <code>
                      {u.file}:{u.line}:{u.col}
                    </code>{" "}
                    <code>{u.raw}</code>
                  </li>
                ))}
              </ul>
            ) : null}
          </div>
        )}
        <div class="retire-treatment__actions">
          <button type="button" class="button" onClick={close}>
            Cancel
          </button>
          <button
            type="submit"
            class="button button--primary"
            disabled={!ready}
          >
            Retire Treatment
          </button>
        </div>
      </form>
    </dialog>
  );
}
