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

import { useEffect, useMemo, useRef, useState } from "preact/hooks";
import type { ContrastCell, Files, ValuesResult, ValuesToken } from "@c65llc/airframe-core";

import { Icon } from "../components/icons.tsx";
import { InInspector, InSidebar } from "../components/Slots.tsx";
import { TokenInspector } from "../components/TokenInspector.tsx";
import { ValueCell } from "../components/ValueCell.tsx";
import { chosenContrastFix, repairFor } from "../contrast/fix.ts";
import { getCore } from "../core.ts";
import { matchesDesktopShortcut } from "../desktop-shortcut.ts";
import { columnsFor, defaultSelection, filterRows, groupRows, layoutAxes, rankedRows, sameSelection, sectionColumns, tierTitle, visibleColumns } from "../tokens/browse.ts";
import type { Column, IndexedColumn, Selection } from "../tokens/browse.ts";
import { isUnsaved } from "../drafts.ts";
import { contextLabel } from "../edit/form.ts";
import { hrefFor, navigate, replaceRoute } from "../router.ts";
import { inspectorHasContent, isNarrowPane, openPane, paneShows } from "../shell.ts";
import type { Route } from "../router.ts";
import { app, desktop } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import "./tier-browser.css";

/** The section a search's answer is; no tier is called this. */
const MATCHES = "search-matches";

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

