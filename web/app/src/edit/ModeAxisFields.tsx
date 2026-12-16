// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useState } from "preact/hooks";

interface FieldProps {
  text: string;
  set(value: string): void;
}

const record = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null && !Array.isArray(value);

function decode(text: string): unknown {
  if (text === "") return undefined;
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return undefined;
  }
}

/** Mode values are either a named list or the path to a token file. */
export function ModeValues({ text, set }: FieldProps) {
  const initial = decode(text);
  const from = typeof initial === "string" && initial.startsWith("from ");
  const [entry, setEntry] = useState("");
  const names = Array.isArray(initial) ? initial.filter((name): name is string => typeof name === "string") : [];
  const add = () => {
    const name = entry.trim();
    if (!name || names.includes(name)) return;
    set(JSON.stringify([...names, name]));
    setEntry("");
  };
  return <fieldset class="edit__group">
    <legend>Values</legend>
    <label class="field"><span>Values source</span>
      <select value={from ? "file" : "list"} onChange={(event) => set(event.currentTarget.value === "file" ? '"from "' : "[]")}>
        <option value="list">Named values</option><option value="file">From a token file</option>
      </select>
    </label>
    {from ? <label class="field"><span>Token file path</span>
      <input value={initial.slice(5)} onInput={(event) => set(JSON.stringify(`from ${event.currentTarget.value}`))} />
    </label> : <>
      {names.length > 0 && <div class="mode-axis__chips" role="group" aria-label="Mode values">
        {names.map((name) => <button key={name} type="button" class="button button--small" aria-label={`Remove ${name}`}
          onClick={() => set(JSON.stringify(names.filter((item) => item !== name)))}>{name} <span aria-hidden="true">×</span></button>)}
      </div>}
      <label class="field"><span>New value</span>
        <input value={entry} onInput={(event) => setEntry(event.currentTarget.value)} onKeyDown={(event) => {
          if (event.key === "Enter") { event.preventDefault(); add(); }
        }} />
      </label>
      <button type="button" class="button button--small" disabled={!entry.trim() || names.includes(entry.trim())} onClick={add}>Add value</button>
    </>}
  </fieldset>;
}

/** Edit CSS selector mappings and fallbacks without serializing JSON by hand. */
export function SelectorMappings({ text, set }: FieldProps) {
  const parsed = decode(text);
  const web = record(parsed) ? parsed : {};
  const also = record(web["also"]) ? web["also"] : {};
  const [kind, setKind] = useState<"selector" | "fallback">("selector");
  const [entry, setEntry] = useState("");
  const write = (next: Record<string, unknown>) => set(Object.keys(next).length ? JSON.stringify(next) : "");
  const selectors = Object.entries(web).filter(([key]) => key !== "attr" && key !== "also");
  const add = () => {
    const key = entry.trim();
    if (!key || key === "attr" || key === "also" || (kind === "selector" ? key in web : key in also)) return;
    write(kind === "selector" ? { ...web, [key]: "" } : { ...web, also: { ...also, [key]: "" } });
    setEntry("");
  };
  const remove = (key: string, type: "selector" | "fallback") => {
    const entries = Object.entries(type === "fallback" ? also : web);
    const next = Object.fromEntries(entries.filter(([candidate]) => candidate !== key));
    if (type === "selector") write(next);
    else if (Object.keys(next).length) write({ ...web, also: next });
    else {
      const without = { ...web };
      delete without["also"];
      write(without);
    }
  };
  return <fieldset class="edit__group">
    <legend>Web selectors and media fallback</legend>
    <label class="field"><span>Data attribute</span>
      <input value={typeof web["attr"] === "string" ? web["attr"] : ""}
        onInput={(event) => {
          const next = { ...web };
          if (event.currentTarget.value) next["attr"] = event.currentTarget.value;
          else delete next["attr"];
          write(next);
        }} />
    </label>
    {selectors.map(([key, val]) => <div key={key} class="mode-axis__mapping">
      <label class="field"><span>{key} selectors</span>
        <textarea rows={Array.isArray(val) ? val.length || 1 : 1} value={Array.isArray(val) ? val.join("\n") : String(val)}
          onInput={(event) => {
            const lines = event.currentTarget.value.split("\n");
            write({ ...web, [key]: lines.length > 1 ? lines : lines[0] ?? "" });
          }} />
      </label>
      <button type="button" class="button button--small" onClick={() => remove(key, "selector")}>Remove {key} selector</button>
    </div>)}
    {Object.entries(also).map(([key, val]) => <div key={key} class="mode-axis__mapping">
      <label class="field"><span>{key} media fallback</span>
        <input value={String(val)} onInput={(event) => write({ ...web, also: { ...also, [key]: event.currentTarget.value } })} />
      </label>
      <button type="button" class="button button--small" onClick={() => remove(key, "fallback")}>Remove {key} fallback</button>
    </div>)}
    <div class="mode-axis__mapping">
      <label class="field"><span>Mapping type</span><select value={kind}
        onChange={(event) => setKind(event.currentTarget.value === "fallback" ? "fallback" : "selector")}>
        <option value="selector">Selector</option><option value="fallback">Media fallback</option>
      </select></label>
      <label class="field"><span>Mode to map</span><input value={entry} onInput={(event) => setEntry(event.currentTarget.value)} /></label>
      <button type="button" class="button button--small" disabled={!entry.trim()} onClick={add}>Add mapping</button>
    </div>
  </fieldset>;
}
