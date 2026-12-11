// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A token's hover card. Every string in it that comes from the project (a
// token's name, value, description, component, ruling) is project text,
// which a hostile repository controls, so the card is untrusted Markdown
// (isTrusted false, no HTML) and every such string goes in escaped. The
// links that run a command, Usages and Open in the token panel, are a
// second Markdown string the extension writes whole, trusted for those two
// commands only, with the token name inside their percent-encoded JSON
// argument, never rendered.

import * as vscode from "vscode";

import type { Component, ValuesToken } from "@c65llc/airframe-core";

import { rowsOf } from "./model.ts";
import type { Model } from "./model.ts";

/** The command the card's Usages link runs. */
export const USAGES_COMMAND = "airframe.usages";
/** The command the card's token panel link runs (commands.ts's SHOW_TOKENS). */
export const SHOW_TOKENS_COMMAND = "airframe.showTokens";

/** Where a rule's page may be: the finding's docs URL is linked only when it is one of these. */
const DOCS_ORIGIN = "https://airframe.uijig.com/";

/** A hex colour as the core writes it: #rrggbb or #rrggbbaa. */
const HEX = /^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$/;

/**
 * escape is s as Markdown shows it literally: every character Markdown or
 * a table gives meaning to is backslash-escaped, "<" and ">" too (so no
 * tag or autolink forms), and line breaks become spaces, so text stays in
 * its cell or line.
 */
export function escape(s: string): string {
  return s.replace(/[\r\n]+/g, " ").replace(/[\\`*_{}[\]()#+\-.!|~<>&:"']/g, "\\$&");
}

/**
 * swatch is a Markdown image of a square filled with hex, as a data: URI
 * SVG, or "" when hex is not a hex colour. The SVG holds nothing but the
 * checked hex.
 */
export function swatch(hex: string | undefined): string {
  if (hex === undefined || !HEX.test(hex)) return "";
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12"><rect width="12" height="12" rx="2" fill="${hex}" stroke="#8888" /></svg>`;
  return `![](data:image/svg+xml;base64,${Buffer.from(svg).toString("base64")}) `;
}

/** A finding on the reference: its rule and its page. */
export interface Finding {
  rule: string;
  docs: string | undefined;
}

/**
 * card is token t's hover: its name and tier, a table of its value per
 * appearance (rows) and density (columns, when it varies on density),
 * each colour with a swatch, its owning component with that component's
 * ruling and status, its description, and the rule page of each finding
 * on the reference. Untrusted: see the file comment.
 */
export function card(model: Model, t: ValuesToken, findings: Finding[]): vscode.MarkdownString {
  const md = new vscode.MarkdownString();
  md.isTrusted = false;
  md.supportHtml = false;
  md.supportThemeIcons = false;
  md.appendMarkdown(`Airframe token **${escape(t.name)}**`);
  md.appendMarkdown(` · ${escape(t.tier || "no tier")} · ${escape(t.type)}`);
  if (t.retired) md.appendMarkdown(" · **retired**");
  md.appendMarkdown("\n\n");

  const { columns, rows } = rowsOf(model, t);
  const main = model.grid.main?.name ?? "";
  md.appendMarkdown(`| ${escape(main)} | ${columns.map((c) => escape(c === "" ? "value" : c)).join(" | ")} |\n`);
  md.appendMarkdown(`|${" --- |".repeat(columns.length + 1)}\n`);
  for (const r of rows) {
    const cells = r.cells.map((c) => (c.error !== undefined ? `*${escape(c.error)}*` : `${swatch(c.hex)}\`${c.value.replace(/[`|\r\n]/g, " ")}\``));
    md.appendMarkdown(`| ${escape(r.row || "—")} | ${cells.join(" | ")} |\n`);
  }
  md.appendMarkdown("\n");

  const owner = t.component ? model.components.get(t.component) : undefined;
  if (t.component) md.appendMarkdown(`Owner: ${ownerLine(t.component, owner)}\n\n`);
  if (t.description) md.appendMarkdown(`${escape(t.description)}\n\n`);
  const pages = findings.filter((f) => f.docs?.startsWith(DOCS_ORIGIN));
  if (pages.length > 0) {
    md.appendMarkdown(pages.map((f) => `[${escape(f.rule)}](${encodeURI(f.docs ?? "")})`).join(" · "));
    md.appendMarkdown("\n\n");
  }
  return md;
}

/** ownerLine is the component, each of its rulings and their statuses, escaped. */
function ownerLine(id: string, c: Component | undefined): string {
  if (!c) return `${escape(id)} (no component file)`;
  const name = c.noun ? `${escape(c.noun)} (${escape(c.id)})` : escape(c.id);
  const rulings = c.rulings.filter((r) => r.ref);
  if (rulings.length === 0) return `${name}, no ruling`;
  const each = rulings.map((r) => {
    const superseded = r.supersededBy ? `, superseded by ${escape(r.supersededBy)}` : "";
    return `${escape(r.ref)} (${escape(r.status || "unknown")}${superseded})`;
  });
  return `${name}, ${rulings.length === 1 ? "ruling" : "rulings"} ${each.join(", ")}`;
}

/**
 * links is the card's command links, Usages and Open in the token panel,
 * trusted for those two commands only: their only text is the
 * extension's, and the token name travels inside the percent-encoded JSON
 * argument.
 */
export function links(token: string): vscode.MarkdownString {
  const md = new vscode.MarkdownString();
  md.isTrusted = { enabledCommands: [USAGES_COMMAND, SHOW_TOKENS_COMMAND] };
  md.supportHtml = false;
  const arg = encodeURIComponent(JSON.stringify([token]));
  md.appendMarkdown(`[Usages](command:${USAGES_COMMAND}?${arg}) · [Open in the token panel](command:${SHOW_TOKENS_COMMAND}?${arg})`);
  return md;
}
