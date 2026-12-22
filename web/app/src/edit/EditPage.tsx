// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// One record's edit page, shared by the token and component editors: a
// form of the record's fields, Preview (the core's tokenSet or
// componentSet: the unified diff of every file it would write, and how
// lint's findings would change, or why it is refused), and Save, which
// says beforehand how many lint errors the edit would add.
//
// What is typed is kept as a draft (drafts.ts) until it is saved or
// discarded, so looking at another view does not lose it, and a saved edit
// can be undone.
//
// Save writes nothing if the record's source changed since the preview
// read it (state.applyRecordEdit: "changed on disk; reload"); otherwise it
// runs the edit again on the files as they are and writes the sources and
// the outputs through the host. A view-only host keeps them for download.
// Every string from the project is rendered as text.

import type { ComponentChildren } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Diagnostic, EditResult, Files } from "@c65llc/airframe-core";

import { SourceEditor } from "../components/SourceEditor.tsx";
import { app } from "../store.ts";
import { ComponentVariants } from "./ComponentVariants.tsx";
import { ComponentEvents } from "./ComponentEvents.tsx";
import { ComponentStates } from "./ComponentStates.tsx";
import { ComponentProperties } from "./ComponentProperties.tsx";
import { ComponentDefaults } from "./ComponentDefaults.tsx";
import { ColorPicker } from "./ColorPicker.tsx";
import { decode, aliasOf } from "./dtcg.ts";
import { draftOf, editDraftKey, keepDraft } from "../drafts.ts";
import { changedSet, diffLines, formatLabel, hasOwnControls, inheritedFrom, showsKey } from "./form.ts";
import type { Field, FieldGroup } from "./form.ts";
import { undo } from "../undo.ts";
import { isReadable, ValueEditor } from "./ValueEditor.tsx";
import "../views/lint-panel.css";
import "./edit.css";

interface Props {
  /** What is edited, such as "token surface". */
  what: string;
  fields: Field[];
  /** The record's source file, shown read-only. */
  source: string | null;
  visibleFields?: string[] | undefined;
  renderField?(field: Field, value: string, set: (value: string) => void, disabled: boolean): ComponentChildren;
  sourceLabel?: string;
  studio?: boolean;
  /** The level of a value's headings, under the page's own; h3 where the form has a section heading over it. */
  headings?: HeadingLevel;
  /** Keep a record editor owned while its host transaction is in flight. */
  onApplying?: ((isApplying: boolean) => void) | undefined;
  /** Applied current fields, for identity/create navigation; never a stale completion. */
  onApplied?: ((set: Record<string, unknown>) => void) | undefined;
  /** What goes under a group's fields, such as a colour's contrast. */
  below?: Partial<Record<FieldGroup, ComponentChildren>> | undefined;
  /** The project's files as the draft would leave them, or null while there is none that can be saved. */
  onProposed?: ((files: Files | null) => void) | undefined;
  /** The core's edit of files with set, computed and not written. */
  run(files: Files, set: Record<string, unknown>): Promise<EditResult>;
}

/** errorsText counts the lint errors an edit would add, as "2 contrast errors" when that is all they are. */
export function errorsText(errors: readonly Pick<Diagnostic, "rule">[]): string {
  const kind = errors.every((d) => d.rule === "contrast-below") ? "contrast " : "new ";
  return `${errors.length} ${kind}${errors.length === 1 ? "error" : "errors"}`;
}

type Texts = Readonly<Record<string, string>>;
/** The draft of a page nothing was typed on; one object, so it equals itself. */
const NOTHING: Texts = {};

// Native watchers may reread unchanged bytes into a fresh file map.
function sameFiles(before: Files, after: Files): boolean {
  const paths = Object.keys(before);
  return paths.length === Object.keys(after).length
    && paths.every((path) => Object.hasOwn(after, path) && after[path] === before[path]);
}

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

const names = (text: string): string[] => text.split(",").map((name) => name.trim()).filter((name) => name !== "");

