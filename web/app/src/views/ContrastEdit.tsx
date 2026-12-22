// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useLayoutEffect, useRef, useState } from "preact/hooks";

import type { ContrastRule, ValuesAxis } from "@c65llc/airframe-core";
import { SectionNav } from "../components/SectionNav.tsx";
import { getCore } from "../core.ts";
import { EditPage } from "../edit/EditPage.tsx";
import type { Field } from "../edit/form.ts";
import { isUnsaved } from "../drafts.ts";
import { hrefFor, navigate } from "../router.ts";
import type { Route } from "../router.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";

function fieldsFor(rule: ContrastRule | undefined, axes: ValuesAxis[]): Field[] {
  const source = rule?.set ?? {};
  const field = (key: string, label: string, kind: Field["kind"], value: unknown): Field => ({
    key, label, kind, initial: value === undefined ? "" : kind === "json" ? JSON.stringify(value) : String(value), group: "fields", removable: false,
    ...(rule && key !== "$remove" ? { inactiveWhen: { key: "$remove", value: "true" } } : {}),
  });
  return [
    field("id", "Rule ID", "text", rule?.id ?? ""),
    field("fg", "Foreground", "text", source.fg ?? ""),
    field("bg", "Background", "json", source.bg ?? ""),
    field("min", "Minimum ratio", "json", rule ? source.min : 4.5),
    field("forEach", "Checked contexts", "json", source.forEach ?? (rule ? [] : axes.map(axis => axis.name))),
    ...(rule ? [field("$remove", "Remove this rule", "bool", false)] : []),
  ];
}

function TokenChoice({ id, label, value, tokens, change, disabled = false }: { id: string; label: string; value: string; tokens: string[]; disabled?: boolean; change(value: string): void }) {
  return <div class="field"><label for={id}>{label}</label><select id={id} value={value} disabled={disabled} required onChange={event => change(event.currentTarget.value)}>
    <option value="">Choose a color token</option>
    {value && !tokens.includes(value) ? <option value={value}>{value} (unavailable)</option> : null}
    {tokens.map(token => <option key={token} value={token}>{token}</option>)}
  </select></div>;
}

function Background({ value, set, tokens, disabled }: { value: string; set(value: string): void; tokens: string[]; disabled: boolean }) {
  const group = useRef<HTMLFieldSetElement>(null);
  const pendingFocus = useRef<number | null>(null);
  useLayoutEffect(() => {
    if (pendingFocus.current === null) return;
    // Reordering can disable or remove the active button. Keep the next
    // keyboard action with the affected layer rather than dropping to body.
    group.current?.querySelector<HTMLSelectElement>(`#contrast-background-${pendingFocus.current}`)?.focus();
    pendingFocus.current = null;
  }, [value]);
  const parsed: unknown = JSON.parse(value);
  const layers = typeof parsed === "string" ? [parsed] : Array.isArray(parsed) && parsed.every(item => typeof item === "string") ? parsed as string[] : null;
  if (layers === null) return <p role="alert">The background is not a token or layer list. Reload the rule and check its validation report.</p>;
  const update = (next: string[], focus?: number) => {
    pendingFocus.current = focus ?? null;
    set(JSON.stringify(typeof parsed === "string" && next.length === 1 ? next[0] : next));
  };
  const move = (index: number, destination: number) => {
    const next = [...layers];
    const current = next[index], other = next[destination];
    if (current === undefined || other === undefined) return;
    next[index] = other; next[destination] = current;
    update(next, destination);
  };
  return <fieldset ref={group} class="edit__group" disabled={disabled}><legend>Background layers</legend>
    <p class="field__hint">Bottom first. Each later layer is composited over the preceding layers.</p>
    {layers.map((layer, index) => <fieldset key={index} class="edit__group"><legend>Layer {index + 1}</legend>
      <TokenChoice id={`contrast-background-${index}`} label={`Background layer ${index + 1}`} value={layer} tokens={tokens} change={token => update(layers.map((current, at) => at === index ? token : current))} />
      <div class="inventory__actions">
      <button type="button" class="button button--small" disabled={index === 0} onClick={() => move(index, index - 1)}>Move background layer {index + 1} earlier</button>
      <button type="button" class="button button--small" disabled={index === layers.length - 1} onClick={() => move(index, index + 1)}>Move background layer {index + 1} later</button>
      <button type="button" class="button button--small" disabled={layers.length === 1} onClick={() => update(layers.filter((_, at) => at !== index), Math.min(index, layers.length - 2))}>Remove background layer {index + 1}</button>
      </div>
    </fieldset>)}
    <button type="button" class="button button--small" onClick={() => update([...layers, ""], layers.length)}>Add background layer</button>
  </fieldset>;
}

