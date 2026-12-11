// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The tier browser (#/tokens): every token, sectioned by tier and grouped
// by its path's first segment, with one column per appearance value side
// by side and, when a token varies on density, a group of density columns.
// A switcher in the subbar sets the build, fan-out and accent axes. The
// window's sidebar is the navigator: Find (by purpose, through the core),
// the tiers and their groups with counts, which narrow the tables to one
// group, and "Readable by file", which asks the core which tokens a
// consumer file may read, and why. A row opens the inspector, in the
// window's right pane (InInspector). A base token (one airframe.yaml's
// extends brings in, read from the vendored copy) is marked with the
// base's name, and is read-only.
//
// Every value is the core's: the values bridge call resolves each token in
// each column's context. This view only lays the answers out.

import { useEffect, useMemo, useState } from "preact/hooks";
import type { ValuesResult, ValuesToken } from "@c65llc/airframe-core";

import { Icon } from "../components/icons.tsx";
import { InInspector, InSidebar } from "../components/Slots.tsx";
import { TokenInspector } from "../components/TokenInspector.tsx";
import { ValueCell } from "../components/ValueCell.tsx";
import { getCore } from "../core.ts";
import { columnsFor, defaultSelection, filterRows, groupRows, layoutAxes, sameSelection, tierTitle } from "../tokens/browse.ts";
import type { Column, Selection } from "../tokens/browse.ts";
import { agentOpen } from "../agent/store.ts";
import { replaceRoute } from "../router.ts";
import { paneOpen } from "../shell.ts";
import type { Route } from "../router.ts";
import { app } from "../store.ts";
import "./tier-browser.css";

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

/** The project's axes and tokens, without values: what the columns and the switcher are laid out from. */
function useMeta(): { meta: ValuesResult | null; error: string | null } {
  const files = app.files.value;
  const [state, setState] = useState<{ meta: ValuesResult | null; error: string | null }>({ meta: null, error: null });
  useEffect(() => {
    let live = true;
    getCore()
      .values(files)
      .then(
        (meta) => live && setState({ meta, error: null }),
        (err: unknown) => live && setState({ meta: null, error: message(err) }),
      );
    return () => {
      live = false;
    };
  }, [files]);
  return state;
}

function Switcher({
  axes,
  selection,
  set,
}: {
  axes: ValuesResult["axes"];
  selection: Selection;
  set(next: Selection): void;
}) {
  if (axes.length === 0) return null;
  return (
    <fieldset class="tokens__switcher">
      <legend>Build and accent</legend>
      {axes.map((a) => (
        <label key={a.name} class="field field--inline">
          <span>{a.name}</span>
          <select value={selection[a.name]} onChange={(e) => set({ ...selection, [a.name]: e.currentTarget.value })}>
            {a.values.map((v) => (
              <option key={v} value={v}>
                {v}
              </option>
            ))}
          </select>
        </label>
      ))}
    </fieldset>
  );
}

function Header({ columns, why }: { columns: Column[]; why: boolean }) {
  const groups: { axis: string; span: number }[] = [];
  for (const c of columns) {
    const last = groups[groups.length - 1];
    if (last && last.axis === c.group) last.span++;
    else groups.push({ axis: c.group, span: 1 });
  }
  const grouped = columns.some((c) => c.group !== "");
  if (!grouped) {
    return (
      <thead>
        <tr>
          <th scope="col">Token</th>
          {columns.map((c) => (
            <th key={c.id} scope="col">
              {c.label}
            </th>
          ))}
          {why ? <th scope="col">Readable?</th> : null}
        </tr>
      </thead>
    );
  }
  return (
    <thead>
      <tr>
        <th scope="col" rowSpan={2}>
          Token
        </th>
        {groups.map((g) => (
          <th key={g.axis} scope="colgroup" colSpan={g.span} class="tokens__group-head">
            {g.axis}
          </th>
        ))}
        {why ? (
          <th scope="col" rowSpan={2}>
            Readable?
          </th>
        ) : null}
      </tr>
      <tr>
        {columns.map((c) => (
          <th key={c.id} scope="col">
            {c.label}
          </th>
        ))}
      </tr>
    </thead>
  );
}

function Row({
  token,
  columns,
  why,
  selected,
  open,
}: {
  token: ValuesToken;
  columns: Column[];
  why: boolean;
  selected: boolean;
  open(name: string): void;
}) {
  return (
    <tr class={selected ? "tokens__row tokens__row--selected" : "tokens__row"}>
      <th scope="row" class="tokens__name">
        <button type="button" class="link-button" aria-expanded={selected} onClick={() => open(token.name)} data-token={token.name}>
          <code>{token.name}</code>
        </button>
        {token.retired ? <span class="tokens__retired">retired</span> : null}
        {token.layer ? (
          <span class="tokens__layer" title={`Declared in the base ${token.layer}: read-only here`}>
            {token.layer}
            <span class="visually-hidden"> (base, read-only)</span>
          </span>
        ) : null}
        {token.description ? <span class="tokens__description">{token.description}</span> : null}
      </th>
      {columns.map((c, i) =>
        c.group !== "" && c.axis !== columns[0]?.axis && !token.varies.includes(c.axis) ? (
          <td key={c.id} class="tokens__same">
            <span aria-hidden="true">—</span>
            <span class="visually-hidden">same in every {c.axis}</span>
          </td>
        ) : (
          <td key={c.id}>
            <ValueCell value={token.values[i]} />
          </td>
        ),
      )}
      {why ? (
        <td class={token.readable?.allowed ? "tokens__why tokens__why--ok" : "tokens__why tokens__why--no"}>
          <strong>{token.readable?.allowed ? "May read" : "May not read"}</strong>: {token.readable?.why}
        </td>
      ) : null}
    </tr>
  );
}

