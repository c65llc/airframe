// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { ColorInput, ContrastCell, EditResult, Files, ShownToken, ShownValue, ValuesToken } from "@c65llc/airframe-core";
import { useEffect, useRef, useState } from "preact/hooks";

import { getCore } from "../core.ts";
import { colourDraftKey, draftOf, keepDraft } from "../drafts.ts";
import { app } from "../store.ts";
import { saveAs } from "../undo-steps.ts";
import { ColorPicker } from "./ColorPicker.tsx";
import { Preview } from "./EditPage.tsx";

interface StagedColour {
  value: ColorInput;
  mode: string;
  current: ShownValue | undefined;
  check?: ContrastCell;
}

interface Draft extends StagedColour {
  target: string;
  files: Files;
}

/** What is kept of a colour being adjusted while the reader looks at another token or view. */
interface Kept {
  colour: StagedColour;
  /** The token to change, once chosen. */
  target?: string;
}

interface Props {
  token: ValuesToken;
  shown: ShownToken;
  contrast?: ContrastCell | undefined;
  onDraftFiles(files: Files | null): void;
}

const errorMessage = (error: unknown) => error instanceof Error ? error.message : String(error);
const modeField = (mode: string) => mode === "default" ? "$value" : `modes.${mode}`;

function runDraft(draft: Draft, files: Files): Promise<EditResult> {
  return getCore().tokenSet(files, { name: draft.target, set: { [modeField(draft.mode)]: draft.value } });
}

