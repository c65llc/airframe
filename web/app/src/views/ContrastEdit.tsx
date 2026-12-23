// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useLayoutEffect, useRef, useState } from "preact/hooks";

import type { ContrastRule, Files, ValuesAxis, ValuesResult } from "@c65llc/airframe-core";
import { SectionNav } from "../components/SectionNav.tsx";
import { getCore } from "../core.ts";
import { EditPage } from "../edit/EditPage.tsx";
import type { FormAccess } from "../edit/EditPage.tsx";
import { contextLabel } from "../edit/form.ts";
import type { Field } from "../edit/form.ts";
import { minText } from "../contrast/matrix.ts";
import { isUnsaved } from "../drafts.ts";
import { hrefFor, navigate } from "../router.ts";
import type { Route } from "../router.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";

/** ruleId is typed text as a rule's ID: lower case words joined by hyphens, as the file writes one. */
export function ruleId(text: string): string {
  return text.toLowerCase().replace(/[^\p{L}\p{N}._]+/gu, "-").replace(/^-+|-+$/g, "");
}

/** namedByPair is the ID a new rule has until it is given one: the foreground on the layer it sits on. */
function namedByPair(fg: string, bg: unknown): string {
  const top = names(bg).filter((layer) => layer !== "").at(-1) ?? "";
  return fg === "" || top === "" ? "" : ruleId(`${fg} on ${top}`);
}

