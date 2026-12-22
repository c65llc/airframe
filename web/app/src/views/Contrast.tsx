// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The contrast matrix (#/contrast): every declared contrast pair (fg on
// bg, or on a stack of layers, named from the top down) in each of its
// contexts, appearance by accent value, from the core's
// matrix, which shares lint's own evaluation. Each cell gives the ratio,
// the minimum, and pass or fail in words and an icon. Filters keep the
// failing cells only, or one invariant.

import { Fragment } from "preact";
import { useState } from "preact/hooks";
import type { ContrastCell } from "@c65llc/airframe-core";

import { chosenContrastFix } from "../contrast/fix.ts";
import { contrastColumns, contrastRows, filterContrast, invariantsOf, minText } from "../contrast/matrix.ts";
import type { ContrastColumn } from "../contrast/matrix.ts";
import { SectionNav } from "../components/SectionNav.tsx";
import { getCore } from "../core.ts";
import { isUnsaved } from "../drafts.ts";
import { hrefFor, navigate, routeAvailable } from "../router.ts";
import { openPane } from "../shell.ts";
import { app, desktop } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import "./inventory.css";

function Head({ columns }: { columns: ContrastColumn[] }) {
  const groups: { name: string; span: number }[] = [];
  for (const c of columns) {
    const last = groups[groups.length - 1];
    if (last && last.name === c.group) last.span++;
    else groups.push({ name: c.group, span: 1 });
  }
  const grouped = columns.some((c) => c.group !== "");
  return (
    <thead>
      {grouped ? (
        <tr>
          <th scope="col" rowSpan={2}>
            Pair
          </th>
          {groups.map((g, i) => (
            <th key={`${g.name}:${i}`} scope="colgroup" colSpan={g.span}>
              {g.name || "every accent"}
            </th>
          ))}
        </tr>
      ) : null}
      <tr>
        {grouped ? null : <th scope="col">Pair</th>}
        {columns.map((c) => (
          <th key={c.key} scope="col">
            {c.label}
            {grouped ? <span class="visually-hidden">{c.group ? `, ${c.group}` : ""}</span> : null}
          </th>
        ))}
      </tr>
    </thead>
  );
}

/**
 * FixLink is a failing cell's way to a fix: in the studio, the foreground
 * token's inspector, which offers the nearest passing value the core
 * found for this cell (its invariant and context ride along in
 * chosenContrastFix); elsewhere, the token's editor, which lists the
 * checks the colour is in and offers the passing value.
 */
export function FixLink({ cell, studio }: { cell: ContrastCell; studio: boolean }) {
  if (studio && cell.repair) {
    return (
      <a class="contrast__fix" href={hrefFor({ name: "tokens", token: cell.fg })}
        onClick={() => {
          chosenContrastFix.value = { invariant: cell.invariant, fg: cell.fg, bg: cell.bg, context: cell.context };
          // The repair is offered in the inspector: show it even if the pane was closed or on the Agent tab.
          openPane("inspector");
        }}
        aria-label={`Fix: ${cell.repair.ratioText}, a suggested value for ${cell.fg}`}>
        Fix: {cell.repair.ratioText}
      </a>
    );
  }
  // What the editor will offer, in its words: another token to use where one passes, else the nearest passing colour.
  const offer = cell.repair?.alias ? `Fix with ${cell.repair.alias.token}: ${cell.repair.alias.ratioText}` : cell.repair ? `Fix: ${cell.repair.ratioText}` : undefined;
  if (!routeAvailable("tokenEdit")) return null;
  return (
    <a class="contrast__fix" href={hrefFor({ name: "tokenEdit", token: cell.fg })}
      aria-label={offer ? `${offer}, a suggested value for ${cell.fg}` : `Edit ${cell.fg} to raise its contrast`}>
      {offer ?? `Edit ${cell.fg}`}
    </a>
  );
}

