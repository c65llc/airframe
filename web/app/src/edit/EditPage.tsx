// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// One record's edit page, shared by the token and component editors: a
// form of the record's fields, Preview (the core's tokenSet or
// componentSet: the unified diff of every file it would write, and how
// lint's findings would change, or why it is refused), and Save.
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
import { changedSet, diffLines, showsKey } from "./form.ts";
import type { Field } from "./form.ts";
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
  /** Keep a record editor owned while its host transaction is in flight. */
  onApplying?: ((isApplying: boolean) => void) | undefined;
  /** Applied current fields, for identity/create navigation; never a stale completion. */
  onApplied?: ((set: Record<string, unknown>) => void) | undefined;
  /** The core's edit of files with set, computed and not written. */
  run(files: Files, set: Record<string, unknown>): Promise<EditResult>;
}

// Native watchers may reread unchanged bytes into a fresh file map.
function sameFiles(before: Files, after: Files): boolean {
  const paths = Object.keys(before);
  return paths.length === Object.keys(after).length
    && paths.every((path) => Object.hasOwn(after, path) && after[path] === before[path]);
}

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

/**
 * AliasPicker sets a value field to an alias of another token, picked by
 * name, so nobody has to type the "{path}" syntax. The field's own text
 * stays editable beside it.
 */
function AliasPicker({ id, label, aliases, value, set, disabled }: { id: string; label: string; aliases: string[]; value: string; set(v: string): void; disabled: boolean }) {
  const current = /^"\{(.+)\}"$/.exec(value.trim())?.[1] ?? "";
  return (
    <label class="field edit__alias" for={id}>
      <span>Alias for {label}</span>
      <select id={id} disabled={disabled} value={aliases.includes(current) ? current : ""} onChange={(e) => {
        const path = e.currentTarget.value;
        if (path !== "") set(JSON.stringify(`{${path}}`));
      }}>
        <option value="">{current && !aliases.includes(current) ? `{${current}}` : "Not an alias"}</option>
        {aliases.map((path) => <option key={path} value={path}>{path}</option>)}
      </select>
    </label>
  );
}

function FieldInput({ field, value, set, files, disabled, properties }: { properties: string; field: Field; value: string; set(v: string): void; files: Files; disabled: boolean }) {
  const id = `field-${field.key}`;
  const [picking, setPicking] = useState(false);
  const hint = field.hint ? `${id}-hint` : undefined;
  if (field.kind === "bool") {
    return (
      <label class="radio edit__field">
        <input type="checkbox" checked={value === "true"} onChange={(e) => set(e.currentTarget.checked ? "true" : "false")} />{" "}
        {field.label}
      </label>
    );
  }
  const multi = field.kind === "json" || field.kind === "lines";
  return (
    <>
    {field.key === "contract.events" ? <ComponentEvents value={value} properties={properties} set={set} disabled={disabled} /> : null}
    {field.key === "contract.states" ? <ComponentStates value={value} properties={properties} set={set} disabled={disabled} /> : null}
    {field.key === "variants" ? <ComponentVariants value={value} set={set} ownedTokens={field.ownedTokens ?? []} disabled={disabled} /> : null}
    {field.key === "contract.properties" ? <ComponentProperties value={value} set={set} disabled={disabled} /> : null}
    {field.key === "contract.properties" ? <ComponentDefaults value={value} set={set} disabled={disabled} /> : null}
    <div class="field edit__field">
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
          aria-describedby={hint}
          spellcheck={false}
          onInput={(e) => set(e.currentTarget.value)}
        />
      ) : (
        <input id={id} type="text" value={value} aria-describedby={hint} spellcheck={false} list={field.choices ? `${id}-choices` : undefined}
          onInput={(e) => set(e.currentTarget.value)} />
      )}
      {field.choices ? (
        <datalist id={`${id}-choices`}>
          {field.choices.map((choice) => <option key={choice} value={choice} />)}
        </datalist>
      ) : null}
      {field.aliases ? <AliasPicker id={`${id}-alias`} label={field.label} aliases={field.aliases} value={value} set={set} disabled={disabled} /> : null}
      {hint ? (
        <small id={hint} class="field__hint">
          {field.hint}
        </small>
      ) : null}
      {field.group !== "fields" ? (
        <>
          <small class="field__hint">{value.trim() ? "Own override in this context" : "Inherited from matching broader contexts"}</small>
          <button type="button" class="button button--small" disabled={!value.trim()} onClick={() => set("")}>
            Use inherited value for {field.label}
          </button>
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
              resolved={field.resolved}
              files={files}
              use={(text) => {
                set(text);
                setPicking(false);
              }}
            />
          ) : null}
        </>
      ) : null}
    </div>
    </>
  );
}