/** FormatList ticks the names a list field can hold; a name outside the list stays, ticked. */
function FormatList({ field, value, set, disabled }: { field: Field; value: string; set(v: string): void; disabled: boolean }) {
  const chosen = names(value);
  return (
    <fieldset class="edit__checks" id={`field-${field.key}`} disabled={disabled} tabIndex={-1}>
      <legend>{field.label}</legend>
      <div class="edit__checks-row">
        {[...new Set([...(field.options ?? []), ...chosen])].map((name) => (
          <label key={name} class="radio">
            <input type="checkbox" checked={chosen.includes(name)} onChange={(e) =>
              set((e.currentTarget.checked ? [...chosen, name] : chosen.filter((other) => other !== name)).join(", "))} />{" "}
            {formatLabel(name)}
          </label>
        ))}
      </div>
      {field.hint ? <small class="field__hint">{field.hint}</small> : null}
    </fieldset>
  );
}

/** NameList holds a list of the project's names as chips, with a menu to add another. */
function NameList({ field, value, set, disabled }: { field: Field; value: string; set(v: string): void; disabled: boolean }) {
  const chosen = names(value);
  const id = `field-${field.key}`;
  return (
    <div class="field edit__field">
      <label for={id}>Add to {field.label.toLowerCase()}</label>
      <select id={id} disabled={disabled} value="" onChange={(e) => {
        const name = e.currentTarget.value;
        e.currentTarget.value = "";
        if (name !== "") set([...chosen, name].join(", "));
      }}>
        <option value="">Choose one to add</option>
        {(field.choices ?? []).filter((name) => !chosen.includes(name)).map((name) => <option key={name} value={name}>{name}</option>)}
      </select>
      <ul class="edit__chips" aria-label={field.label}>
        {chosen.map((name) => (
          <li key={name}>
            <code>{name}</code>
            <button type="button" class="button button--small" disabled={disabled} aria-label={`Remove ${name}`}
              onClick={() => set(chosen.filter((other) => other !== name).join(", "))}>Remove</button>
          </li>
        ))}
      </ul>
      {field.hint ? <small class="field__hint">{field.hint}</small> : null}
    </div>
  );
}

/** shownCss is the CSS colour text says, for its swatch: a token's own value, or a literal. */
function shownCss(field: Field, text: string): string | undefined {
  const alias = aliasOf(text);
  if (alias !== undefined) return field.aliases?.css(alias);
  const value = decode(text) as { colorSpace?: unknown; components?: unknown; alpha?: unknown; from?: unknown } | undefined;
  if (typeof value !== "object" || value === null || value.from !== undefined || !Array.isArray(value.components)) return undefined;
  const alpha = typeof value.alpha === "number" && value.alpha !== 1 ? ` / ${value.alpha}` : "";
  const channels = value.components.join(" ");
  return value.colorSpace === "oklch" ? `oklch(${channels}${alpha})` : value.colorSpace === "srgb" ? `color(srgb ${channels}${alpha})` : undefined;
}

/** AsWritten folds away the text a field's own controls write, for whoever would rather type it. */
export function AsWritten({ field, value, set, disabled = false, open = false, problem }: Omit<InputProps, "files" | "properties" | "disabled"> & { disabled?: boolean; open?: boolean }) {
  return (
    <details class="edit__raw" open={open}>
      <summary>{field.label} as written in the file</summary>
      <div class="field edit__field"><RawText field={field} value={value} set={set} disabled={disabled} problem={problem} /></div>
    </details>
  );
}

/** The heading a value field's context takes: one below the heading its page puts the form under. */
export type HeadingLevel = "h2" | "h3";

interface InputProps {
  properties: string;
  field: Field;
  value: string;
  set(v: string): void;
  files: Files;
  disabled: boolean;
  /** The text the field will inherit while it is empty, where the draft changes that. */
  inherited?: string | undefined;
  /** Why this field's text cannot be used, from the last check. */
  problem?: string | undefined;
}

