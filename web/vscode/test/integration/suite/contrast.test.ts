// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import * as assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import * as vscode from "vscode";
import type { EditResult } from "@c65llc/airframe-core";
import type { AirframeApi } from "../../../src/extension.ts";
import { api, fileIn, snapshot, waitFor } from "./helpers.ts";

const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";
const source = "design-system/invariants.yaml";
const id = "native-café";

describe("native contrast authoring", () => {
  let airframe: AirframeApi;
  let next = 4_000_000;
  let axes: string[];
  let contextCount: number;
  let originalRules: Awaited<ReturnType<typeof rules>>;
  const expectedFields = (min: number) => ({fg: "ink", bg: "surface", min, forEach: axes});
  const assertOriginalRules = async () => {
    const current = await rules();
    for (const original of originalRules) assert.deepEqual(current.find(rule => rule.id === original.id), original);
  };
  const panel = () => {
    const value = airframe.tokenPanel();
    assert.ok(value, "No native contrast panel is open");
    return value;
  };
  const project = () => {
    const value = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml"));
    assert.ok(value, "No native contrast project is open");
    return value;
  };
  const disk = () => readFileSync(fileIn(workspace, source).fsPath, "utf8");
  const rules = async () => project().core.contrastRules(await airframe.projects.files(project()));
  const ask = (request: Record<string, unknown>) => panel().testRequest({...request, id: next++});
  const preview = async (rule: string | undefined, fields: Parameters<ReturnType<typeof panel>["testContrastPreview"]>[1], expectedDiff?: string) => {
    const normalized = (text: string) => text.replace(/\s+/g, " ").trim();
    panel().testContrastPreview(rule, fields);
    await waitFor("native contrast Preview", () => {
      const status = panel().testStatus;
      return status?.preview === true && (expectedDiff === undefined || normalized(status.text).includes(normalized(expectedDiff)));
    });
    assert.equal(panel().testStatus?.canApply, true, JSON.stringify(panel().testStatus));
  };
  const apply = async (newId: string) => {
    panel().testApply();
    try {
      await waitFor("native contrast Apply", () => panel().testStatus?.route === `#/contrast/${encodeURIComponent(newId)}/edit` && panel().testStatus?.preview === false);
    } catch (cause) {
      throw new Error(`Native contrast Apply did not complete: ${JSON.stringify(panel().testStatus)}`, {cause});
    }
    const doc = await vscode.workspace.openTextDocument(fileIn(workspace, source));
    assert.equal(doc.isDirty, true);
    return doc;
  };
  const saveOwned = async () => {
    // VS Code normalizes Windows drive-letter casing independently of the fixture path.
    const document = await vscode.workspace.openTextDocument(fileIn(workspace, source));
    assert.ok(document.isDirty, "The owned policy buffer must be dirty before explicit Save");
    assert.ok(await document.save(), `Could not save owned fixture ${document.uri.fsPath}`);
    assert.equal(document.isDirty, false);
    assert.equal(disk(), document.getText(), "Explicit Save must persist the owned policy buffer");
  };
  before(async () => {
    airframe = await api();
    await vscode.window.showTextDocument(fileIn(workspace, source));
    await vscode.commands.executeCommand("airframe.showTokens");
    await waitFor("native contrast workspace", () => Boolean(panel().testStatus?.project));
    const values = await project().core.values(await airframe.projects.files(project()), {contexts: [{}]});
    axes = values.axes.map(axis => axis.name);
    contextCount = values.axes.reduce((count, axis) => count * axis.values.length, 1);
    originalRules = await rules();
  });

  it("creates, renames, saves and reopens policies through actual webview controls", async () => {
    const before = disk();
    const inventory = snapshot(workspace);
    await preview(undefined, {id, fg: "ink", bg: "surface", min: "7", contexts: {appearance: true, density: true}});
    assert.equal(disk(), before);
    assert.deepEqual(snapshot(workspace), inventory, "Preview wrote fixture files");
    const doc = await apply(id);
    assert.equal(disk(), before, "Apply saved the source without user permission");
    assert.ok(doc.getText().includes(id));
    assert.deepEqual((await rules()).find(rule => rule.id === id)?.set, expectedFields(7));
    await saveOwned();
    assert.equal(disk(), doc.getText());
    panel().testContrastPreview(id, {});
    await waitFor("native contrast reopen", () => panel().testStatus?.status.startsWith("Nothing has changed") === true);
    const renameBefore = disk();
    await preview(id, {id: "renamed-native", min: "4.5"});
    await apply("renamed-native");
    assert.equal(disk(), renameBefore);
    await saveOwned();
    assert.equal((await rules()).some(rule => rule.id === id), false);
    assert.deepEqual((await rules()).find(rule => rule.id === "renamed-native")?.set, expectedFields(4.5));
    const matrix = await project().core.matrix(await airframe.projects.files(project()));
    assert.equal(matrix.filter(cell => cell.invariant === "renamed-native").length, contextCount);
    await assertOriginalRules();
  });

  it("refuses invalid and stale previews without overwriting newer buffers", async () => {
    const before = disk();
    panel().testContrastPreview("renamed-native", {min: "0"});
    await waitFor("native invalid contrast refusal", () => panel().testStatus?.preview === true && panel().testStatus?.text.includes("Nothing would be written") === true);
    assert.equal(panel().testStatus?.canApply, false);
    assert.equal(disk(), before);
    await preview("renamed-native", {min: "7"});
    const doc = await vscode.workspace.openTextDocument(fileIn(workspace, source));
    const external = `${doc.getText()}\n# Updated by another editor\n`;
    const edit = new vscode.WorkspaceEdit();
    edit.replace(doc.uri, new vscode.Range(0, 0, doc.lineCount, 0), external);
    assert.ok(await vscode.workspace.applyEdit(edit));
    panel().testApply();
    await waitFor("native stale contrast refusal", () => panel().testStatus?.status.startsWith("Not written") === true);
    assert.equal(doc.getText(), external);
    assert.equal(disk(), before);
    await saveOwned();
  });

  it("requires the exact core-produced edit and removes only the selected policy", async () => {
    const before = snapshot(workspace);
    const reply = await ask({type: "core", fn: "contrastRuleSet", args: [{id: "renamed-native", set: {min: 7}}]});
    assert.ok(reply.ok, JSON.stringify(reply));
    const result = reply.value as EditResult;
    assert.equal(result.refused, undefined);
    const forged = await ask({type: "write", changes: {...result.files, ...result.generated, "unrelated.txt": "forged"}});
    assert.equal(forged.ok, false);
    assert.deepEqual(snapshot(workspace), before);
    const text = disk();
    // The previous stale preview can still be visible while the webview
    // processes the new request. Wait for the exact removal diff, not merely
    // any enabled Apply button. Read the expected edit from the independent
    // project core without changing the panel's held preview.
    const selected = (await rules()).find(rule => rule.id === "renamed-native");
    assert.ok(selected);
    const removal = await project().core.contrastRuleSet(await airframe.projects.files(project()), {id: selected.id, baseVersion: selected.recordVersion, remove: true});
    assert.equal(removal.refused, undefined);
    const expectedDiff = removal.diffs[source];
    assert.ok(expectedDiff, "The core removal must produce an actual source diff");
    await preview("renamed-native", {remove: true}, expectedDiff);
    assert.equal(disk(), text);
    panel().testApply();
    try {
      await waitFor("native policy removal", () => panel().testStatus?.route === "#/contrast");
    } catch (cause) {
      throw new Error(`Native policy removal did not complete: ${JSON.stringify(panel().testStatus)}`, {cause});
    }
    assert.equal(disk(), text);
    assert.equal((await rules()).some(rule => rule.id === "renamed-native"), false);
    await saveOwned();
    assert.ok(disk().includes("# Updated by another editor"));
    await assertOriginalRules();
  });

  it("creates a missing policy file only from the held core preview", async () => {
    const uri = fileIn(workspace, source);
    const original = disk();
    let deletionObserved = false;
    let deletionReadError: unknown;
    const owner = project();
    const changed = airframe.projects.onDidInvalidate(candidate => {
      if (candidate !== owner) return;
      void airframe.projects.files(candidate).then(files => {
        if (!Object.hasOwn(files, source)) deletionObserved = true;
      }, cause => { deletionReadError = cause; });
    });
    try {
      const remove = new vscode.WorkspaceEdit();
      remove.deleteFile(uri);
      assert.ok(await vscode.workspace.applyEdit(remove));
      assert.equal(existsSync(uri.fsPath), false);
      // SDK filesystem notifications are asynchronous. This is fresh creation;
      // the preceding case separately verifies refusal of a stale Preview.
      await waitFor("native project observing the source deletion", () => {
        if (deletionReadError !== undefined) throw deletionReadError;
        return deletionObserved;
      });
      changed.dispose();
      const before = snapshot(workspace);
      await preview(undefined, {id: "new-file-policy", fg: "ink", bg: "surface", min: "4.5"});
      assert.deepEqual(snapshot(workspace), before);
      const doc = await apply("new-file-policy");
      // WorkspaceEdit creates an empty file immediately; its policy text stays unsaved.
      assert.equal(disk(), "");
      assert.ok(doc.getText().includes("new-file-policy"));
      await saveOwned();
      assert.equal(disk(), doc.getText());
      assert.deepEqual((await rules()).map(rule => rule.id), ["new-file-policy"]);
      panel().testContrastPreview("new-file-policy", {});
      await waitFor("reopen newly created policy file", () => panel().testStatus?.status.startsWith("Nothing has changed") === true);
    } finally {
      changed.dispose();
      // Fixture setup deliberately removed the old file; restore it even if the case fails.
      if (!existsSync(uri.fsPath)) await vscode.workspace.fs.writeFile(uri, new TextEncoder().encode(original));
      const current = await vscode.workspace.openTextDocument(uri);
      const restore = new vscode.WorkspaceEdit();
      restore.replace(uri, new vscode.Range(0, 0, current.lineCount, 0), original);
      assert.ok(await vscode.workspace.applyEdit(restore));
      assert.ok(await current.save());
    }
  });

  it("refuses multiple YAML documents without changing the source buffer or disk", async () => {
    const uri = fileIn(workspace, source);
    const original = disk();
    const doc = await vscode.workspace.openTextDocument(uri);
    const stream = `${original}\n---\n- id: preserve-this\n  kind: max-chroma\n  only: [surface]\n  max: 0.1\n`;
    const replace = async (text: string) => {
      const edit = new vscode.WorkspaceEdit();
      edit.replace(uri, new vscode.Range(0, 0, doc.lineCount, 0), text);
      assert.ok(await vscode.workspace.applyEdit(edit));
    };
    try {
      await replace(stream);
      await waitFor("native YAML stream buffer overlay", () => project().host.overlaid().includes(source));
      panel().testContrastPreview(undefined, {id: "new-policy", fg: "ink", bg: "surface", min: "4.5"});
      await waitFor("native YAML stream refusal", () => panel().testStatus?.text.includes("fix the policy file") === true);
      assert.equal(panel().testStatus?.canApply, false);
      assert.equal(panel().testStatus?.preview, false);
      assert.equal(doc.getText(), stream);
      assert.equal(disk(), original);
    } finally {
      await replace(original);
      assert.ok(await doc.save());
    }
  });
});