export function Tokens({ route }: { route: Route }) {
  const files = app.files.value;
  const { meta, error: metaError } = useMeta();
  const layout = useMemo(() => layoutAxes(meta?.axes ?? []), [meta]);
  const [selection, setSelection] = useState<Selection>({});
  const [query, setQuery] = useState("");
  const [searched, setSearched] = useState<string | null>(null);
  const [hits, setHits] = useState<{ query: string; names: string[] } | null>(null);
  const [findError, setFindError] = useState<string | null>(null);
  const [fileInput, setFileInput] = useState("");
  const [file, setFile] = useState<string | null>(null);
  const [onlyReadable, setOnlyReadable] = useState(true);
  // The sidebar's group: the tables narrowed to one tier's group, or null for all.
  const [only, setOnly] = useState<{ tier: string; group: string } | null>(null);
  const [grid, setGrid] = useState<{ result: ValuesResult; columns: Column[] } | null>(null);
  const [gridError, setGridError] = useState<string | null>(null);
  // The inspected token is the route's (#/tokens/<name>), so a link from
  // elsewhere (a component's owned tokens) opens it.
  const selected = route.name === "tokens" ? (route.token ?? null) : null;

  // Keep the switcher's choice while the axes allow it.
  const sel = useMemo(() => defaultSelection(layout.switches, selection), [layout, selection]);
  useEffect(() => {
    if (!sameSelection(sel, selection)) setSelection(sel);
  }, [sel, selection]);

  const columns = useMemo(() => (meta ? columnsFor(layout, sel, meta.tokens) : []), [meta, layout, sel]);

  useEffect(() => {
    if (!meta) return;
    let live = true;
    const opts = file === null ? { contexts: columns.map((c) => c.context) } : { contexts: columns.map((c) => c.context), file };
    getCore()
      .values(files, opts)
      .then(
        (result) => {
          if (!live) return;
          setGrid({ result, columns });
          setGridError(null);
        },
        (err: unknown) => {
          if (live) setGridError(message(err));
        },
      );
    return () => {
      live = false;
    };
  }, [files, meta, columns, file]);

  // Find runs on submit, and again when the project changes under it.
  useEffect(() => {
    if (searched === null) {
      setHits(null);
      setFindError(null);
      return;
    }
    let live = true;
    getCore()
      .find(files, searched, { limit: Math.max(1, meta?.tokens.length ?? 1), retired: true })
      .then(
        (found) => {
          if (!live) return;
          setHits({ query: searched, names: found.map((h) => h.name) });
          setFindError(null);
        },
        (err: unknown) => {
          if (!live) return;
          setHits(null);
          setFindError(message(err));
        },
      );
    return () => {
      live = false;
    };
  }, [files, meta, searched]);

  function find(e: Event) {
    e.preventDefault();
    const q = query.trim();
    setSearched(q === "" ? null : q);
  }

  function applyFile(e: Event) {
    e.preventDefault();
    const f = fileInput.trim();
    setFile(f === "" ? null : f);
  }

  function open(name: string) {
    // The inspector is the right pane's: a row shows it there.
    paneOpen.value = true;
    agentOpen.value = false;
    replaceRoute(selected === name ? { name: "tokens" } : { name: "tokens", token: name });
  }

  function close() {
    const name = inspected?.name;
    replaceRoute({ name: "tokens" });
    if (name) {
      setTimeout(() => document.querySelector<HTMLButtonElement>(`button[data-token="${CSS.escape(name)}"]`)?.focus(), 0);
    }
  }

  const error = metaError ?? gridError;
  const shownColumns = grid?.columns ?? [];
  const why = file !== null && grid !== null && grid.result.tokens.some((t) => t.readable !== undefined);
  const rows = grid ? filterRows(grid.result.tokens, { hits: hits?.names ?? null, readable: why && onlyReadable }) : [];
  const all = groupRows(rows);
  const sections = only
    ? all.filter((s) => s.tier === only.tier).map((s) => ({ ...s, groups: s.groups.filter((g) => g.name === only.group) })).filter((s) => s.groups.length > 0)
    : all;
  const total = grid?.result.tokens.length ?? 0;
  const tiers = groupRows(grid?.result.tokens ?? []);
  const inspected = selected ? grid?.result.tokens.find((t) => t.name === selected || t.path.join(".") === selected) : undefined;

  return (
    <main id="main" class="view tokens" aria-labelledby="tokens-title">
      <div class="subbar">
        <h1 id="tokens-title">Tokens</h1>
        {grid ? (
          <span class="subbar__tag">
            {total} {total === 1 ? "token" : "tokens"} · {tiers.length} {tiers.length === 1 ? "tier" : "tiers"}
          </span>
        ) : null}
        <span class="toolbar__spacer" />
        <Switcher axes={layout.switches} selection={sel} set={setSelection} />
      </div>
      <InSidebar>
        <nav class="tokens-nav" aria-label="Token groups">
          <form class="tokens__form tokens-nav__find" role="search" aria-label="Find tokens" onSubmit={find}>
            <label class="field search-field">
              <span class="visually-hidden">Find</span>
              <Icon name="search" />
              <input type="search" value={query} placeholder="Find a token by purpose" onInput={(e) => setQuery(e.currentTarget.value)} />
            </label>
          </form>
          <button type="button" class="src-row" aria-current={only === null ? "true" : undefined} onClick={() => setOnly(null)}>
            <span class="src-row__text">All tokens</span>
            <span class="src-row__badge">{total}</span>
          </button>
          {tiers.map((t) => (
            <section key={t.tier} aria-labelledby={`nav-tier-${t.tier || "untiered"}`}>
              <p id={`nav-tier-${t.tier || "untiered"}`} class="src-head">
                {tierTitle(t.tier)}
              </p>
              {t.groups.map((g) => {
                const current = only?.tier === t.tier && only.group === g.name;
                return (
                  <button
                    key={g.name}
                    type="button"
                    class="src-row"
                    aria-current={current ? "true" : undefined}
                    onClick={() => setOnly(current ? null : { tier: t.tier, group: g.name })}
                  >
                    <span class="src-row__text">{g.name}</span>
                    <span class="src-row__badge">{g.tokens.length}</span>
                  </button>
                );
              })}
            </section>
          ))}
          <form class="tokens__form tokens-nav__readable" aria-label="Readable by file" onSubmit={applyFile}>
            <label class="field">
              <span class="src-head">Readable by file</span>
              <input
                type="text"
                class="mono"
                value={fileInput}
                placeholder="web/src/App.tsx"
                aria-describedby="readable-hint"
                onInput={(e) => setFileInput(e.currentTarget.value)}
              />
            </label>
            <button type="submit" class="button button--small">
              Check
            </button>
            <small id="readable-hint" class="tokens__hint">
              A consumer file from the project root; empty for none.
            </small>
          </form>
        </nav>
      </InSidebar>

      <div role="status" class="tokens__status">
        {findError ? <span class="tokens__error">{findError}</span> : null}
        {hits ? (
          <span>
            {hits.names.length} {hits.names.length === 1 ? "token matches" : "tokens match"} “{hits.query}”.
          </span>
        ) : null}
        {why ? (
          <span>
            {grid?.result.tokens.filter((t) => t.readable?.allowed).length} of {total} tokens may be read by <code>{file}</code>.
          </span>
        ) : null}
      </div>
      {why ? (
        <label class="radio tokens__only">
          <input type="checkbox" checked={onlyReadable} onChange={(e) => setOnlyReadable(e.currentTarget.checked)} /> Show only the
          tokens it may read
        </label>
      ) : null}

      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : null}
      {selected && grid && !inspected ? (
        <p class="alert" role="alert">
          There is no token {selected} in this project.
        </p>
      ) : null}

      <div class="tokens__body">
        <div class="tokens__tables">
          {!grid && !error ? <p class="view__note">Resolving…</p> : null}
          {grid && rows.length === 0 ? <p class="view__note">No tokens to show.</p> : null}
          {sections.map((s) => (
            <section key={s.tier} class="tokens__section" aria-labelledby={`tier-${s.tier || "untiered"}`}>
              <h2 id={`tier-${s.tier || "untiered"}`} class="tokens__tier">
                {tierTitle(s.tier)}
              </h2>
              <div class="tokens__scroll">
                <table class="tokens__table" aria-labelledby={`tier-${s.tier || "untiered"}`}>
                  <Header columns={shownColumns} why={why} />
                  {s.groups.map((g) => (
                    <tbody key={g.name}>
                      {g.heading ? (
                        <tr>
                          <th scope="rowgroup" colSpan={shownColumns.length + 1 + (why ? 1 : 0)} class="tokens__group">
                            {g.name}
                          </th>
                        </tr>
                      ) : null}
                      {g.tokens.map((t) => (
                        <Row key={t.name} token={t} columns={shownColumns} why={why} selected={t.name === inspected?.name} open={open} />
                      ))}
                    </tbody>
                  ))}
                </table>
              </div>
            </section>
          ))}
        </div>
        <InInspector>{inspected ? <TokenInspector token={inspected} close={close} /> : null}</InInspector>
      </div>
    </main>
  );
}
