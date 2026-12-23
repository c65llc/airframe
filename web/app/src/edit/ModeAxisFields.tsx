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

/** valuesOf is the names a Values field's text lists, none when they come from a file. */
export function valuesOf(text: string): string[] {
  const value = decode(text);
  return Array.isArray(value) ? value.filter((name): name is string => typeof name === "string") : [];
}

/** withoutMapping is a web mapping's text once name is no value of its axis: its selector and media fallback go with it, as either alone would be refused. */
export function withoutMapping(text: string, name: string): string {
  const web = decode(text);
  if (!record(web)) return text;
  const without = (of: Record<string, unknown>) => Object.fromEntries(Object.entries(of).filter(([key]) => key !== name));
  const { also, ...rest } = web;
  const fallbacks = record(also) ? without(also) : {};
  const next = { ...without(rest), ...(Object.keys(fallbacks).length > 0 ? { also: fallbacks } : {}) };
  return Object.keys(next).length > 0 ? JSON.stringify(next) : "";
}

/** Mode values are either a named list or the path to a token file. */
export function ModeValues({ text, set, removed }: FieldProps & { /** Told which value was taken off the list, for what else names it. */ removed?(name: string): void }) {
  const initial = decode(text);
  const from = typeof initial === "string" && initial.startsWith("from ");
  const [entry, setEntry] = useState("");
  const names = valuesOf(text);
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
      {names.length > 0 && <ul class="mode-axis__chips" aria-label="Mode values">
        {names.map((name) => <li key={name} class="mode-axis__chip">{name}
          <button type="button" class="button button--small" aria-label={`Remove ${name}`} title={`Remove ${name}`} onClick={() => {
            set(JSON.stringify(names.filter((item) => item !== name)));
            removed?.(name);
          }}><span aria-hidden="true">×</span></button></li>)}
      </ul>}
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
    <legend>How a web page picks a mode</legend>
    <label class="field"><span>Data attribute</span>
      <input value={typeof web["attr"] === "string" ? web["attr"] : ""}
        onInput={(event) => {
          const next = { ...web };
          if (event.currentTarget.value) next["attr"] = event.currentTarget.value;
          else delete next["attr"];
          write(next);
        }} />
    </label>
    {selectors.map(([key, val]) => {
      const lines = Array.isArray(val) ? val.map(String) : [String(val)];
      const writeLines = (next: string[]) => next.length === 0 ? remove(key, "selector") : write({ ...web, [key]: next.length > 1 ? next : next[0] ?? "" });
      return <div key={key} class="mode-axis__selectors" role="group" aria-label={`${key} selectors`}>
        <span class="mode-axis__title">{key}: any of these CSS selectors</span>
        {lines.map((line, i) => <div key={i} class="mode-axis__mapping">
          <input aria-label={`${key} selector ${i + 1}`} spellcheck={false} value={line} onInput={(event) => writeLines(lines.map((other, at) => at === i ? event.currentTarget.value : other))} />
          <button type="button" class="button button--small" aria-label={lines.length === 1 ? `Remove ${key} selector` : `Remove ${key} selector ${i + 1}`} onClick={() => writeLines(lines.filter((_, at) => at !== i))}>Remove</button>
        </div>)}
        <button type="button" class="button button--small" aria-label={`Add a selector for ${key}`} onClick={() => writeLines([...lines, ""])}>Add a selector</button>
      </div>;
    })}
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