/** RawText is a field's text as its file holds it: the only control of most fields, folded away where a field has controls of its own. */
function RawText({ field, value, set, disabled, problem }: Omit<InputProps, "files" | "properties">) {
  const id = `field-${field.key}`;
  const hint = field.hint ? `${id}-hint` : undefined;
  const wrong = problem ? `${id}-problem` : undefined;
  const described = [hint, wrong].filter(Boolean).join(" ") || undefined;
  const multi = field.kind === "json" || field.kind === "lines";
  return (
    <>
      <label for={id}>
        {field.label}
        {showsKey(field) ? (
          <>
            {" "}
            <code class="edit__key">{field.key}</code>
          </>
        ) : null}
      </label>
      {multi ? (
        <textarea
          id={id}
          disabled={disabled}
          class="mono"
          rows={field.kind === "lines" ? 4 : Math.min(18, Math.max(2, value.split("\n").length))}
          value={value}
          aria-describedby={described}
          aria-invalid={problem ? "true" : undefined}
          spellcheck={false}
          onInput={(e) => set(e.currentTarget.value)}
        />
      ) : (
        <input id={id} type="text" value={value} aria-describedby={described} spellcheck={false} list={field.choices ? `${id}-choices` : undefined}
          onInput={(e) => set(e.currentTarget.value)} />
      )}
      {field.choices ? (
        <datalist id={`${id}-choices`}>
          {field.choices.map((choice) => <option key={choice} value={choice} />)}
        </datalist>
      ) : null}
      {hint ? (
        <small id={hint} class="field__hint">
          {field.hint}
        </small>
      ) : null}
      {problem ? <small id={wrong} class="edit__wrong">{problem}</small> : null}
    </>
  );
}

function FieldInput(props: InputProps & { headings: HeadingLevel }) {
  const { field, value, set, files, disabled, properties, problem, inherited, headings: Heading } = props;
  const id = `field-${field.key}`;
  const [picking, setPicking] = useState(false);
  if (field.kind === "bool") {
    return (
      <label class="radio edit__field">
        <input type="checkbox" checked={value === "true"} onChange={(e) => set(e.currentTarget.checked ? "true" : "false")} />{" "}
        {field.label}
      </label>
    );
  }
  if (field.kind === "list" && field.options) return <FormatList field={field} value={value} set={set} disabled={disabled} />;
  if (field.kind === "list" && field.choices) return <NameList field={field} value={value} set={set} disabled={disabled} />;
  if (!hasOwnControls(field)) return <div class="field edit__field"><RawText {...props} /></div>;
  const readable = problem === undefined && (field.valueType === undefined || isReadable(field.valueType, value));
  const isInherited = field.key !== "$value" && value.trim() === "";
  const shown = field.color ? (isInherited && inherited === undefined ? field.aliases?.inherited?.() : shownCss(field, isInherited ? inherited ?? "" : value)) : undefined;
  return (
    <div class={picking ? "edit__typed edit__typed--picking" : "edit__typed"}>
      {field.key === "contract.events" ? <ComponentEvents value={value} properties={properties} set={set} disabled={disabled} /> : null}
      {field.key === "contract.states" ? <ComponentStates value={value} properties={properties} set={set} disabled={disabled} /> : null}
      {field.key === "variants" ? <ComponentVariants value={value} set={set} ownedTokens={field.ownedTokens ?? []} disabled={disabled} /> : null}
      {field.key === "contract.properties" ? <ComponentProperties value={value} set={set} disabled={disabled} /> : null}
      {field.key === "contract.properties" ? <ComponentDefaults value={value} set={set} disabled={disabled} /> : null}
      {field.valueType !== undefined ? (
        <>
          {field.context !== undefined ? <Heading class="edit__context">{field.context}{field.key === "$value" ? <span class="field__hint"> (base)</span> : null}</Heading> : null}
          {field.color ? (
            <p class="edit__swatch">
              {/* Set through the CSSOM (Preact's style object), which style-src 'self' allows. */}
              {shown === undefined ? null : <span class="picker__swatch" aria-hidden="true" style={{ backgroundColor: shown }} />}
              <span>{isInherited ? <>Same as the base{shown === undefined ? null : <span class="field__hint"> {shown}</span>}</> : shown ?? "Shown after Preview"}</span>
            </p>
          ) : null}
          {field.aliases ? <ValueEditor id={`${id}-alias`} type={field.valueType} label={field.label} value={value} set={set} disabled={disabled} aliases={{ ...field.aliases, inheritedText: inherited }} /> : null}
        </>
      ) : null}
      {field.color ? (
        <>
          <button type="button" class="button button--small edit__pick" aria-expanded={picking} onClick={() => setPicking(!picking)}>
            {picking ? "Close the colour picker" : `Pick a colour for ${field.label}`}
          </button>
          {picking ? (
            <ColorPicker
              id={`${id}-picker`}
              text={value}
              resolved={shown ?? field.resolved}
              files={files}
              use={(text) => {
                set(text);
                setPicking(false);
              }}
            />
          ) : null}
        </>
      ) : null}
      {field.valueType !== undefined && field.removable ? (
        <>
          <small class="field__hint">{value.trim() ? "Its own value here" : "Inherits its value here"}</small>
          <button type="button" class="button button--small edit__pick" disabled={!value.trim()} onClick={() => set("")}>
            Use inherited value for {field.label}
          </button>
        </>
      ) : null}
      <AsWritten field={field} value={value} set={set} disabled={disabled} problem={problem} open={!readable || (field.added ?? false)} />
    </div>
  );
}

