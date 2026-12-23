// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { useState } from "preact/hooks";
import { SectionNav } from "../components/SectionNav.tsx";
import { getCore } from "../core.ts";
import { isUnsaved } from "../drafts.ts";
import { hrefFor } from "../router.ts";
import { AsWritten, EditPage } from "../edit/EditPage.tsx";
import { ModeValues, SelectorMappings, valuesOf, withoutMapping } from "../edit/ModeAxisFields.tsx";
import type { Field } from "../edit/form.ts";
import type { ValuesAxis, ValuesToken } from "@c65llc/airframe-core";
import { app, desktop } from "../store.ts";
import "./inventory.css";
import { useCoreCall } from "../use-core.ts";

/** When a mode of an axis is chosen, in words, by the binding airframe.yaml gives it. */
const BINDINGS = { runtime: "While the app runs", build: "When the app is built" } as const;

/**
 * AxesOverview lists every mode axis with its values, the base one marked,
 * so the page says what the project varies over before anyone picks an axis.
 */
export function AxesOverview({ axes, selected, onEdit }: { axes: readonly ValuesAxis[]; selected: string; onEdit: (name: string) => void }) {
  if (axes.length === 0) {
    return <p class="view__note">This project has no mode axes yet. Name one below, such as appearance or density, to add it.</p>;
  }
  return <div class="inventory__scroll" tabIndex={0} role="group" aria-label="Mode axes"><table class="inventory__table modes__axes">
    <caption class="visually-hidden">Mode axes</caption>
    <thead><tr><th scope="col">Axis</th><th scope="col">Values</th><th scope="col">Chosen</th><th scope="col">Defined in</th><th scope="col"><span class="visually-hidden">Edit</span></th></tr></thead>
    <tbody>
      {axes.map((item) => {
        const base = item.base ?? item.values[0];
        return <tr key={item.name} aria-current={item.name === selected ? "true" : undefined}>
          <th scope="row">{item.name}</th>
          <td>{item.values.map((v, i) => <span key={v}>{i > 0 ? ", " : ""}{v === base ? <strong>{v}<span class="inventory__sub"> (base)</span></strong> : v}</span>)}</td>
          <td>{BINDINGS[item.binding === "build" ? "build" : "runtime"]}</td>
          <td>{item.inheritedFrom ? (item.isOverride ? `This project, over ${item.inheritedFrom}` : item.inheritedFrom) : "This project"}</td>
          <td><button type="button" class="button button--small" aria-label={`Edit ${item.name}`} onClick={() => onEdit(item.name)}>Edit</button></td>
        </tr>;
      })}
    </tbody>
  </table></div>;
}

/** tokensWith is how many tokens have a value of their own for value of axis, which must go before it can. */
export function tokensWith(tokens: readonly Pick<ValuesToken, "set">[], axis: string, value: string): number {
  return tokens.filter(({ set }) => Object.keys(set).some((key) => key.startsWith("modes.") && key.slice("modes.".length).split("+").includes(`${axis}:${value}`))).length;
}

/** BaseValue picks the value every token's own value is for: the first one, unless another is named. */
function BaseValue({ text, set, values }: { text: string; set(value: string): void; values: readonly string[] }) {
  return <div class="field"><label for="field-base">Base value</label>
    <select id="field-base" value={text} aria-describedby="field-base-hint" onChange={(event) => set(event.currentTarget.value)}>
      <option value="">{values[0] === undefined ? "The first value" : `${values[0]} (the first value)`}</option>
      {text !== "" && !values.includes(text) ? <option value={text}>{text} (not one of its values)</option> : null}
      {values.map((name) => <option key={name} value={name}>{name}</option>)}
    </select>
    <small id="field-base-hint" class="field__hint">The mode a token&rsquo;s plain value is for; the others say how it differs.</small>
  </div>;
}

/** StillUsed names the values taken off the list that tokens still use: the edit is refused until those are gone. */
function StillUsed({ axis, kept, tokens }: { axis: ValuesAxis; kept: readonly string[]; tokens: readonly ValuesToken[] }) {
  const used = axis.values.filter((value) => !kept.includes(value)).map((value) => ({ value, count: tokensWith(tokens, axis.name, value) })).filter(({ count }) => count > 0);
  if (used.length === 0) return null;
  return <p class="edit__refused" role="status">
    {used.map(({ value, count }) => `${count} ${count === 1 ? "token still has" : "tokens still have"} a ${value} value.`).join(" ")} Remove those values first, or put {used.map(({ value }) => value).join(" and ")} back.
  </p>;
}