function Contexts({ value, set, axes, disabled }: { value: string; set(value: string): void; axes: ValuesAxis[]; disabled: boolean }) {
  const parsed: unknown = JSON.parse(value);
  const selected = typeof parsed === "string" ? [parsed] : Array.isArray(parsed) && parsed.every(item => typeof item === "string") ? parsed as string[] : null;
  if (selected === null) return <p role="alert">The checked contexts are not axis names. Reload the rule and check its validation report.</p>;
  const names = [...new Set([...axes.map(axis => axis.name), ...(axes.some(axis => axis.group === "accent") ? ["accentGroup"] : []), ...selected])];
  return <fieldset class="edit__group" disabled={disabled}><legend>Checked contexts</legend>
    <p class="field__hint">Check every combination of these axes. Other axes use their base value.</p>
    {names.map(name => <label key={name} class="radio"><input type="checkbox" checked={selected.includes(name)} onChange={event => {
      const next = event.currentTarget.checked ? [...selected, name] : selected.filter(item => item !== name);
      set(JSON.stringify(typeof parsed === "string" && next.length === 1 ? next[0] : next));
    }} />Check {name}</label>)}
  </fieldset>;
}

function Properties({ rule, axes, tokens, onApplying }: { rule?: ContrastRule | undefined; axes: ValuesAxis[]; tokens: string[]; onApplying(isApplying: boolean): void }) {
  const fields = fieldsFor(rule, axes);
  const defaults = { fg: "", bg: "", min: 4.5, forEach: axes.map(axis => axis.name) };
  return <EditPage what={`contrast rule ${rule?.id ?? "new"}`} source={rule?.file ?? null} fields={fields}
    run={(files, changes) => {
      if (rule && changes.$remove === true) return getCore().contrastRuleSet(files, { id: rule.id, baseVersion: rule.recordVersion, remove: true });
      const set = { ...changes }; delete set.$remove;
      if (!rule) {
        const id = typeof set.id === "string" ? set.id : ""; delete set.id;
        return getCore().contrastRuleSet(files, { id, create: true, set: { ...defaults, ...set } });
      }
      return getCore().contrastRuleSet(files, { id: rule.id, baseVersion: rule.recordVersion, set });
    }}
    onApplying={onApplying}
    onApplied={changes => navigate(changes.$remove === true ? { name: "contrast" } : { name: "contrastEdit", rule: typeof changes.id === "string" ? changes.id : rule?.id ?? "" })}
    renderField={(field, value, set, disabled) => {
      const id = `field-${field.key}`;
      if (field.key === "fg") return <TokenChoice id={id} label="Foreground" value={value} tokens={tokens} change={set} disabled={disabled} />;
      if (field.key === "bg") return <Background value={value} set={set} tokens={tokens} disabled={disabled} />;
      if (field.key === "forEach") return <Contexts value={value} set={set} axes={axes} disabled={disabled} />;
      if (field.key === "$remove") return <label class="radio"><input id={id} type="checkbox" checked={value === "true"} onChange={event => set(String(event.currentTarget.checked))} />Remove this rule</label>;
      return <div class="field"><label for={id}>{field.label}</label>{field.key === "min"
        ? <input id={id} type="number" step="any" value={value} disabled={disabled} required onInput={event => set(event.currentTarget.value)} />
        : <input id={id} type="text" spellcheck={false} value={value} disabled={disabled} required onInput={event => set(event.currentTarget.value)} />}</div>;
    }} />;
}