/** Colour and alias edits use the core's preview to update the grid before any disk write. */
export function TokenColourDraft({ token, shown, contrast, onDraftFiles }: Props) {
  const files = app.files.value;
  const keptKey = colourDraftKey(token.name);
  // Read once: what was being adjusted when this inspector was last left.
  const [kept] = useState(() => draftOf<Kept>(keptKey));
  const [mode, setMode] = useState(kept?.colour.mode ?? "default");
  const [appliedCheck, setAppliedCheck] = useState<ContrastCell | null>(kept?.colour.check ?? null);
  const [staged, setStaged] = useState<StagedColour | null>(kept && kept.target === undefined ? kept.colour : null);
  const [draft, setDraft] = useState<Draft | null>(kept?.target === undefined ? null : { ...kept.colour, target: kept.target, files });
  const [preview, setPreview] = useState<EditResult | null>(null);
  const [notice, setNotice] = useState("");
  const [prepared, setPrepared] = useState(false);
  const [saving, setSaving] = useState(false);
  const [pickerStart, setPickerStart] = useState<ColorInput | null>(kept?.colour.value ?? null);
  const [resetPicker, setResetPicker] = useState(0);
  const dialog = useRef<HTMLDialogElement>(null);
  const alive = useRef(true);
  const savingNow = useRef(false);
  const revision = useRef(0);
  const previewFor = useRef<Draft | null>(null);
  const current = shown.values.find((candidate) => candidate.key === mode) ?? shown.values[0];
  const stagedRepair = staged?.check?.repair;
  const aliasTarget = stagedRepair
    ? stagedRepair.target
    : staged?.current?.value.startsWith("var(") ? staged.current.chain.at(-1) : undefined;
  const aliasChain = appliedCheck?.repair?.aliasChain ?? current?.chain ?? [];
  const repair = contrast?.repair;

  useEffect(() => () => { alive.current = false; onDraftFiles(null); }, [onDraftFiles]);
  useEffect(() => {
    if (!draft) return;
    let active = true;
    const generation = revision.current;
    const current = () => active && revision.current === generation;
    const pending = setTimeout(() => {
      void runDraft(draft, draft.files).then(async (result) => {
        if (!current()) return;
        setPreview(result);
        previewFor.current = draft;
        const proposed = { ...draft.files, ...result.files, ...result.generated };
        if (!result.refused && draft.check) {
          const cells = await getCore().matrix(proposed);
          if (!current()) return;
          const check = draft.check;
          if (!cells.some((cell) => cell.invariant === check.invariant && cell.context === check.context && cell.pass)) {
            setNotice("This draft does not reach the target with the selected alias choice. Review the diff or adjust the colour.");
            return;
          }
        }
        if (result.refused) setNotice(result.refused);
        else {
          onDraftFiles(proposed);
          setPrepared(true);
        }
      }).catch((error: unknown) => {
        if (current()) setNotice(`Could not prepare the colour change. ${errorMessage(error)}. Adjust the colour and try again.`);
      });
    }, 140);
    return () => { active = false; clearTimeout(pending); };
  }, [draft, onDraftFiles]);

  function resetDraft() {
    revision.current++;
    keepDraft(keptKey, undefined);
    setDraft(null);
    setPreview(null);
    setPrepared(false);
    setNotice("");
    onDraftFiles(null);
  }

  function queue(colour: StagedColour, target: string) {
    revision.current++;
    setStaged(null);
    keepDraft(keptKey, { colour, target } satisfies Kept);
    setDraft({ ...colour, target, files });
  }

  function propose(colour: StagedColour) {
    resetDraft();
    if ((colour.check?.repair?.aliasChain.length ?? colour.current?.chain.length ?? 0) > 1) {
      keepDraft(keptKey, { colour } satisfies Kept);
      setStaged(colour);
    }
    else queue(colour, token.name);
  }

  async function save() {
    if (!draft || !preview || previewFor.current !== draft || !prepared || savingNow.current) return;
    const paths = Object.keys(preview.files);
    if (paths.length === 0) return;
    savingNow.current = true;
    setSaving(true);
    const host = app.host.value;
    const kept = draftOf<Kept>(keptKey);
    const base = Object.fromEntries(paths.map((path) => [path, draft.files[path] ?? null]));
    const landed = (said: string) => {
      // What was saved is a draft no longer, even once the reader has gone to another token.
      if (app.host.value === host && draftOf<Kept>(keptKey) === kept) keepDraft(keptKey, undefined);
      if (!alive.current) return;
      resetDraft();
      setAppliedCheck(null);
      setPickerStart(null);
      setNotice(said);
    };
    const saved = "Saved. Build outputs were updated with the source.";
    try {
      const outcome = await saveAs("Change Colour", () => app.applyRecordEdit(base, async (current) => {
        const result = await runDraft(draft, current);
        if (result.refused) throw new Error(result.refused);
        if (draft.check) {
          const { invariant, context } = draft.check;
          const cells = await getCore().matrix({ ...current, ...result.files, ...result.generated });
          if (!cells.some((cell) => cell.invariant === invariant && cell.context === context && cell.pass)) {
            throw new Error("The project changed and this colour no longer passes the contrast check");
          }
        }
        return { ...result.files, ...result.generated };
      }, () => {
        // Save again landed it. A colour picked since is a draft of its own.
        if (draftOf<Kept>(keptKey) === kept) landed(saved);
      }));
      if (outcome === "saved" || outcome === "pending") landed(outcome === "saved" ? saved : "Kept for download, with the build outputs it changes.");
      else if (alive.current) {
        onDraftFiles(null);
        setPrepared(false);
        setNotice("The colour change could not be saved. Check the project notice and prepare the edit again.");
      }
    } catch (error: unknown) {
      if (alive.current) setNotice(`Could not save the colour. ${errorMessage(error)}. Review and try again.`);
    } finally {
      savingNow.current = false;
      if (alive.current) setSaving(false);
    }
  }

  useEffect(() => {
    if (!prepared) return;
    const listen = (event: KeyboardEvent) => {
      if (event.defaultPrevented || !(event.metaKey || event.ctrlKey) || event.key.toLowerCase() !== "s") return;
      event.preventDefault();
      void save();
    };
    window.addEventListener("keydown", listen);
    return () => window.removeEventListener("keydown", listen);
  });

  function applyRepair() {
    if (!repair || !contrast) return;
    const nextMode = repair.modeKey || "default";
    const value: ColorInput = {
      colorSpace: "oklch",
      components: [repair.lightness, repair.chroma, repair.hue],
      alpha: repair.alpha,
    };
    const authored = shown.values.find((candidate) => candidate.key === nextMode)
      ?? shown.values.find((candidate) => candidate.key === "default");
    setMode(nextMode);
    setAppliedCheck(contrast);
    setPickerStart(value);
    propose({ mode: nextMode, value, current: authored, check: contrast });
  }

  const availableModes = [...new Set([...shown.values.map((value) => value.key), mode])];
  const hasChanges = Boolean(preview && Object.keys(preview.files).length);
  return <section class="token-colour-draft" aria-label="Colour properties">
    {availableModes.length > 1 && <label class="field">
      <span>Colour context</span>
      <select value={mode} disabled={saving} onChange={(event) => {
        resetDraft();
        setStaged(null);
        setAppliedCheck(null);
        setPickerStart(null);
        setMode(event.currentTarget.value);
      }}>{availableModes.map((key) => <option key={key}>{key}</option>)}</select>
    </label>}
    {aliasChain.length > 1 && <>
      <h3>Alias chain</h3>
      <p class="token-colour-draft__chain">
        {aliasChain.map((name, index) => <span key={name}>{index > 0 && " → "}<code>{name}</code></span>)}
      </p>
    </>}
    <fieldset disabled={saving} class="token-colour-draft__picker">
      <legend class="visually-hidden">Adjust colour</legend>
      <ColorPicker key={`${mode}:${resetPicker}:${JSON.stringify(pickerStart ?? current?.resolved)}`}
        id="docked-token-colour" text={pickerStart ? JSON.stringify(pickerStart) : ""}
        resolved={current?.resolved ?? current?.value} files={files}
        onDraft={(value) => propose({ mode, value, current, ...(appliedCheck ? { check: appliedCheck } : {}) })} />
    </fieldset>
    {repair && contrast && <section class="token-colour-draft__repair" aria-label="Live contrast repair">
      <h3>Live contrast repair</h3>
      <p>{contrast.fg} on {contrast.bg} · {contrast.ratioText} → {repair.ratioText} at {(repair.lightness * 100).toFixed(1)}% lightness</p>
      <button type="button" class="button button--primary" aria-keyshortcuts="Shift+F" disabled={saving} onClick={applyRepair}>Apply Suggested Fix</button>
    </section>}
    {staged && <div class="token-colour-draft__choices" role="group" aria-label="Alias edit choices">
      <p>Choose which token to change. Updating the target can affect every alias that reads it.</p>
      {aliasTarget && aliasTarget !== token.name && <button type="button" class="button"
        onClick={() => queue(staged, aliasTarget)}>Update target {aliasTarget}</button>}
      <button type="button" class="button" onClick={() => queue(staged, token.name)}>Detach alias to literal</button>
      <button type="button" class="button" onClick={() => { keepDraft(keptKey, undefined); setStaged(null); setAppliedCheck(null); setPickerStart(null); setResetPicker((version) => version + 1); }}>Cancel</button>
    </div>}
    {notice && <p role="status">{notice}</p>}
    {(draft || staged) && <div class="token-colour-draft__commit">
      <span>1 pending change</span>
      <button type="button" class="button button--small" disabled={!preview} onClick={() => dialog.current?.showModal()}>Preview Diff</button>
      <button type="button" class="button button--small button--primary" disabled={!prepared || !hasChanges || saving} onClick={() => void save()}>Save</button>
    </div>}
    <dialog ref={dialog} class="token-colour-draft__dialog" aria-label="Colour change preview"
      onKeyDown={(event) => event.stopPropagation()}>
      <form method="dialog"><button type="submit" class="button">Close Preview</button></form>
      {preview && <Preview result={preview} />}
    </dialog>
  </section>;
}