/** Mode definitions use the same project transaction/conflict guard as record edits. */
export function Modes() {
  const files = app.files.value;
  const studio = desktop || app.host.value?.kind === "desktop";
  const { value, error } = useCoreCall(() => getCore().values(files, { contexts: [{}] }), [files]);
  const [selected, select] = useState("");
  const [name, setName] = useState("");
  const axis = value?.axes.find((candidate) => candidate.name === selected);
  const canAdd = name.trim() !== "" && !value?.axes.some((item) => item.name === name);
  const definition = axis?.definition ?? {};
  const field = (key: string, label: string, kind: Field["kind"], initial: unknown, removable = true): Field => ({
    key, label, kind, initial: initial === undefined ? "" : kind === "json" ? JSON.stringify(initial) : String(initial),
    group: "fields", removable,
  });
  const fields: Field[] = [
    field("values", "Values", "json", definition["values"], false),
    field("base", "Base value", "text", definition["base"]),
    field("binding", "When a mode is chosen", "text", definition["binding"]),
    { ...field("group", "Group", "text", definition["group"]), hint: "accent, for an axis of brand colours people choose between; empty for any other" },
    field("web", "How a web page picks a mode", "json", definition["web"]),
    ...(!axis?.inheritedFrom || (axis.isOverride && !axis.requiresLocalDefinition)
      ? [field("remove", axis?.inheritedFrom ? "Reset to shared definition" : "Remove this axis", "bool", false)]
      : []),
  ];
  return <main id="main" class="view edit" aria-labelledby="edit-title">
    <h1 id="edit-title">Mode axes</h1>
    <p class="view__note">An axis is one way a token&rsquo;s value can vary, such as light and dark. Choose <strong>Edit</strong> to change one. One that tokens still use cannot be removed.</p>
    {error ? <p role="alert">{error}</p> : null}
    {value ? <AxesOverview axes={value.axes} selected={axis ? selected : ""} onEdit={select} /> : null}
    {value ? <SectionNav label="Mode axes" back={{ text: "Tokens", href: hrefFor({ name: "tokens" }) }} empty="No axes yet."
      items={value.axes.map((item) => ({ key: item.name, label: item.name, sub: item.values.join(", "), current: item.name === selected, unsaved: isUnsaved(`axis ${item.name}`), onSelect: () => select(item.name) }))} /> : null}
    <form class="modes__new" onSubmit={(event) => { event.preventDefault(); if (canAdd) select(name); }}>
      <label class="field"><span>New axis name</span><input value={name} onInput={(event) => setName(event.currentTarget.value)} /></label>
      <button class="button" type="submit" disabled={!canAdd}>Add axis</button>
    </form>
    {selected ? <h2 class="modes__selected">{axis ? selected : `New axis ${selected}`}</h2> : null}
    {axis?.inheritedFrom ? <p class="view__note">{axis.requiresLocalDefinition
      ? `Declared locally from ${axis.inheritedFrom}. This file-backed axis requires a local declaration.`
      : axis.isOverride
      ? `Overrides ${axis.inheritedFrom}. Reset restores the shared definition.`
      : `Inherited from ${axis.inheritedFrom}. Changes create a local override.`}</p> : null}
    {selected ? <EditPage key={selected} what={`axis ${selected}`} source="airframe.yaml" fields={fields} studio={studio}
      {...(studio ? { sourceLabel: "Raw airframe.yaml" } : {})}
      renderField={ (field, text, set, _disabled, form) =>
          field.key === "values" ? <div key={field.key} class="edit__typed"><ModeValues text={text} set={set} removed={(name) => {
            // A selector or a base that names a value the axis no longer has is refused, so they go with it.
            form.change("web", withoutMapping(form.text("web"), name));
            if (form.text("base") === name) form.change("base", "");
          }} />{axis && value && !text.includes("from ") ? <StillUsed axis={axis} kept={valuesOf(text)} tokens={value.tokens} /> : null}<AsWritten field={field} value={text} set={set} /></div>
          : field.key === "web" ? <div key={field.key} class="edit__typed"><SelectorMappings text={text} set={set} /><AsWritten field={field} value={text} set={set} /></div>
          : field.key === "base" ? <BaseValue key={field.key} text={text} set={set} values={valuesOf(form.text("values")).length > 0 ? valuesOf(form.text("values")) : axis?.values ?? []} />
          : field.key === "binding" ? <label key={field.key} class="field">
              <span>When a mode is chosen</span>
              <select id="field-binding" value={text || "runtime"} onChange={(event) => set(event.currentTarget.value)}>
                <option value="runtime">{BINDINGS.runtime}</option><option value="build">{BINDINGS.build}</option>
              </select>
            </label>
          : undefined}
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
