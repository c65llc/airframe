// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { useState } from "preact/hooks";
import { getCore } from "../core.ts";
import { EditPage } from "../edit/EditPage.tsx";
import { ModeValues, SelectorMappings } from "../edit/ModeAxisFields.tsx";
import type { Field } from "../edit/form.ts";
import { app, desktop } from "../store.ts";
import { useCoreCall } from "../use-core.ts";

/** Mode definitions use the same project transaction/conflict guard as record edits. */
export function Modes() {
  const files = app.files.value;
  const studio = desktop || app.host.value?.kind === "desktop";
  const { value, error } = useCoreCall(() => getCore().values(files, { contexts: [{}] }), [files]);
  const [selected, select] = useState("");
  const [name, setName] = useState("");
  const axis = value?.axes.find((candidate) => candidate.name === selected);
  const definition = axis?.definition ?? {};
  const field = (key: string, label: string, kind: Field["kind"], initial: unknown, removable = true): Field => ({
    key, label, kind, initial: initial === undefined ? "" : kind === "json" ? JSON.stringify(initial) : String(initial),
    group: "fields", removable,
  });
  const fields: Field[] = [
    field("values", "Values (JSON array or from file)", "json", definition["values"], false),
    field("base", "Base value", "text", definition["base"]),
    field("binding", "Binding (runtime or build)", "text", definition["binding"]),
    field("group", "Group", "text", definition["group"]),
    field("web", "Web selectors and media fallback", "json", definition["web"]),
    ...(!axis?.inheritedFrom || (axis.isOverride && !axis.requiresLocalDefinition)
      ? [field("remove", axis?.inheritedFrom ? "Reset to shared definition" : "Remove this axis", "bool", false)]
      : []),
  ];
  return <main id="main" class="view edit" aria-labelledby="edit-title">
    <h1 id="edit-title">Mode axes</h1>
    <p class="view__note">Prepare shared, platform and environment variations. Invalid or referenced removals are refused before saving.</p>
    {error ? <p role="alert">{error}</p> : null}
    <label class="field"><span>Existing axis</span><select value={axis ? selected : ""} onChange={(event) => select(event.currentTarget.value)}>
      <option value="">Choose an axis</option>
      {value?.axes.map((item) => <option key={item.name} value={item.name}>{item.name}</option>)}
    </select></label>
    <label class="field"><span>New axis name</span><input value={name} onInput={(event) => setName(event.currentTarget.value)} /></label>
    <button class="button" type="button" disabled={!name.trim() || value?.axes.some((item) => item.name === name)} onClick={() => select(name)}>Prepare new axis</button>
    {axis?.inheritedFrom ? <p class="view__note">{axis.requiresLocalDefinition
      ? `Declared locally from ${axis.inheritedFrom}. This file-backed axis requires a local declaration.`
      : axis.isOverride
      ? `Overrides ${axis.inheritedFrom}. Reset restores the shared definition.`
      : `Inherited from ${axis.inheritedFrom}. Changes create a local override.`}</p> : null}
    {selected ? <EditPage key={selected} what={`axis ${selected}`} source="airframe.yaml" fields={fields} studio={studio}
      {...(studio ? {
        sourceLabel: "Raw airframe.yaml",
        renderField: (field: Field, text: string, set: (value: string) => void) =>
          field.key === "values" ? <ModeValues key={field.key} text={text} set={set} />
          : field.key === "web" ? <SelectorMappings key={field.key} text={text} set={set} />
          : field.key === "binding" ? <label key={field.key} class="field">
              <span>Binding</span>
              <select value={text || "runtime"} onChange={(event) => set(event.currentTarget.value)}>
                <option value="runtime">Runtime</option><option value="build">Build</option>
              </select>
            </label>
          : undefined,
      } : {})}
      run={(current, changes) => {
        let updated: Record<string, unknown> = { ...definition };
        for (const [key, value] of Object.entries(changes)) {
          if (key === "remove") continue;
          if (value === null) updated = Object.fromEntries(Object.entries(updated).filter(([name]) => name !== key)); else updated[key] = value;
        }
        return getCore().axisSet(current, { name: selected, value: changes["remove"] === true ? null : updated });
      }} /> : null}
  </main>;
}
