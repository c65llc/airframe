// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useEffect, useRef, useState } from "preact/hooks";
import type { Files, ValuesAxis } from "@c65llc/airframe-core";
import { getCore } from "../core.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import { modeKey } from "./form.ts";

/** The first control of the variation key's field: its fold is opened on the way, and the text of the file is the last resort. */
function firstControl(key: string): HTMLElement | null {
  const raw = document.getElementById(`field-modes.${key}`);
  const group = document.getElementById(`field-modes.${key}-group`);
  const control = [...(group?.querySelectorAll<HTMLElement>("select, input, button") ?? [])].find((each) => each.closest(".edit__raw") === null);
  for (let fold = group?.closest("details"); fold; fold = fold.parentElement?.closest("details")) fold.open = true;
  return control ?? raw;
}

/** Choose a supported environment combination without hand-authoring mode syntax. */
export function ModeVariation({ axes, token, proposed = null, add }: { axes: ValuesAxis[]; token: string; /** The files as the draft would leave them. */ proposed?: Files | null; add(key: string): void }) {
  const [choices, setChoices] = useState<Record<string, string>>({});
  const pendingFocus = useRef<number | null>(null);
  const cancelFocus = () => {
    if (pendingFocus.current !== null) cancelAnimationFrame(pendingFocus.current);
    pendingFocus.current = null;
  };
  useEffect(() => () => {
    if (pendingFocus.current !== null) cancelAnimationFrame(pendingFocus.current);
  }, []);
  const key = modeKey(axes, choices);
  const context = Object.fromEntries(Object.entries(choices).filter(([, value]) => value !== ""));
  const files = app.files.value;
  const { value, error } = useCoreCall(() => getCore().values(files, { contexts: [context], origins: true }), [files, token, key]);
  const drafted = useCoreCall(async () => proposed === null ? null : getCore().values(proposed, { contexts: [context] }), [proposed, token, key]);
  const next = drafted.value?.tokens.find((candidate) => candidate.name === token)?.values[0]?.value;
  const record = value?.tokens.find((candidate) => candidate.name === token);
  const effective = record?.values[0];
  const origin = record?.origins?.[0];
  if (axes.length === 0) return null;
  return (
    <fieldset class="edit__group">
      <legend>A combination of modes</legend>
      {axes.map((axis) => (
        <label class="field" key={axis.name}>
          <span>Variation {axis.name}</span>
          <select value={choices[axis.name] ?? ""} onChange={(event) => { cancelFocus(); const value = event.currentTarget.value; setChoices((old) => ({ ...old, [axis.name]: value })); }}>
            <option value="">Inherit (any {axis.name})</option>
            {axis.values.filter((value) => axis.explicitBase || value !== (axis.base ?? axis.values[0])).map((value) => <option key={value} value={value}>{value}</option>)}
          </select>
        </label>
      ))}
      <p class="view__note">Its value there: {error ?? effective?.error ?? effective?.value ?? "Reading…"}{next !== undefined && next !== effective?.value ? <>, and <strong>{next}</strong> with your changes</> : null}.</p>
      {origin?.file && (
        <p class="view__note">
          {origin.mode && origin.mode === key ? "Own override" : "Inherited value"} from {origin.mode || "the shared value"}
          {" in "}{origin.file}:{origin.line}.
        </p>
      )}
      <button type="button" class="button button--small" disabled={key === null} onClick={() => {
        if (key === null) return;
        const focused = document.activeElement;
        cancelFocus();
        add(key);
        pendingFocus.current = requestAnimationFrame(() => {
          pendingFocus.current = null;
          // A newer field/project selection owns focus once the author moves on.
          if (document.activeElement === focused && app.files.value === files) {
            firstControl(key)?.focus();
          }
        });
      }}>Edit this variation</button>
    </fieldset>
  );
}