function fieldsFor(rule: ContrastRule | undefined, contexts: string[]): Field[] {
  const source = rule?.set ?? {};
  const field = (key: string, label: string, kind: Field["kind"], value: unknown): Field => ({
    key, label, kind, initial: value === undefined ? "" : kind === "json" ? JSON.stringify(value) : String(value), group: "fields", removable: false,
    ...(rule && key !== "$remove" ? { inactiveWhen: { key: "$remove", value: "true" } } : {}),
  });
  const id = field("id", "Rule ID", "text", rule?.id ?? "");
  return [
    ...(rule ? [id] : []),
    field("fg", "Foreground", "text", source.fg ?? ""),
    field("bg", "Background", "json", source.bg ?? ""),
    field("min", "Minimum ratio", "json", rule ? source.min : 4.5),
    field("forEach", "Checked contexts", "json", source.forEach ?? (rule ? [] : contexts)),
    // A new rule is named by its pair unless it is given a name, so that comes last.
    ...(rule ? [] : [{ ...id, removable: true }]),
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
    {layers.length > 1 ? <p class="field__hint">Bottom first: each later layer is drawn over the ones before it.</p> : <p class="field__hint">Add a layer when the text sits on a translucent colour.</p>}
    {layers.length === 1 ? <TokenChoice id="contrast-background-0" label="Background layer 1" value={layers[0] ?? ""} tokens={tokens} change={token => update([token])} /> : layers.map((layer, index) => <fieldset key={index} class="edit__group"><legend>Layer {index + 1}</legend>
      <TokenChoice id={`contrast-background-${index}`} label={`Background layer ${index + 1}`} value={layer} tokens={tokens} change={token => update(layers.map((current, at) => at === index ? token : current))} />
      <div class="inventory__actions">
      <button type="button" class="button button--small" disabled={index === 0} onClick={() => move(index, index - 1)}>Move background layer {index + 1} earlier</button>
      <button type="button" class="button button--small" disabled={index === layers.length - 1} onClick={() => move(index, index + 1)}>Move background layer {index + 1} later</button>
      <button type="button" class="button button--small" onClick={() => update(layers.filter((_, at) => at !== index), Math.min(index, layers.length - 2))}>Remove background layer {index + 1}</button>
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

/** The most contexts Measured lists one by one. */
const MOST_MEASURED = 8;

/** Measured is what the rule comes to in each context it checks, as the draft would leave it. */
function Measured({ id, files }: { id: string; files: Files | null }) {
  const shown = files ?? app.files.value;
  const { value, error } = useCoreCall(() => getCore().matrix(shown), [shown]);
  const cells = value?.filter((cell) => cell.invariant === id) ?? [];
  // Every combination of several axes makes a long list: the failures always show, passes only while there are few.
  const listed = cells.length <= MOST_MEASURED ? cells : cells.filter((cell) => !cell.pass);
  const more = cells.length - listed.length;
  return <section class="token-contrast" aria-label="Measured contrast">
    <h2 class="token-contrast__title">Contrast</h2>
    {error ? <p class="view__note">Contrast could not be measured: {error}</p>
      : cells.length === 0 ? <p class="view__note" role="status">Choose both colours to measure them.</p>
      : <div role="status">
        {more > 0 ? <p class="view__note">{listed.length === 0 ? `All ${more} contexts pass.` : `${listed.length} of ${cells.length} contexts fail.`}</p> : null}
        <ul class="rule-cells">
          {listed.map((cell) => <li key={cell.context}>
            <span>{cell.context ? contextLabel(cell.context) : "Everywhere"}</span>
            <strong><span aria-hidden="true">{cell.pass ? "✓" : "✗"}</span> {cell.problem ?? cell.ratioText}</strong>
            <span>{cell.pass ? "passes" : "fails"}, needs {minText(cell.min)}</span>
          </li>)}
        </ul>
      </div>}
  </section>;
}

function Properties({ rule, axes, contexts, tokens, onApplying }: { rule?: ContrastRule | undefined; axes: ValuesAxis[]; /** The axes some colour differs over, which a new rule checks. */ contexts: string[]; tokens: string[]; onApplying(isApplying: boolean): void }) {
  const fields = fieldsFor(rule, contexts);
  const defaults = { fg: "", bg: "", min: 4.5, forEach: contexts };
  const [proposed, setProposed] = useState<Files | null>(null);
  /** idOf is the ID the changes give the rule: the one typed, or a new one's by its pair. */
  const idOf = (changes: Record<string, unknown>): string => {
    const typed = typeof changes["id"] === "string" ? changes["id"] : undefined;
    if (rule) return typed ?? rule.id;
    return (typed === undefined ? "" : ruleId(typed)) || namedByPair(typeof changes["fg"] === "string" ? changes["fg"] : "", changes["bg"]);
  };
  const [measuredId, setMeasuredId] = useState(rule?.id ?? "");
  /** savedAs is what a new rule's ID field says under it. */
  const savedAs = (typed: string, form: FormAccess): string => {
    const id = ruleId(typed) || namedByPair(form.text("fg"), JSON.parse(form.text("bg")));
    return id === "" ? "Named by its pair if you leave this empty." : `Saved as ${id}.`;
  };
  return <EditPage onProposed={setProposed} below={{ fields: <Measured id={proposed === null ? rule?.id ?? "" : measuredId} files={proposed} /> }} what={`contrast rule ${rule?.id ?? "new"}`} source={rule?.file ?? null} fields={fields}
    run={(files, changes) => {
      setMeasuredId(idOf(changes));
      if (rule && changes.$remove === true) return getCore().contrastRuleSet(files, { id: rule.id, baseVersion: rule.recordVersion, remove: true });
      const set = { ...changes }; delete set.$remove;
      if (!rule) {
        const id = idOf(changes); delete set.id;
        return getCore().contrastRuleSet(files, { id, create: true, set: { ...defaults, ...set } });
      }
      return getCore().contrastRuleSet(files, { id: rule.id, baseVersion: rule.recordVersion, set });
    }}
    onApplying={onApplying}
    onApplied={changes => {
      const id = idOf(changes);
      navigate(changes.$remove === true ? { name: "contrast" } : { name: "contrastEdit", rule: id });
      return changes.$remove === true ? undefined : `contrast rule ${id}`;
    }}
    renderField={(field, value, set, disabled, form) => {
      const id = `field-${field.key}`;
      if (field.key === "fg") return <TokenChoice id={id} label="Foreground" value={value} tokens={tokens} change={set} disabled={disabled} />;
      if (field.key === "bg") return <Background value={value} set={set} tokens={tokens} disabled={disabled} />;
      if (field.key === "forEach") return <Contexts value={value} set={set} axes={axes} disabled={disabled} />;
      if (field.key === "$remove") return <label class="radio"><input id={id} type="checkbox" checked={value === "true"} onChange={event => set(String(event.currentTarget.checked))} />Remove this rule</label>;
      return <div class="field"><label for={id}>{field.label}</label>{field.key === "min"
        ? <input id={id} type="number" step="any" value={value} disabled={disabled} required onInput={event => set(event.currentTarget.value)} />
        : <>
          <input id={id} type="text" spellcheck={false} value={value} disabled={disabled} required={rule !== undefined} aria-describedby={rule ? undefined : `${id}-hint`} onInput={event => set(event.currentTarget.value)} />
          {rule ? null : <small id={`${id}-hint`} class="field__hint">{savedAs(value, form)}</small>}
        </>}</div>;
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

/** contextsOf is the axes some colour differs over: checking another only repeats the same ratios. */
function contextsOf({ axes, tokens }: Pick<ValuesResult, "axes" | "tokens">): string[] {
  const varied = new Set(tokens.filter((token) => token.type === "color").flatMap((token) => token.varies));
  return axes.map((axis) => axis.name).filter((name) => varied.has(name));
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
      items={rules.value.map((r) => ({
        key: r.id, label: r.id, sub: `${String(r.set["fg"] ?? "")} on ${names(r.set["bg"]).join(" + ")}`.trim(),
        current: r.id === name, unsaved: isUnsaved(`contrast rule ${r.id}`), href: hrefFor({ name: "contrastEdit", rule: r.id }),
      }))} /> : null}
    {error ? <p class="alert" role="alert">{error} Reload the project and retry.</p>
      : !rules.value || !values.value ? <p class="view__note">Reading…</p>
      : name !== undefined && !rule ? <p class="alert" role="alert">This rule was removed or renamed. Return to Contrast to select the current rule.</p>
      : rule?.inherited ? <InheritedRule rule={rule} />
      : <Properties key={name ?? "new"} onApplying={setApplying} rule={rule} axes={values.value.axes} contexts={contextsOf(values.value)} tokens={values.value.tokens.filter(token => token.type === "color").map(token => token.name)} />}
  </main>;
}