/** The project's axes and tokens, without values: what the columns and the switcher are laid out from. */
function useMeta(studio: boolean): { meta: ValuesResult | null; error: string | null } {
  const files = app.files.value;
  const [state, setState] = useState<{ meta: ValuesResult | null; error: string | null }>({ meta: null, error: null });
  useEffect(() => {
    let live = true;
    // The VS Code bridge distinguishes an omitted options argument from an explicit undefined.
    const result = studio ? getCore().values(files, { usageCounts: true }) : getCore().values(files);
    result.then(
      (meta) => live && setState({ meta, error: null }),
      (err: unknown) => live && setState({ meta: null, error: message(err) }),
    );
    return () => {
      live = false;
    };
  }, [files, studio]);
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

function Header({ columns, why, studio }: { columns: Column[]; why: boolean; studio: boolean }) {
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
          {studio && <><th scope="col">Contrast Guard</th><th scope="col">Usages</th></>}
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
        {studio && <><th scope="col" rowSpan={2}>Contrast Guard</th><th scope="col" rowSpan={2}>Usages</th></>}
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

function contrastBadge(cell: ContrastCell) {
  const level = cell.pass ? (cell.ratio >= 7 ? "AAA" : cell.ratio >= 4.5 ? "AA" : "Pass") : "Fail";
  return <span class={`tokens__guard tokens__guard--${cell.pass ? "pass" : "fail"}`} title={cell.problem ?? `${cell.invariant}, ${cell.context || "base"}`}>
    {cell.ratioText && `${cell.ratioText} `}<span aria-hidden="true">{cell.pass ? "✓" : "✗"}</span> {level}
    {cell.context ? <span class="tokens__guard-where"> · {contextLabel(cell.context)}</span> : null}
  </span>;
}

function Row({
  token,
  columns,
  why,
  selected,
  studio,
  mainAxis,
  contrast,
  usage,
  open,
}: {
  token: ValuesToken;
  columns: IndexedColumn[];
  why: boolean;
  selected: boolean;
  studio: boolean;
  mainAxis: string | undefined;
  contrast: ContrastCell | undefined;
  usage: number | undefined;
  open(name: string): void;
}) {
  const readLabel = usage !== undefined && usage > 0 ? `${usage} ${usage === 1 ? "read" : "reads"}` : undefined;
  return (
    <tr class={selected ? "tokens__row tokens__row--selected" : "tokens__row"} onClick={studio ? (event) => {
      if (event.target instanceof Element && !event.target.closest("a, button")) open(token.name);
    } : undefined}>
      <th scope="row" class="tokens__name">
        <button type="button" class="link-button" aria-expanded={selected} onClick={() => open(token.name)} data-token={token.name}>
          <code>{token.name}</code>
        </button>
        {token.retired ? <span class="tokens__retired">retired</span> : null}
        {isUnsaved(`token ${token.name}`) ? <span class="tokens__retired">not saved</span> : null}
        {token.layer ? (
          <span class="tokens__layer" title={`Declared in the base ${token.layer}: read-only here`}>
            {token.layer}
            <span class="visually-hidden"> (base, read-only)</span>
          </span>
        ) : null}
        {token.description ? <span class="tokens__description">{token.description}</span> : null}
      </th>
      {columns.map(({ column: c, index }) =>
        c.group !== "" && c.axis !== mainAxis && !token.varies.includes(c.axis) ? (
          <td key={c.id} class="tokens__same">
            <span aria-hidden="true">—</span>
            <span class="visually-hidden">same in every {c.axis}</span>
          </td>
        ) : (
          <td key={c.id}>
            <ValueCell value={token.values[index]} />
          </td>
        ),
      )}
      {studio && <>
        <td>{contrast ? contrastBadge(contrast) : <span aria-label="No contrast check">—</span>}</td>
        <td>{readLabel ? (
          <a href={hrefFor({ name: "usages", token: token.name })} aria-label={`${readLabel} of ${token.name}`}>
            {readLabel}
          </a>
        ) : <span aria-label={usage === undefined ? "Read count unavailable" : "No consumer reads"}>—</span>}</td>
      </>}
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
  const studio = desktop || app.host.value?.kind === "desktop";
  const { meta, error: metaError } = useMeta(studio);
  const [showEmpty, setShowEmpty] = useState(false);
  const [onlyContrastFailures, setOnlyContrastFailures] = useState(false);
  const contrastToggle = useRef<HTMLInputElement>(null);
  const [draftFiles, setDraftFiles] = useState<Files | null>(null);
  const matrixFiles = draftFiles ?? files;
  const draftContrast = useCoreCall(async () => draftFiles
    ? { files: draftFiles, cells: await getCore().matrix(draftFiles, true) }
    : null, [draftFiles]);
  const contrastAnswer = useCoreCall(() => studio ? getCore().matrix(files, true) : Promise.resolve([]), [files, studio]);
  const contrast = useMemo(() => {
    const guards = new Map<string, ContrastCell>();
    const cells = draftContrast.value?.files === draftFiles ? draftContrast.value.cells : contrastAnswer.value;
    for (const cell of cells ?? []) {
      // A check guards every token its colours come from, through their aliases, not only the pair it names.
      for (const name of new Set([cell.fg, ...(cell.reads ?? [])])) {
        const previous = guards.get(name);
        if (!previous || (previous.pass && !cell.pass) || (previous.pass === cell.pass && cell.ratio < previous.ratio)) {
          guards.set(name, cell);
        }
      }
    }
    return guards;
  }, [draftFiles, draftContrast.value, contrastAnswer.value]);
  const layout = useMemo(() => layoutAxes(meta?.axes ?? []), [meta]);
  const [selection, setSelection] = useState<Selection>({});
  const [query, setQuery] = useState("");
  const [searched, setSearched] = useState<string | null>(null);
  const [hits, setHits] = useState<{ query: string; names: string[] } | null>(null);
  const [findError, setFindError] = useState<string | null>(null);
  const [fileInput, setFileInput] = useState("");
  const [file, setFile] = useState<string | null>(null);
  const [onlyReadable, setOnlyReadable] = useState(true);
  // The sidebar's group, which the address holds: the tables narrowed to one tier's group, or null for all.
  const only = (route.name === "tokens" ? route.within : undefined) ?? null;
  const narrow = only === null ? {} : { within: only };
  const setOnly = (within: { tier: string; group?: string } | null) => {
    // A search's answer is one list across every group: picking a group leaves it.
    setQuery("");
    setSearched(null);
    navigate({ name: "tokens", ...(selected === null ? {} : { token: selected }), ...(within === null ? {} : { within }) });
  };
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

  const columns = useMemo(() => (meta ? columnsFor(layout, sel, meta.tokens, showEmpty) : []), [meta, layout, sel, showEmpty]);

  useEffect(() => {
    if (!meta) return;
    let live = true;
    const opts = file === null ? { contexts: columns.map((c) => c.context) } : { contexts: columns.map((c) => c.context), file };
    getCore()
      .values(matrixFiles, opts)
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
  }, [matrixFiles, meta, columns, file]);

  // Find follows the typing once it pauses; Return asks at once.
  useEffect(() => {
    const q = query.trim();
    const wait = setTimeout(() => setSearched(q === "" ? null : q), 200);
    return () => clearTimeout(wait);
  }, [query]);

  // The search runs again when the project changes under it.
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
    // On a narrow window the pane covers the view and may be closed over the
    // selected token: its row then shows it again, rather than deselect it.
    const isDismissed = isNarrowPane() && inspectorHasContent.peek() && paneShows() !== "inspector";
    // The inspector is the right pane's: a row shows it there.
    openPane("inspector");
    replaceRoute(selected === name && !isDismissed ? { name: "tokens", ...narrow } : { name: "tokens", token: name, ...narrow });
  }

  function close() {
    const name = inspected?.name;
    replaceRoute({ name: "tokens", ...narrow });
    if (name) {
      setTimeout(() => document.querySelector<HTMLButtonElement>(`button[data-token="${CSS.escape(name)}"]`)?.focus(), 0);
    }
  }

  const error = metaError ?? gridError;
  const why = file !== null && grid !== null && grid.result.tokens.some((t) => t.readable !== undefined);
  const rows = grid ? filterRows(grid.result.tokens, { hits: hits?.names ?? null, readable: why && onlyReadable }) : [];
  const filteredRows = onlyContrastFailures ? rows.filter((token) => contrast.get(token.name)?.pass === false) : rows;
  const all = groupRows(filteredRows);
  // A search's answer is one list, the best match first, whatever its tier.
  const sections = hits
    ? (filteredRows.length === 0 ? [] : [{ tier: MATCHES, groups: [{ name: MATCHES, heading: false, tokens: rankedRows(filteredRows, hits.names) }] }])
    : only
    ? all.filter((s) => s.tier === only.tier).map((s) => ({ ...s, groups: s.groups.filter((g) => only.group === undefined || g.name === only.group) })).filter((s) => s.groups.length > 0)
    : all;
  const visible = sections.flatMap((section) => section.groups.flatMap((group) => group.tokens));
  const total = grid?.result.tokens.length ?? 0;
  const indexedColumns = visibleColumns(grid?.columns ?? [], visible, showEmpty);
  const optionalColumns = meta ? columnsFor(layout, sel, meta.tokens, true) : [];
  const hiddenColumns = optionalColumns.length - visibleColumns(optionalColumns, visible, false).length;
  // A tier whose tokens are the same in every main-axis value shows one column for them (sectionColumns).
  const sharedColumns = grid !== null && sections.some((section) => {
    const tokens = section.groups.flatMap((group) => group.tokens);
    return sectionColumns(grid.columns, tokens, false).length < visibleColumns(grid.columns, tokens, false).length;
  });
  const canToggleColumns = hiddenColumns > 0 || sharedColumns;
  const tiers = groupRows(grid?.result.tokens ?? []);
  const inspected = selected ? grid?.result.tokens.find((t) => t.name === selected || t.path.join(".") === selected) : undefined;

  // The pane starts closed on a narrow window, where it covers the view: a
  // link to a token asks for its details, so it opens there.
  const inspectedName = inspected?.name;
  useEffect(() => {
    if (inspectedName !== undefined && isNarrowPane()) openPane("inspector");
  }, [inspectedName]);

  // A link here, or the jump box, can name a token far down the table.
  const shownRow = inspected?.name;
  useEffect(() => {
    if (shownRow === undefined) return;
    document.querySelector(`button[data-token="${CSS.escape(shownRow)}"]`)?.closest("tr")?.scrollIntoView({ block: "nearest" });
  }, [shownRow]);

  function handleShortcuts(event: KeyboardEvent) {
    if (contrastAnswer.value && matchesDesktopShortcut(event, "c")) {
      event.preventDefault();
      contrastToggle.current?.focus();
      setOnlyContrastFailures((active) => !active);
    } else if (canToggleColumns && matchesDesktopShortcut(event, "d")) {
      event.preventDefault();
      setShowEmpty((active) => !active);
    }
  }

  return (
    <main id="main" class={studio ? "view tokens tokens--studio" : "view tokens"} aria-labelledby="tokens-title"
      onKeyDown={studio ? handleShortcuts : undefined}>
      <div class="subbar">
        <h1 id="tokens-title">Tokens</h1>
        {grid ? (
          <span class="subbar__tag">
            {visible.length !== total ? `Showing ${visible.length} of ` : ""}{total} {total === 1 ? "token" : "tokens"} · {tiers.length} {tiers.length === 1 ? "tier" : "tiers"}
          </span>
        ) : null}
        <span class="toolbar__spacer" />
        {studio && contrastAnswer.value && <label class="radio">
          <input ref={contrastToggle} type="checkbox" aria-keyshortcuts="C" checked={onlyContrastFailures}
            onChange={(event) => setOnlyContrastFailures(event.currentTarget.checked)} />
          Failing contrast only
        </label>}
        {canToggleColumns && <label class="radio">
          <input type="checkbox" aria-keyshortcuts={studio ? "D" : undefined} checked={showEmpty} onChange={(event) => setShowEmpty(event.currentTarget.checked)} />
          Show every mode column
        </label>}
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
          <button type="button" class="src-row" aria-current={only === null && hits === null ? "true" : undefined} onClick={() => setOnly(null)}>
            <span class="src-row__text">All tokens</span>
            <span class="src-row__badge">{total}</span>
          </button>
          {studio && <div class="tokens-nav__tiers" role="group" aria-label="Token tiers">
            {tiers.map((tier) => <button key={tier.tier} type="button" class="button button--small"
              aria-pressed={only?.tier === tier.tier} onClick={() => setOnly(only?.tier === tier.tier ? null : { tier: tier.tier })}>
              {tierTitle(tier.tier)}
            </button>)}
          </div>}
          {tiers.map((t) => (
            <div key={t.tier} role="group" aria-labelledby={`nav-tier-${t.tier || "untiered"}`}>
              <p id={`nav-tier-${t.tier || "untiered"}`} class="src-head">
                {tierTitle(t.tier)}
              </p>
              {t.groups.map((g) => {
                const current = hits === null && only?.tier === t.tier && only.group === g.name;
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
            </div>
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

      {studio && (contrastAnswer.error || meta?.usageError) && <p class="alert" role="status">
        {contrastAnswer.error && `Contrast could not be measured: ${contrastAnswer.error}. Check project validation and reopen Tokens. `}
        {meta?.usageError && `Consumer reads could not be counted: ${meta?.usageError}. Check the configured consumer paths and reopen Tokens.`}
      </p>}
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
          {grid && visible.length === 0 ? <p class="view__note">No tokens to show.</p> : null}
          {sections.map((s) => {
            // A section drops the columns none of its own tokens varies on.
            const sectionTokens = s.groups.flatMap((g) => g.tokens);
            const columnsHere = !showEmpty ? sectionColumns(grid?.columns ?? [], sectionTokens, false) : indexedColumns;
            const shownHere = columnsHere.map(({ column }) => column);
            return (
            <section key={s.tier} class="tokens__section" aria-labelledby={`tier-${s.tier || "untiered"}`}>
              <h2 id={`tier-${s.tier || "untiered"}`} class="tokens__tier">
                {s.tier === MATCHES ? "Best matches first" : tierTitle(s.tier)}
              </h2>
              <div class="tokens__scroll">
                <table class="tokens__table" aria-labelledby={`tier-${s.tier || "untiered"}`}>
                  <Header columns={shownHere} why={why} studio={studio} />
                  {s.groups.map((g) => (
                    <tbody key={g.name}>
                      {g.heading ? (
                        <tr>
                          <th scope="rowgroup" colSpan={shownHere.length + 1 + (why ? 1 : 0) + (studio ? 2 : 0)} class="tokens__group">
                            {g.name}
                          </th>
                        </tr>
                      ) : null}
                      {g.tokens.map((t) => (
                        <Row key={t.name} token={t} columns={columnsHere} why={why} selected={t.name === inspected?.name}
                          studio={studio} mainAxis={grid?.columns[0]?.axis} contrast={contrast.get(t.name)}
                          usage={meta?.usageCounts ? meta?.usageCounts[t.name] ?? 0 : undefined} open={open} />
                      ))}
                    </tbody>
                  ))}
                </table>
              </div>
            </section>
            );
          })}
        </div>
        <InInspector>{inspected ? <TokenInspector token={inspected} close={close} studio={studio}
          contrast={repairFor(contrastAnswer.value, inspected.name, chosenContrastFix.value)}
          draft={setDraftFiles} /> : null}</InInspector>
      </div>
    </main>
  );
}
