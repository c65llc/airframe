// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import * as assert from "node:assert/strict";
import { readFileSync } from "node:fs";

import * as vscode from "vscode";

import { airframe, api, fileIn, open, rule, waitFor } from "./helpers.ts";

const snapshot = fileIn(process.env["AIRFRAME_WORKSPACE"] ?? "", "snapshot/Primitives/Value.tokens.json");
const drift = () => airframe(snapshot).filter((d) => rule(d) === "figma-drift");

describe("offline Figma snapshot diagnostics", () => {
  it("shows the native variable warning and clears it for the edited snapshot", async () => {
    await api();
    await waitFor("the Figma drift warning", () => drift().length === 1);
    const [finding] = drift();
    assert.ok(finding);
    assert.equal(finding.severity, vscode.DiagnosticSeverity.Warning);
    assert.match(finding.message, /gap.*base/);
    assert.ok(typeof finding.code === "object");
    assert.equal(finding.code.target.toString(), "https://airframe.uijig.com/rules/figma-drift/");

    const doc = await open(snapshot);
    const original = readFileSync(snapshot.fsPath, "utf8");
    const changed = original.replace('"$value":5', '"$value":4');
    assert.notEqual(changed, original);
    const editor = await vscode.window.showTextDocument(doc);
    assert.ok(await editor.edit((edit) => edit.replace(new vscode.Range(0, 0, doc.lineCount, 0), changed)));
    await waitFor("Figma drift to clear from the unsaved snapshot", () => drift().length === 0);
    assert.equal(readFileSync(snapshot.fsPath, "utf8"), original);
    await vscode.commands.executeCommand("workbench.action.files.revert");
    await waitFor("the Figma drift warning to return", () => drift().length === 1);
  });
});