/** Findings lists findings an edit adds, styled by severity, or resolves, muted and struck through: those are going away. */
function Findings({ title, list, resolved = false }: { title: string; list: Diagnostic[]; resolved?: boolean }) {
  if (list.length === 0) return null;
  return (
    <>
      <h3 class="edit__delta-title">{title}</h3>
      <ul class={resolved ? "edit__findings edit__findings--resolved" : "edit__findings"}>
        {list.map((d, i) => (
          <li key={`${d.rule}:${d.file}:${d.path}:${i}`}>
            {resolved ? (
              <>
                <span class="visually-hidden">resolved: </span>
                <s>
                  {d.severity === "warn" ? "warning" : d.severity} <code>{d.rule}</code> {d.message}
                </s>
              </>
            ) : (
              <>
                <span class={`finding__severity finding__severity--${d.severity}`}>{d.severity === "warn" ? "warning" : d.severity}</span>{" "}
                <code>{d.rule}</code> {d.message}
              </>
            )}
          </li>
        ))}
      </ul>
    </>
  );
}

/** FileDiff is one file's unified diff as the core wrote it, each line as text. */
function FileDiff({ path, diff }: { path: string; diff: string }) {
  return (
    <figure class="edit__diff">
      <figcaption>
        <code>{path}</code>
      </figcaption>
      <pre class="edit__diff-text" tabIndex={0} aria-label={`Changes to ${path}`}>
        {diffLines(diff).map((l, i) => (
          <span key={i} class={`edit__line edit__line--${l.kind}`}>
            {l.text}
            {"\n"}
          </span>
        ))}
      </pre>
    </figure>
  );
}