function InheritedRule({rule}: {rule: ContrastRule}) {
  const list = names;
  return <>
    <p class="view__note">This rule belongs to <code>{rule.file}</code> and is read-only here. Edit its base project, then update the project's pin.</p>
    <dl>
      <dt>Rule ID</dt><dd><code>{rule.id}</code></dd>
      <dt>Foreground</dt><dd><code>{typeof rule.set.fg === "string" ? rule.set.fg : "Unset"}</code></dd>
      <dt>Background layers</dt><dd><ol>{list(rule.set.bg).map((layer, index) => <li key={index}><code>{layer}</code></li>)}</ol></dd>
      <dt>Minimum ratio</dt><dd>{typeof rule.set.min === "number" ? rule.set.min : "Unset"}</dd>
      <dt>Checked contexts</dt><dd>{list(rule.set.forEach).length === 0 ? "Base context" : <ul>{list(rule.set.forEach).map(axis => <li key={axis}><code>{axis}</code></li>)}</ul>}</dd>
    </dl>
  </>;
}

/** names reads a rule field that holds one token name or a list of them. */
function names(value: unknown): string[] {
  return typeof value === "string" ? [value] : Array.isArray(value) && value.every(item => typeof item === "string") ? value as string[] : [];
}

/** Edit policy fields through the same source transaction used by other records. */
export function ContrastEdit({ route }: { route: Route }) {
  const files = app.files.value;
  const name = route.name === "contrastEdit" ? route.rule : undefined;
  const rules = useCoreCall(() => getCore().contrastRules(files), [files]);
  const values = useCoreCall(() => getCore().values(files, { contexts: [{}] }), [files]);
  const currentRule = rules.value?.find(candidate => candidate.id === name);
  const [isApplying, setApplying] = useState(false);
  const held = useRef({ name, rule: currentRule });
  // A host publishes edited files before its write and derivation finish.
  // Keep this transaction's record identity until EditPage can navigate.
  if (held.current.name !== name || !isApplying) held.current = { name, rule: currentRule };
  const rule = isApplying ? held.current.rule : currentRule;
  const error = rules.error ?? values.error;
  return <main id="main" class="view edit" aria-labelledby="contrast-edit-title">
    <h1 id="contrast-edit-title">{name === undefined ? "New contrast rule" : <>Edit contrast rule <code>{name}</code></>}</h1>
    <p class="view__note"><a href={hrefFor({ name: "contrast" })}>Back to Contrast</a></p>
    {rules.value ? <SectionNav label="Contrast rules" back={{ text: "Contrast", href: hrefFor({ name: "contrast" }) }}
      items={[...rules.value].sort((a, b) => a.id.localeCompare(b.id)).map((r) => ({
        key: r.id, label: r.id, sub: `${String(r.set["fg"] ?? "")} on ${names(r.set["bg"]).join(" + ")}`.trim(),
        current: r.id === name, unsaved: isUnsaved(`contrast rule ${r.id}`), href: hrefFor({ name: "contrastEdit", rule: r.id }),
      }))} /> : null}
    {error ? <p class="alert" role="alert">{error} Reload the project and retry.</p>
      : !rules.value || !values.value ? <p class="view__note">Reading…</p>
      : name !== undefined && !rule ? <p class="alert" role="alert">This rule was removed or renamed. Return to Contrast to select the current rule.</p>
      : rule?.inherited ? <InheritedRule rule={rule} />
      : <Properties key={name ?? "new"} onApplying={setApplying} rule={rule} axes={values.value.axes} tokens={values.value.tokens.filter(token => token.type === "color").map(token => token.name)} />}
  </main>;
}