export function Contrast() {
  const files = app.files.value;
  const studio = desktop || app.host.value?.kind === "desktop";
  // Each failing cell's nearest passing value: the studio's token inspector and the browser's token editor offer it.
  // Not in the VS Code panel, which refuses matrix with any argument beyond the files (vscode-messages.ts).
  const repairs = app.host.value?.kind !== "vscode";
  const { value: cells, error } = useCoreCall(() => repairs ? getCore().matrix(files, true) : getCore().matrix(files), [files, repairs]);
  const rules = useCoreCall(() => getCore().contrastRules(files), [files]);
  const [failingOnly, setFailingOnly] = useState(false);
  const [invariant, setInvariant] = useState("");

  const all = cells ?? [];
  const invariants = invariantsOf(all);
  const kept = filterContrast(all, { failingOnly, invariant: invariants.includes(invariant) ? invariant : "" });
  const columns = contrastColumns(kept);
  const rows = contrastRows(kept);
  const failing = all.filter((c) => !c.pass).length;

  return (
    <main id="main" class="view inventory" aria-labelledby="contrast-title">
      <h1 id="contrast-title">Contrast</h1>
      {routeAvailable("contrastEdit") ? <div class="inventory__actions">
        <button type="button" class="button" disabled={Boolean(rules.error)} onClick={() => navigate({ name: "contrastEdit" })}>New contrast rule</button>
      </div> : null}
      {rules.error ? <p class="alert" role="alert">{rules.error} Reload the project and retry.</p> : null}
      {rules.value ? <SectionNav label="Contrast rules" empty="No rules yet." items={rules.value.map((rule) => {
        const failed = all.filter((cell) => cell.invariant === rule.id && !cell.pass).length;
        const item = { key: rule.id, label: rule.id, sub: cells ? (failed === 0 ? "Passes" : `${failed} failing`) : "", current: rule.id === invariant };
        // The matrix is below: a rule here narrows it, and the same rule again shows every pair.
        return { ...item, unsaved: isUnsaved(`contrast rule ${rule.id}`), onSelect: () => setInvariant(invariant === rule.id ? "" : rule.id) };
      })} /> : null}
      {rules.error ? null : error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : !cells ? (
        <p class="view__note">Measuring…</p>
      ) : all.length === 0 ? (
        <p class="view__note">
          {rules.value?.length ? "These rules currently produce no measured cells. Open a rule to review its fields, or check Lint." : "The project declares no contrast invariants. Create a rule to measure its colors across the chosen contexts."}
        </p>
      ) : (
        <>
          <p class="view__note" role="status">
            {all.length} {all.length === 1 ? "check" : "checks"} measured, {failing} failing.
          </p>
          <form class="inventory__filters" aria-label="Filter the matrix" onSubmit={(e) => e.preventDefault()}>
            <label class="radio">
              <input type="checkbox" checked={failingOnly} onChange={(e) => setFailingOnly(e.currentTarget.checked)} /> Failing checks
              only
            </label>
            <label class="field">
              <span>Rule</span>
              <select value={invariant} onChange={(e) => setInvariant(e.currentTarget.value)}>
                <option value="">All rules</option>
                {invariants.map((id) => (
                  <option key={id} value={id}>
                    {id}
                  </option>
                ))}
              </select>
            </label>
          </form>
          {rows.length === 0 ? (
            <p class="view__note">No checks match: every check shown passes.</p>
          ) : (
            <div class="inventory__scroll" tabIndex={0} role="group" aria-label="Contrast matrix">
              <table class="inventory__table contrast__table">
                <caption class="visually-hidden">Contrast ratio of each declared pair in each context</caption>
                <Head columns={columns} />
                <tbody>
                  {rows.map((r) => (
                    <tr key={r.id}>
                      <th scope="row">
                        <a href={hrefFor({ name: "tokens", token: r.fg })}>
                          <code>{r.fg}</code>
                        </a>{" "}
                        on{" "}
                        {r.on.map((layer, i) => (
                          <Fragment key={`${i}:${layer}`}>
                            {i > 0 ? " over " : null}
                            <a href={hrefFor({ name: "tokens", token: layer })}>
                              <code>{layer}</code>
                            </a>
                          </Fragment>
                        ))}
                        <span class="inventory__sub">{r.invariant}</span>
                      </th>
                      {columns.map((c) => {
                        const cell = r.cells.get(c.key);
                        if (!cell) {
                          return (
                            <td key={c.key} class="contrast__none">
                              <span aria-hidden="true">—</span>
                              <span class="visually-hidden">not checked here</span>
                            </td>
                          );
                        }
                        if (cell.problem) {
                          return (
                            <td key={c.key} class="contrast__cell contrast__cell--fail">
                              <span class="contrast__verdict">
                                <span aria-hidden="true">✗</span> fail
                              </span>
                              <span class="contrast__min">{cell.problem}</span>
                            </td>
                          );
                        }
                        return (
                          <td key={c.key} class={cell.pass ? "contrast__cell contrast__cell--pass" : "contrast__cell contrast__cell--fail"}>
                            <span class="contrast__ratio">{cell.ratioText}</span>
                            <span class="contrast__verdict">
                              <span aria-hidden="true">{cell.pass ? "✓" : "✗"}</span> {cell.pass ? "pass" : "fail"}
                            </span>
                            <span class="contrast__min">min {minText(cell.min)}</span>
                            {cell.composite ? <span class="contrast__min">on {cell.composite}</span> : null}
                            {cell.pass ? null : <FixLink cell={cell} studio={studio} />}
                          </td>
                        );
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
      {!rules.error && rules.value && rules.value.length > 0 ? <section aria-label="Contrast rules">
        <h2>Rules</h2>
        <ul>{rules.value.map(rule => <li key={rule.id}>
          {routeAvailable("contrastEdit") ? <a href={hrefFor({ name: "contrastEdit", rule: rule.id })} aria-label={`${rule.inherited ? "Inspect" : "Edit"} contrast rule ${rule.id}`}>{rule.id}</a> : <code>{rule.id}</code>}
          <span class="inventory__sub"> — {rule.file}{rule.inherited ? " (inherited; read-only)" : ""}</span>
        </li>)}</ul>
      </section> : null}
    </main>
  );
}