/** Preview is the core's answer: why it is refused, how lint's findings change, and each source's unified diff, the regenerated outputs' folded away. */
export function Preview({ result, asked }: {
  result: EditResult;
  /** What had the focus when the preview was asked for. Given, the preview comes into view when it is drawn: it answers a button that may be a screen away. */
  asked?: { readonly current: Element | null };
}) {
  const section = useRef<HTMLElement>(null);
  const title = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    if (!asked || !section.current) return;
    // Whoever has gone on to a field meanwhile keeps their place, and what they type goes where they type it.
    const focused = document.activeElement;
    if (focused !== asked.current && focused !== null && focused !== document.body) return;
    const { top } = section.current.getBoundingClientRect();
    if (top < 0 || top > window.innerHeight / 2) section.current.scrollIntoView({ block: "start" });
    title.current?.focus({ preventScroll: true });
  }, [result]);
  const sources = Object.keys(result.files).sort();
  const outputs = Object.keys(result.generated).sort();
  const paths = [...sources, ...outputs];
  const { added, removed } = result.lintDelta;
  return (
    <section ref={section} class="edit__preview" aria-labelledby="preview-title">
      <h2 ref={title} id="preview-title" tabIndex={-1}>Preview</h2>
      {result.refused ? (
        <p class="alert" role="alert">
          {result.refused}
        </p>
      ) : null}
      <h3>Lint</h3>
      {added.length === 0 && removed.length === 0 ? (
        <p class="view__note">No finding changes.</p>
      ) : (
        <>
          <Findings title={`${added.length} new ${added.length === 1 ? "finding" : "findings"}`} list={added} />
          <Findings title={`${removed.length} ${removed.length === 1 ? "finding" : "findings"} resolved`} list={removed} resolved />
        </>
      )}
      <h3>
        {paths.length} {paths.length === 1 ? "file" : "files"}
      </h3>
      {paths.length === 0 ? <p class="view__note">The edit changes no file.</p> : null}
      {sources.map((p) => (
        <FileDiff key={p} path={p} diff={result.diffs[p] ?? ""} />
      ))}
      {outputs.length > 0 ? (
        <details class="edit__outputs">
          <summary>
            {outputs.length} regenerated {outputs.length === 1 ? "output" : "outputs"}
          </summary>
          {outputs.map((p) => (
            <FileDiff key={p} path={p} diff={result.diffs[p] ?? ""} />
          ))}
        </details>
      ) : null}
    </section>
  );
}