/** Findings lists findings an edit adds, styled by severity, or resolves, muted and struck through: those are going away. */
function Findings({ title, list, resolved = false }: { title: string; list: Diagnostic[]; resolved?: boolean }) {
  if (list.length === 0) return null;
  return (
    <>
      <h4 class="edit__delta-title">{title}</h4>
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
export function Preview({ result }: { result: EditResult }) {
  const sources = Object.keys(result.files).sort();
  const outputs = Object.keys(result.generated).sort();
  const paths = [...sources, ...outputs];
  const { added, removed } = result.lintDelta;
  return (
    <section class="edit__preview" aria-labelledby="preview-title">
      <h2 id="preview-title">Preview</h2>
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

export function EditPage({ what, fields, source, visibleFields, renderField, sourceLabel, studio, run, onApplied, onApplying }: Props) {
  const files = app.files.value;
  const [texts, setTexts] = useState<Record<string, string>>({});
  const [preview, setPreview] = useState<{ result: EditResult; base: Record<string, string | null>; set: Record<string, unknown> } | null>(null);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const [problems, setProblems] = useState<string[]>([]);

  const revision = useRef(0);
  const request = useRef(0);
  const diffDialog = useRef<HTMLDialogElement>(null);
  const editor = useRef<HTMLFormElement>(null);
  const mounted = useRef(true);
  const context = useRef({ what, source });
  context.current = { what, source };
  useEffect(() => () => { mounted.current = false; }, []);

  // Fields remain editable during I/O; a reply must still belong to their draft.
  function ownership(createdSources: ReadonlySet<string> = new Set()) {
    const id = ++request.current;
    const draft = revision.current;
    const host = app.host.value;
    const record = context.current;
    const active = () => mounted.current && request.current === id;
    return {
      active,
      current: () => active() && revision.current === draft && app.host.value === host
        && context.current.what === record.what
        && (context.current.source === record.source
          || (record.source === null && context.current.source !== null && createdSources.has(context.current.source))),
    };
  }

  const value = (f: Field) => texts[f.key] ?? f.initial;
  const isInactive = (field: Field) => (field.inactiveWhen !== undefined && fields.some(other => other.key === field.inactiveWhen?.key && value(other) === field.inactiveWhen?.value))
    || (field.key.startsWith("contract.") && fields.some(reset => reset.key === "_resetContract" && value(reset) === "true"))
    || (field.key === "variants" && fields.some(reset => reset.key === "_resetVariants" && value(reset) === "true"));
  const set = (key: string, v: string) => {
    revision.current++;
    setTexts((t) => ({ ...t, [key]: v }));
    setPreview(null);
    setStatus(null);
  };

  const inspectDraft = () => changedSet(fields.filter(field => !isInactive(field)), texts);
  const draftCount = Object.keys(inspectDraft().set).length;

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
      const prepared = { result, base, set: changed.set };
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
    const prepared = await prepare();
    if (studio && prepared) diffDialog.current?.showModal();
  }

  async function save() {
    const plan = preview ?? (studio ? await prepare() : undefined);
    if (!plan || plan.result.refused) return;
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
      });
      if (!owner.current()) return;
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
          setTexts({});
          setPreview(null);
          onApplied?.(plan.set);
          break;
        case "pending":
          setStatus(`Kept for download: ${files}. Download them from “Not saved to disk” in the header.`);
          setTexts({});
          setPreview(null);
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
    if (!studio || busy || draftCount === 0) return;
    const listen = (event: KeyboardEvent) => {
      if (!editor.current || editor.current.closest("[hidden]") ||
        event.defaultPrevented || event.repeat || diffDialog.current?.open ||
        !(event.metaKey || event.ctrlKey) || event.key.toLowerCase() !== "s") return;
      event.preventDefault();
      void save();
    };
    window.addEventListener("keydown", listen);
    return () => window.removeEventListener("keydown", listen);
  });

  const groups: { id: Field["group"]; title: string }[] = [
    { id: "fields", title: "Fields" },
    { id: "density", title: "Density values" },
    { id: "modes", title: "Mode values" },
  ];
  return (
    <>
      <form ref={editor} class="edit__form" aria-label={`Edit ${what}`} onSubmit={(e) => void doPreview(e)}>
        {groups.map((g) => {
          const list = fields.filter((f) => f.group === g.id && (!visibleFields || visibleFields.includes(f.key)));
          if (list.length === 0) return null;
          return (
            <fieldset key={g.id} class="edit__group">
              <legend>{g.title}</legend>
              {list.map((f) => renderField?.(f, value(f), (v) => set(f.key, v), isInactive(f)) ?? (
                <FieldInput key={f.key} field={f} value={value(f)} set={(v) => set(f.key, v)} files={files}
                  properties={fields.filter(peer => peer.key === "contract.properties").map(value)[0] ?? ""} disabled={isInactive(f)} />
              ))}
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
        <div class={studio ? "edit__actions edit__actions--sticky" : "edit__actions"}>
          {studio && <span>{draftCount} pending {draftCount === 1 ? "change" : "changes"}</span>}
          <button type="submit" class="button" disabled={busy}>
            {studio ? "Preview Diff" : "Preview"}
          </button>
          <button
            type="button"
            class="button button--primary"
            disabled={busy || (!studio && !preview) || (studio && draftCount === 0) || preview?.result.refused !== undefined}
            onClick={() => void save()}
          >
            {app.host.value?.kind === "vscode" ? "Apply" : "Save"}
          </button>
        </div>
      </form>
      <p role="status" class="edit__status">
        {status}
      </p>
      {studio ? <dialog ref={diffDialog} class="token-colour-draft__dialog" aria-label={`Preview ${what}`}>
        <form method="dialog"><button type="submit" class="button">Close Preview</button></form>
        {preview && <Preview result={preview.result} />}
      </dialog> : preview ? <Preview result={preview.result} /> : null}
      {source && Object.hasOwn(files, source) ? (
        <details class="edit__source">
          <summary>
            {sourceLabel ?? <>Source: <code>{source}</code></>}
          </summary>
          <SourceEditor path={source} text={files[source] ?? ""} editable={false} onSave={() => undefined} />
        </details>
      ) : null}
    </>
  );
}
