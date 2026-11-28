// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token features in VS Code, on testdata/demo. Review Focus 1: a hover
// shows the same values as `airframe show <token> --json`, for each
// appearance and density. Review Focus 2: completion offers only what the
// file may read: no component token outside its owners, never a
// primitive. And colours, go to definition, the literal quick fix and the
// Show Token command.

import * as assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

import * as vscode from "vscode";

import type { ShownToken } from "@c65llc/airframe-core";

import { APP_CSS, BUTTON_TSX, CONTENT_SWIFT, SEMANTIC } from "../../fixtures/fixtures.ts";
import { airframeHover, api, completions, fileIn, inside, label, open } from "./helpers.ts";

const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";
const cli = process.env["AIRFRAME_CLI"] ?? "";

/** show is `airframe show <name> --json` run in the workspace. */
function show(name: string): ShownToken {
  return JSON.parse(execFileSync(cli, ["show", name, "--json"], { cwd: workspace, encoding: "utf8" })) as ShownToken;
}

/** table is a hover card's value table: each row's label and its cells' values, in order. */
function table(md: string): Map<string, string[]> {
  const out = new Map<string, string[]>();
  for (const line of md.split("\n")) {
    const m = /^\| ([a-z]+) \| (.*) \|$/.exec(line);
    if (!m?.[1] || !m[2] || m[1] === "appearance") continue;
    out.set(m[1], [...m[2].matchAll(/`([^`]*)`/g)].map((x) => x[1] ?? ""));
  }
  return out;
}

/** resolved is show's value for a mode key: the resolved literal, or the value itself when it is one. */
function resolved(t: ShownToken, key: string): string | undefined {
  const v = t.values.find((x) => x.key === key);
  return v ? (v.resolved ?? v.value) : undefined;
}

const PRIMITIVE = /^(gray|blue|space)-/;

describe("token features", () => {
  before(async () => {
    await api();
  });

  it("a hover shows the values `airframe show --json` gives, per appearance (Review Focus 1)", async () => {
    const doc = await open(fileIn(workspace, APP_CSS));
    for (const name of ["surface", "ink", "accent"]) {
      const md = await airframeHover(doc.uri, inside(doc, `--${name})`, 3));
      assert.ok(md, `a hover on --${name}`);
      assert.match(md.value, new RegExp(`\\*\\*${name.replace("-", "\\\\-")}\\*\\*`));
      const shown = show(name);
      const rows = table(md.value);
      assert.deepEqual(rows.get("light"), [resolved(shown, "default")], name);
      assert.deepEqual(rows.get("dark"), [resolved(shown, "appearance:dark")], name);
      assert.match(md.value, /!\[\]\(data:image\/svg\+xml;base64,/, "a swatch");
      assert.equal(md.isTrusted, false);
    }
  });

  it("and per density, in columns, for a token that varies on it (Review Focus 1)", async () => {
    const doc = await open(fileIn(workspace, APP_CSS));
    const md = await airframeHover(doc.uri, inside(doc, "--gap)", 3));
    assert.ok(md);
    assert.match(md.value, /\| appearance \| density=compact \| density=standard \|/);
    const shown = show("gap");
    const want = [resolved(shown, "density:compact"), resolved(shown, "default")];
    assert.deepEqual(table(md.value).get("light"), want);
    assert.deepEqual(table(md.value).get("dark"), want);
  });

  it("hovers a Swift reference too, and goes to the token's declaration", async () => {
    const doc = await open(fileIn(workspace, CONTENT_SWIFT));
    const pos = inside(doc, "DesignTokens.surface", 14);
    const md = await airframeHover(doc.uri, pos);
    assert.ok(md);
    assert.deepEqual(table(md.value).get("dark"), [resolved(show("surface"), "appearance:dark")]);

    const locs = await vscode.commands.executeCommand<(vscode.Location | vscode.LocationLink)[]>("vscode.executeDefinitionProvider", doc.uri, pos);
    const loc = locs.find((l): l is vscode.Location => "uri" in l && l.uri.path.endsWith(SEMANTIC));
    assert.ok(loc, "a definition in the token file");
    const line = readFileSync(loc.uri.fsPath, "utf8").split("\n")[loc.range.start.line] ?? "";
    assert.match(line, /"surface": \{/);
  });

  it("completion offers what the file may read: no component token outside its owners, no primitive (Review Focus 2)", async () => {
    const doc = await open(fileIn(workspace, APP_CSS));
    const editor = await vscode.window.showTextDocument(doc);
    const end = doc.lineAt(doc.lineCount - 1).range.end;
    assert.ok(await editor.edit((e) => e.insert(end, "\n.y { color: var(--")));
    const pos = doc.lineAt(doc.lineCount - 1).range.end;
    const names = (await completions(doc.uri, pos, "-")).map(label);
    for (const want of ["surface", "ink", "ink-faint", "accent", "gap"]) assert.ok(names.includes(want), `${want} in ${names.join(", ")}`);
    assert.ok(!names.includes("button-bg"), "button-bg is the button's, and app.css is not its owner");
    assert.ok(!names.some((n) => PRIMITIVE.test(n)), `no primitive: ${names.join(", ")}`);

    const item = (await completions(doc.uri, pos, "-")).find((i) => label(i) === "surface");
    assert.equal(item?.insertText, "var(--surface)");
    assert.match(item?.detail ?? "", /^semantic · oklch\(/);
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");

    // The button's own file is offered its tokens; a Swift file, as Swift spells them.
    const button = await open(fileIn(workspace, BUTTON_TSX));
    const at = inside(button, "var(--button-bg", 6);
    assert.ok((await completions(button.uri, at, "-")).map(label).includes("button-bg"));
    const swift = await open(fileIn(workspace, CONTENT_SWIFT));
    const sPos = inside(swift, "DesignTokens.ink", 13);
    const sItems = await completions(swift.uri, sPos, ".");
    assert.equal(sItems.find((i) => label(i) === "ink")?.insertText, "DesignTokens.ink");
    assert.ok(!sItems.map(label).includes("button-bg"));
  });

  it("puts a swatch on each colour reference, and none on a dimension", async () => {
    const doc = await open(fileIn(workspace, APP_CSS));
    const colours = await vscode.commands.executeCommand<vscode.ColorInformation[]>("vscode.executeDocumentColorProvider", doc.uri);
    const lines = colours.map((c) => doc.lineAt(c.range.start.line).text);
    for (const name of ["--ink)", "--surface)", "--accent)", "--ink-faint)"]) assert.ok(lines.some((l) => l.includes(name)), name);
    assert.ok(!lines.some((l) => l.includes("--gap")));
  });

  it("offers to replace a selected literal with the token it equals, editing only the open document", async () => {
    const uri = fileIn(workspace, APP_CSS);
    const disk = readFileSync(uri.fsPath, "utf8");
    const value = resolved(show("accent"), "default") ?? "";
    const doc = await open(uri);
    const editor = await vscode.window.showTextDocument(doc);
    assert.ok(await editor.edit((e) => e.insert(new vscode.Position(0, 0), `.lit { border-color: ${value}; }\n`)));
    const range = new vscode.Range(0, ".lit { border-color: ".length, 0, ".lit { border-color: ".length + value.length);
    const actions = await vscode.commands.executeCommand<vscode.CodeAction[]>("vscode.executeCodeActionProvider", uri, range);
    const fix = actions.find((a) => a.title === "Replace with token accent (var(--accent))");
    assert.ok(fix?.edit, actions.map((a) => a.title).join(" | "));
    assert.ok(await vscode.workspace.applyEdit(fix.edit));
    assert.equal(doc.lineAt(0).text, ".lit { border-color: var(--accent); }");
    assert.equal(readFileSync(uri.fsPath, "utf8"), disk, "nothing written to disk");
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
  });

  it("Show Token opens the token as `airframe show --json` prints it", async () => {
    await vscode.commands.executeCommand("airframe.showToken", "gap");
    const text = vscode.window.activeTextEditor?.document.getText() ?? "";
    const got = JSON.parse(text) as ShownToken & { recordVersion?: string };
    delete got.recordVersion;
    assert.deepEqual(got, show("gap"));
  });
});