export function EditPage({ what, fields, source, visibleFields, renderField, sourceLabel, studio, headings = "h3", below, onProposed, run, onApplied, onApplying }: Props) {
  const files = app.files.value;
  const draftKey = editDraftKey(what);
  const texts = draftOf<Texts>(draftKey) ?? NOTHING;
  const [prepared, setPreview] = useState<{ result: EditResult; base: Record<string, string | null>; set: Record<string, unknown>; texts: Texts } | null>(null);
  // A preview speaks for the text it was made from, wherever that text changed.
  const preview = prepared?.texts === texts ? prepared : null;
  const [checked, setChecked] = useState<{ result: EditResult; texts: Texts } | null>(null);
  const check = checked?.texts === texts ? checked.result : null;
  const [cannot, setCannot] = useState<{ why: string; texts: Texts } | null>(null);
  const refusal = check?.refused ?? (cannot?.texts === texts ? cannot.why : undefined);
  const [canUndoThis, setCanUndoThis] = useState(false);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const [problems, setProblems] = useState<string[]>([]);

  const request = useRef(0);
  const diffDialog = useRef<HTMLDialogElement>(null);
  const editor = useRef<HTMLFormElement>(null);
  const asked = useRef<Element | null>(null);
  const mounted = useRef(true);
  const context = useRef({ what, source });
  context.current = { what, source };
  useEffect(() => () => { mounted.current = false; }, []);

  // Fields remain editable during I/O; a reply must still belong to their draft.
  function ownership(createdSources: ReadonlySet<string> = new Set()) {
    const id = ++request.current;
    const draft = draftOf<Texts>(draftKey) ?? NOTHING;
    const host = app.host.value;
    const record = context.current;
    const active = () => mounted.current && request.current === id;
    const holds = () => (draftOf<Texts>(draftKey) ?? NOTHING) === draft && app.host.value === host;
    const isSameSource = () => context.current.source === record.source
      || (record.source === null && context.current.source !== null && createdSources.has(context.current.source));
    return {
      active,
      /** Drops the draft this work began with, unless more was typed since, another project is open or the record moved to another file. */
      forget: () => { if (holds() && (context.current.what !== record.what || isSameSource())) keepDraft(draftKey, undefined); },
      current: () => active() && holds() && context.current.what === record.what && isSameSource(),
    };
  }

  const value = (f: Field) => texts[f.key] ?? f.initial;
  /** The text an empty mode value will inherit once the draft is saved, or undefined where that is still what the files say. */
  const inheritedText = (f: Field) => {
    if (f.applies === undefined) return undefined;
    const from = inheritedFrom(fields, f, value);
    const isAsSaved = f.initial.trim() === "" && from?.key === inheritedFrom(fields, f, (other) => other.initial)?.key && from !== undefined && value(from) === from.initial;
    return isAsSaved || from === undefined ? undefined : value(from);
  };
  const isInactive = (field: Field) => (field.inactiveWhen !== undefined && fields.some(other => other.key === field.inactiveWhen?.key && value(other) === field.inactiveWhen?.value))
    || (field.key.startsWith("contract.") && fields.some(reset => reset.key === "_resetContract" && value(reset) === "true"))
    || (field.key === "variants" && fields.some(reset => reset.key === "_resetVariants" && value(reset) === "true"));
  const set = (key: string, v: string) => {
    const others = Object.entries(draftOf<Texts>(draftKey) ?? NOTHING).filter(([k]) => k !== key);
    // Text put back as it was is no change to keep.
    const isChange = !fields.some((f) => f.key === key && f.initial === v);
    const next: Texts = Object.fromEntries(isChange ? [...others, [key, v]] : others);
    keepDraft(draftKey, Object.keys(next).length > 0 ? next : undefined);
    setPreview(null);
    setStatus(null);
    setProblems([]);
    setCanUndoThis(false);
  };
  const discard = () => {
    keepDraft(draftKey, undefined);
    setPreview(null);
    setProblems([]);
    setStatus("Changes discarded.");
  };

  const inspectDraft = () => changedSet(fields.filter(field => !isInactive(field)), texts);
  const inspected = inspectDraft();
  const draftCount = Object.keys(inspected.set).length + inspected.problems.length;

  // What the draft would do, worked out a moment after the typing stops: the
  // contrast it breaks shows on Save, and the pages around the form show it.
  // The VS Code panel's core works in the extension, a round trip a key: there Preview says it.
  const checks = app.host.value?.kind !== "vscode";
  useEffect(() => {
    if (!checks || texts === NOTHING || inspected.problems.length > 0) {
      onProposed?.(null);
      return;
    }
    let live = true;
    const wait = setTimeout(() => {
      void run(files, inspected.set).then((result) => {
        if (!live) return;
        setChecked({ result, texts });
        onProposed?.(result.refused ? null : { ...files, ...result.files, ...result.generated });
      }, (err: unknown) => {
        if (!live) return;
        setCannot({ why: message(err), texts });
        onProposed?.(null);
      });
    }, 250);
    return () => { live = false; clearTimeout(wait); };
  }, [texts, files, checks]);

  async function prepare() {
    const owner = ownership();
    const changed = inspectDraft();
    setProblems(changed.problems);
    setStatus(null);
    setPreview(null);
    setBusy(false);
    if (changed.problems.length > 0) return;
    if (Object.keys(changed.set).length === 0) {
      setStatus("Nothing has changed yet: change a field, then preview.");
      return;
    }
    setBusy(true);
    const at = files;
    try {
      const result = await run(at, changed.set);
      if (!owner.current()) return;
      if (!sameFiles(at, app.files.value)) {
        setStatus("Project files changed during Preview. Review your draft, then preview again.");
        return;
      }
      const base: Record<string, string | null> = {};
      for (const p of Object.keys(result.files)) base[p] = Object.hasOwn(at, p) ? (at[p] as string) : null;
      const prepared = { result, base, set: changed.set, texts };
      setPreview(prepared);
      return prepared;
    } catch (err) {
      if (owner.current() && sameFiles(at, app.files.value)) setStatus(message(err));
    } finally {
      if (owner.active()) setBusy(false);
    }
  }

  async function doPreview(event: Event) {
    event.preventDefault();
    asked.current = document.activeElement;
    const prepared = await prepare();
    if (studio && prepared) diffDialog.current?.showModal();
  }

  async function save() {
    // A refusal, or the reason nothing was prepared, is on the page: the preview or the status says it.
    asked.current = document.activeElement;
    const plan = preview ?? await prepare();
    if (!plan || plan.result.refused) {
      if (studio && plan) diffDialog.current?.showModal();
      return;
    }
    const createdSources = new Set<string>();
    const owner = ownership(createdSources);
    onApplying?.(true);
    setBusy(true);
    setStatus(null);
    try {
      const outcome = await app.applyRecordEdit(plan.base, async (f) => {
        const r = await run(f, plan.set);
        if (r.refused) throw new Error(r.refused);
        // A first inherited edit gains its local source before the host write returns.
        for (const path of Object.keys(r.files)) if (!Object.hasOwn(f, path)) createdSources.add(path);
        return { ...r.files, ...r.generated };
      }, () => {
        const isCurrent = owner.current();
        owner.forget();
        if (!isCurrent) return;
        setStatus("Saved.");
        setPreview(null);
        onApplied?.(plan.set);
      });
      // What was saved is a draft no longer, even once the reader has gone to another record.
      const isCurrent = owner.current();
      if (outcome === "saved" || outcome === "pending") owner.forget();
      if (!isCurrent) return;
      const n = Object.keys(plan.result.files).length + Object.keys(plan.result.generated).length;
      const files = `${n} ${n === 1 ? "file" : "files"}`;
      switch (outcome) {
        case "saved":
          // In VS Code the files are changed in the editor, not on disk: they are not saved yet.
          setStatus(
            app.host.value?.kind === "vscode"
              ? `Applied: changed ${files}. They are unsaved: save them with File: Save All, or undo.`
              : `Saved: wrote ${files}.`,
          );
          setPreview(null);
          setCanUndoThis(app.canUndo.value);
          onApplied?.(plan.set);
          break;
        case "pending":
          setStatus(`Kept for download: ${files}. Download them from “Not saved to disk” in the header.`);
          setPreview(null);
          setCanUndoThis(app.canUndo.value);
          onApplied?.(plan.set);
          break;
        case "refused":
          setStatus("Not written: the record changed on disk since the preview read it. Reload, then make the edit again.");
          break;
        case "reloaded":
          setStatus("Not written: a file changed on disk, so the project was reloaded. Make the edit again.");
          setPreview(null);
          break;
        case "failed":
          setStatus("Not written; the notice says why.");
          break;
        case "discarded":
          setStatus("Not written: another project was opened.");
          break;
      }
    } catch (err) {
      if (owner.current()) setStatus(message(err));
    } finally {
      if (owner.active()) {
        setBusy(false);
        onApplying?.(false);
      }
    }
  }

  // The next keystroke can arrive before effects scheduled after paint.
  useLayoutEffect(() => {
    if (busy || draftCount === 0) return;
    const listen = (event: KeyboardEvent) => {
      if (!editor.current || editor.current.closest("[hidden]") ||
        event.defaultPrevented || event.repeat || diffDialog.current?.open ||
        !(event.metaKey || event.ctrlKey) || event.key.toLowerCase() !== "s") return;
      // A page may hold two of these, a component and the token picked in it: the one being typed in saves.
      const typedIn = document.activeElement?.closest(".edit__form");
      if (typedIn && typedIn !== editor.current && typedIn.hasAttribute("data-unsaved")) return;
      event.preventDefault();
      void save();
    };
    window.addEventListener("keydown", listen);
    return () => window.removeEventListener("keydown", listen);
  });

  const hasValue = fields.some((f) => f.group === "value");
  const groups: { id: FieldGroup; title: string; folds?: boolean }[] = [
    { id: "value", title: "Value" },
    { id: "fields", title: hasValue ? "About" : "Fields" },
    { id: "platforms", title: "Implementations" },
    { id: "contract", title: "Runtime contract", folds: true },
    { id: "density", title: "Density values", folds: true },
    { id: "modes", title: "Other variations", folds: true },
    { id: "details", title: "Type, tier and outputs", folds: true },
    { id: "names", title: "Names in each output", folds: true },
  ];
  const problemOf = (f: Field) => inspected.problems.find((p) => p.startsWith(`${f.key}: `))?.slice(f.key.length + 2);
  // A refused edit writes nothing, so its Save warns of nothing.
  const newErrors = check && !check.refused ? check.lintDelta.added.filter((d) => d.severity === "error") : [];
  const saveLabel = app.host.value?.kind === "vscode" ? "Apply" : "Save";
  return (
    <div class="edit__work">
      <div class="edit__record">
      <form ref={editor} class="edit__form" data-unsaved={draftCount > 0 ? "" : undefined} aria-label={`Edit ${what}`} onSubmit={(e) => void doPreview(e)}>
        {groups.map((g) => {
          const list = fields.filter((f) => f.group === g.id && (!visibleFields || visibleFields.includes(f.key)));
          if (list.length === 0) return null;
          const isTouched = (f: Field) => f.added === true || texts[f.key] !== undefined;
          const inputs = (
            <>
              {list.map((f) => renderField?.(f, value(f), (v) => set(f.key, v), isInactive(f)) ?? (
                <FieldInput key={f.key} field={f} value={value(f)} set={(v) => set(f.key, v)} files={files}
                  headings={headings} inherited={inheritedText(f)} properties={fields.filter(peer => peer.key === "contract.properties").map(value)[0] ?? ""} disabled={isInactive(f)} problem={problemOf(f)} />
              ))}
              {below?.[g.id]}
            </>
          );
          if (g.folds) {
            const varies = g.id === "density" || g.id === "modes" || g.id === "contract";
            const count = varies ? list.filter((f) => f.kind !== "bool" && value(f).trim() !== "").length : 0;
            return (
              <details key={g.id} class="edit__group" open={list.some((f) => isTouched(f) || problemOf(f) !== undefined) || count > 0}>
                <summary>{g.title}{varies ? <span class="field__hint"> ({count === 0 ? "none set" : `${count} set`})</span> : null}</summary>
                <div class="edit__group-body">{inputs}</div>
              </details>
            );
          }
          return (
            <fieldset key={g.id} class={g.id === "value" ? "edit__group edit__group--value" : "edit__group"}>
              <legend>{g.title}</legend>
              {inputs}
            </fieldset>
          );
        })}
        {problems.length > 0 ? (
          <ul class="alert edit__problems" role="alert">
            {problems.map((p) => (
              <li key={p}>{p}</li>
            ))}
          </ul>
        ) : null}
        {refusal && !preview && status === null ? <p class="edit__refused">This cannot be saved yet: {refusal}</p> : null}
        <div class="edit__foot">
          <p role="status" class="edit__status">
            {status}
            {canUndoThis && app.canUndo.value ? (
              <>
                {" "}
                <button type="button" class="button button--small" onClick={() => {
                  setCanUndoThis(false);
                  void undo().then((outcome) => setStatus(outcome === "saved" || outcome === "pending" ? "Undone." : null));
                }}>Undo</button>
              </>
            ) : null}
          </p>
        <div class="edit__actions">
          <span>{draftCount === 0 ? "No changes" : `${draftCount} unsaved ${draftCount === 1 ? "change" : "changes"}`}</span>
          {texts !== NOTHING ? <button type="button" class="button" disabled={busy} onClick={discard}>Discard</button> : null}
          <button type="submit" class="button" disabled={busy}>
            {studio ? "Preview Diff" : "Preview"}
          </button>
          <button
            type="button"
            class="button button--primary"
            disabled={busy || draftCount === 0 || inspected.problems.length > 0 || (preview ? preview.result.refused : refusal) !== undefined}
            onClick={() => void save()}
          >
            {newErrors.length > 0 ? `${saveLabel} with ${errorsText(newErrors)}` : saveLabel}
          </button>
        </div>
        </div>
      </form>
      {source && Object.hasOwn(files, source) ? (
        <details class="edit__source">
          <summary>
            {sourceLabel ?? <>Source: <code>{source}</code></>}
          </summary>
          <SourceEditor path={source} text={files[source] ?? ""} editable={false} onSave={() => undefined} />
        </details>
      ) : null}
      </div>
      {studio ? <dialog ref={diffDialog} class="token-colour-draft__dialog" aria-label={`Preview ${what}`}>
        <form method="dialog"><button type="submit" class="button">Close Preview</button></form>
        {preview && <Preview result={preview.result} />}
      </dialog> : preview ? <Preview result={preview.result} asked={asked} /> : null}
    </div>
  );
}
