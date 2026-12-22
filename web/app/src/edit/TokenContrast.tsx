// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What a colour's edit does to contrast, under its value: every declared
// pair the token is in, or that the edit changes, with the ratio it would
// have, the least it needs and what it is now. A pair that fails offers the
// nearest passing token to alias, or, for a token that holds its own colour,
// the nearest passing lightness.

import type { ContrastCell, Files } from "@c65llc/airframe-core";

import { minText } from "../contrast/matrix.ts";
import { getCore } from "../core.ts";
import { hrefFor, routeAvailable } from "../router.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import type { HeadingLevel } from "./EditPage.tsx";

const cellKey = (cell: ContrastCell): string => [cell.invariant, cell.fg, cell.bg, cell.context].join("\n");

/** relevantCells is the cells of next that read token, itself or through an alias, or whose ratio differs from before, failing ones first. */
export function relevantCells(token: string, before: readonly ContrastCell[], next: readonly ContrastCell[]): { cell: ContrastCell; was: ContrastCell | undefined }[] {
  const old = new Map(before.map((cell) => [cellKey(cell), cell]));
  return next
    .map((cell) => ({ cell, was: old.get(cellKey(cell)) }))
    .filter(({ cell, was }) => cell.fg === token || cell.bg === token || (cell.stack?.includes(token) ?? false) || (cell.reads?.includes(token) ?? false) || (was !== undefined && was.ratioText !== cell.ratioText))
    .sort((a, b) => Number(a.cell.pass) - Number(b.cell.pass));
}

interface Props {
  token: string;
  /** Its tier: a semantic token takes an alias, not a colour of its own. */
  tier: string;
  /** The files as the draft would leave them, or null for the files as they are. */
  proposed: Files | null;
  /** The level of its heading. */
  headings?: HeadingLevel;
  /** Puts a passing colour in the field for the mode key a repair names ("" for the base value). */
  use(modeKey: string, value: string): void;
}

export function TokenContrast({ token, tier, proposed, use, headings: Heading = "h3" }: Props) {
  const files = app.files.value;
  // The VS Code panel's core gives no repairs: it refuses matrix with a second argument (vscode-messages.ts).
  const repairs = app.host.value?.kind !== "vscode";
  const measure = (at: Files) => repairs ? getCore().matrix(at, true) : getCore().matrix(at);
  const now = useCoreCall(() => measure(files), [files, repairs]);
  const next = useCoreCall(() => measure(proposed ?? files), [proposed ?? files, repairs]);
  if (now.error || next.error) return <p class="view__note">Contrast could not be measured: {now.error ?? next.error}</p>;
  if (!now.value || !next.value) return <p class="view__note">Measuring contrast…</p>;
  const rows = relevantCells(token, now.value, next.value);
  if (rows.length === 0 && !repairs) {
    return <p class="view__note">No contrast rule names this colour. One may still check a colour that aliases it: run Lint to see.</p>;
  }
  if (rows.length === 0) {
    return <p class="view__note">No contrast rule checks this colour. {routeAvailable("contrastEdit") ? <a href={hrefFor({ name: "contrastEdit" })}>Add a contrast rule</a> : null}</p>;
  }
  const failing = rows.filter(({ cell }) => !cell.pass).length;
  return (
    <section class="token-contrast" aria-label="Contrast">
      <Heading class="token-contrast__title">Contrast</Heading>
      <p class="view__note" role="status">{failing === 0 ? `All ${rows.length} checks pass.` : `${failing} of ${rows.length} checks fail.`}</p>
      <div class="inventory__scroll">
        <table class="inventory__table">
          <caption class="visually-hidden">Contrast checks this colour affects</caption>
          <thead><tr><th scope="col">Pair</th><th scope="col">Where</th><th scope="col">Ratio</th><th scope="col">Needs</th><th scope="col">Fix</th></tr></thead>
          <tbody>
            {rows.map(({ cell, was }) => {
              const repair = cell.fg === token && !cell.pass ? cell.repair : undefined;
              const target = repair?.target && repair.target !== token ? repair.target : undefined;
              return (
                <tr key={cellKey(cell)}>
                  <th scope="row"><code>{cell.fg}</code> on <code>{cell.bg}</code></th>
                  <td>{cell.context.split("+").map((part) => part.slice(part.indexOf(":") + 1)).join(", ") || "everywhere"}</td>
                  <td>
                    <span aria-hidden="true">{cell.pass ? "✓" : "✗"}</span> {cell.problem ?? cell.ratioText} {cell.pass ? "passes" : "fails"}
                    {was && was.ratioText !== cell.ratioText ? <span class="inventory__sub">was {was.ratioText}</span> : null}
                  </td>
                  <td>{minText(cell.min)}</td>
                  <td>
                    {repair?.alias ? (
                      <button type="button" class="button button--small" onClick={() => use(repair.modeKey, JSON.stringify(`{${repair.alias?.path ?? ""}}`))}>
                        Use {repair.alias.token}: {repair.alias.ratioText}
                      </button>
                    ) : repair ? (
                      <>
                        <button type="button" class="button button--small" onClick={() => use(repair.modeKey, JSON.stringify({
                          colorSpace: "oklch", components: [repair.lightness, repair.chroma, repair.hue], ...(repair.alpha === 1 ? {} : { alpha: repair.alpha }),
                        }))}>
                          <span class="token-contrast__swatch" aria-hidden="true" style={{ backgroundColor: `oklch(${repair.lightness} ${repair.chroma} ${repair.hue} / ${repair.alpha})` }} />
                          Use a passing colour: {repair.ratioText}
                        </button>
                        {tier === "semantic" ? <span class="inventory__sub">No primitive passes here, and a colour written into a semantic token is a lint error. Add a primitive with this colour and alias it.</span> : null}
                        {target ? <span class="inventory__sub">This replaces the alias here only. To keep it, <a href={hrefFor({ name: "tokenEdit", token: target })}>change {target}</a> instead.</span> : null}
                      </>
                    ) : cell.pass ? null : cell.fg !== token && routeAvailable("tokenEdit") ? <a href={hrefFor({ name: "tokenEdit", token: cell.fg })}>Edit {cell.fg}</a> : "No passing lightness; change the hue or the background"}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  );
}
