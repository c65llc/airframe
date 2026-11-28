// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Lint as you type, ported from Gantry's suite. Diagnostics follow the
// editor's text, not the file on disk: an undeclared var() typed into an
// unsaved stylesheet is a finding on its line, linked to its rule page,
// and reverting clears it. Review Focus 3: a token renamed in an unsaved
// token file makes the references to it reference-undeclared before save,
// in every consumer file that reads it.

import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";

import * as vscode from "vscode";

import { APP_CSS, CONTENT_SWIFT, SEMANTIC } from "../../fixtures/fixtures.ts";
import { airframe, api, fileIn, open, rule, waitFor } from "./helpers.ts";

const UNDECLARED = "reference-undeclared";
const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";
const css = fileIn(workspace, APP_CSS);
const swift = fileIn(workspace, CONTENT_SWIFT);
const semantic = fileIn(workspace, SEMANTIC);

const undeclared = (uri: vscode.Uri) => airframe(uri).filter((d) => rule(d) === UNDECLARED);

/** replaceAll replaces doc's whole text in its editor, unsaved. */
async function replaceAll(doc: vscode.TextDocument, text: string): Promise<void> {
  const editor = await vscode.window.showTextDocument(doc);
  const whole = new vscode.Range(0, 0, doc.lineCount, 0);
  assert.ok(await editor.edit((e) => e.replace(whole, text)));
  assert.ok(doc.isDirty);
}

describe("diagnostics as you type", () => {
  before(async () => {
    await api();
  });

  it("starts with the demo's findings: none on its consumer files", async () => {
    await waitFor("the demo's contrast findings", () => airframe(semantic).some((d) => rule(d) === "contrast-below"));
    assert.deepEqual(airframe(css), []);
    assert.deepEqual(airframe(swift), []);
  });

  it("an undeclared var() typed into the unsaved buffer is a finding on its line, linked to its rule page", async () => {
    const disk = readFileSync(css.fsPath, "utf8");
    const doc = await open(css);
    await replaceAll(doc, doc.getText().replace("var(--ink);", "var(--inky);"));
    const took = await waitFor(UNDECLARED, () => undeclared(css).length > 0);
    console.log(`      reference-undeclared appeared ${took} ms after the edit`);

    const d = undeclared(css)[0];
    assert.ok(d);
    assert.equal(d.severity, vscode.DiagnosticSeverity.Error);
    assert.equal(d.range.start.line, 1);
    assert.equal(doc.getText(d.range).startsWith("--inky"), true, doc.getText(d.range));
    assert.ok(typeof d.code === "object");
    assert.equal(d.code.target.toString(), "https://airframe.c65llc.com/rules/reference-undeclared/");
    assert.equal(readFileSync(css.fsPath, "utf8"), disk, "the disk is untouched");

    await vscode.commands.executeCommand("workbench.action.files.revert");
    await waitFor(`${UNDECLARED} to clear`, () => undeclared(css).length === 0);
  });

  it("a token renamed in the unsaved token file makes its references undeclared, before save (Review Focus 3)", async () => {
    const disk = readFileSync(semantic.fsPath, "utf8");
    const doc = await open(semantic);
    await replaceAll(doc, doc.getText().replace('"ink": {', '"ink-renamed": {'));
    await waitFor("ink undeclared in the stylesheet", () => undeclared(css).some((d) => d.message.startsWith("--ink is not a token")));
    await waitFor("ink undeclared in the Swift file", () => undeclared(swift).some((d) => d.message.startsWith("DesignTokens.ink:")));
    assert.equal(readFileSync(semantic.fsPath, "utf8"), disk, "not saved");

    // Closing without saving puts the findings back to the disk's.
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
    await waitFor("the references to resolve again", () => undeclared(css).length === 0 && undeclared(swift).length === 0);
  });
});
