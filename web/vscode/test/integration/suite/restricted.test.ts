// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Review Focus 5: in Restricted Mode (the workspace untrusted) the
// extension still activates and every feature works read-only, and
// nothing is written: every file of the workspace is byte for byte what
// it was. The token panel opens and Apply works there too: its edit
// leaves the files changed in the editor, unsaved, so the disk is still
// as it was.

import * as assert from "node:assert/strict";

import * as vscode from "vscode";

import { APP_CSS, SEMANTIC } from "../../fixtures/fixtures.ts";
import { airframe, airframeHover, api, completions, fileIn, inside, label, open, rule, snapshot, waitFor } from "./helpers.ts";

const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";
const css = fileIn(workspace, APP_CSS);
const semantic = fileIn(workspace, SEMANTIC);

describe("Restricted Mode (Review Focus 5)", () => {
  let before: Record<string, string>;

  it("the workspace is untrusted, and the extension activates anyway", async () => {
    before = snapshot(workspace);
    assert.equal(vscode.workspace.isTrusted, false);
    const airframeApi = await api();
    assert.equal(airframeApi.projects.all().length, 1);
  });

  it("lints, and lints the unsaved buffer", async () => {
    await waitFor("the demo's contrast findings", () => airframe(semantic).some((d) => rule(d) === "contrast-below"));
    const doc = await open(css);
    const editor = await vscode.window.showTextDocument(doc);
    assert.ok(await editor.edit((e) => e.replace(doc.lineAt(1).range, "  color: var(--inky);")));
    await waitFor("reference-undeclared", () => airframe(css).some((d) => rule(d) === "reference-undeclared"));
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
    await waitFor("reference-undeclared to clear", () => airframe(css).length === 0);
  });

  it("hovers, completes, colours and goes to definition, read-only", async () => {
    const doc = await open(css);
    const md = await airframeHover(doc.uri, inside(doc, "--surface)", 3));
    assert.ok(md?.value.includes("Airframe token **surface**"));
    const end = doc.lineAt(doc.lineCount - 1).range.end;
    const editor = await vscode.window.showTextDocument(doc);
    assert.ok(await editor.edit((e) => e.insert(end, "\n.y { color: var(--")));
    const names = (await completions(doc.uri, doc.lineAt(doc.lineCount - 1).range.end, "-")).map(label);
    assert.ok(names.includes("surface"));
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
    const again = await open(css);
    const colours = await vscode.commands.executeCommand<vscode.ColorInformation[]>("vscode.executeDocumentColorProvider", again.uri);
    assert.ok(colours.length > 0);
    const defs = await vscode.commands.executeCommand<vscode.Location[]>("vscode.executeDefinitionProvider", again.uri, inside(again, "--ink)", 3));
    assert.ok(defs.length > 0);
  });

  it("opens the token panel, and Apply leaves the edit unsaved", async () => {
    const airframeApi = await api();
    await vscode.window.showTextDocument(css, { viewColumn: vscode.ViewColumn.One });
    await vscode.commands.executeCommand("airframe.showTokens");
    const panel = airframeApi.tokenPanel();
    assert.ok(panel, "no token panel");
    await waitFor("the panel's tokens", () => panel.testStatus?.text.includes("accent") === true);
    panel.testPreview("accent", { $value: '"{blue.300}"' });
    await waitFor("the preview", () => panel.testStatus?.preview === true);
    panel.testApply();
    await waitFor("the applied status", () => panel.testStatus?.status.startsWith("Applied: changed ") === true);
    const doc = vscode.workspace.textDocuments.find((d) => d.uri.toString() === semantic.toString());
    assert.ok(doc?.isDirty, "the token file is not changed in the editor");
    assert.match(doc.getText(), /"accent": \{\s*"\$type": "color",\s*"\$value": "\{blue\.300\}"/);
  });

  after(() => {
    assert.deepEqual(snapshot(workspace), before, "nothing in the workspace was written");
  });
});
