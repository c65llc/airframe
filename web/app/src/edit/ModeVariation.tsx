// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useEffect, useRef, useState } from "preact/hooks";
import type { ValuesAxis } from "@c65llc/airframe-core";
import { getCore } from "../core.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import { modeKey } from "./form.ts";

/** Choose a supported environment combination without hand-authoring mode syntax. */
export function ModeVariation({ axes, token, add }: { axes: ValuesAxis[]; token: string; add(key: string): void }) {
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
  const record = value?.tokens.find((candidate) => candidate.name === token);
  const effective = record?.values[0];
  const origin = record?.origins?.[0];
  if (axes.length === 0) return null;
  return (
    <fieldset class="edit__group">
      <legend>Platform and environment variation</legend>
      {axes.map((axis) => (
        <label class="field" key={axis.name}>
          <span>Variation {axis.name}</span>
          <select value={choices[axis.name] ?? ""} onChange={(event) => { cancelFocus(); const value = event.currentTarget.value; setChoices((old) => ({ ...old, [axis.name]: value })); }}>
            <option value="">Inherit (any {axis.name})</option>
            {axis.values.filter((value) => axis.explicitBase || value !== (axis.base ?? axis.values[0])).map((value) => <option key={value} value={value}>{value}</option>)}
          </select>
        </label>
      ))}
      <p class="view__note">Saved effective value: {error ?? effective?.error ?? effective?.value ?? "Reading…"}. Preview an edit to inspect its new outputs.</p>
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
            document.getElementById(`field-modes.${key}`)?.focus();
          }
        });
      }}>Edit this variation</button>
    </fieldset>
  );
}
