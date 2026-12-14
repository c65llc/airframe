// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import * as assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import { sep } from "node:path";

import * as vscode from "vscode";
import type { EditResult } from "@c65llc/airframe-core";
import type { AirframeApi } from "../../../src/extension.ts";
import type { Reply } from "../../../src/panel.ts";
import { api, fileIn, snapshot as diskSnapshot, waitFor } from "./helpers.ts";

const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";
// Compare filesystem inventory with core paths using the same slash notation.
const snapshot = (root: string) => Object.fromEntries(Object.entries(diskSnapshot(root)).map(([path, hash]) => [path.split(sep).join("/"), hash]));
const source = "design-system/components/inherited-row.yaml";

describe("native inherited component authorization", () => {
  let airframe: AirframeApi;
  let next = 2_000_000;
  const ask = async (request: Record<string, unknown>): Promise<Reply> => {
    const panel = airframe.tokenPanel();
    assert.ok(panel, "no native panel is open");
    return panel.testRequest({ ...request, id: next++ });
  };
  const preview = async (): Promise<EditResult> => {
    const reply = await ask({ type: "core", fn: "componentSet", args: [{
      id: "inherited-row", create: true, set: { "contract.properties": {
        text: {type: "string", default: "Café 🐟\nالعربية"},
        enabled: {type: "boolean", default: false},
        depth: {type: "integer", default: 7, minimum: 0},
        appearance: {type: "enum", default: "accent", values: ["plain", "accent"]},
      } },
    }] });
    assert.ok(reply.ok, JSON.stringify(reply));
    const result = reply.value as EditResult;
    assert.equal(result.refused, undefined, JSON.stringify(result));
    assert.ok(result.files[source], JSON.stringify(result.files));
    return result;
  };

  before(async () => {
    airframe = await api();
    assert.ok(airframe.projects.projectFor(fileIn(workspace, "airframe.yaml")), "no local project");
    await vscode.window.showTextDocument(fileIn(workspace, "design-system/components/outline-row.yaml"));
    await vscode.commands.executeCommand("airframe.showTokens");
    await waitFor("native component workspace", () => Boolean(airframe.tokenPanel()?.testStatus?.project));
  });

  it("refuses forged inherited-base and unrelated writes after a valid preview", async () => {
    const before = snapshot(workspace);
    const result = await preview();
    assert.deepEqual(snapshot(workspace), before, "preview wrote files");
    const changes = { ...result.files, ...result.generated };
    for (const path of [".airframe/base/foundation/design-system/components/inherited-row.yaml", "unrelated.txt"]) {
      const reply = await ask({ type: "write", changes: { ...changes, [path]: "forged" } });
      assert.equal(reply.ok, false, JSON.stringify(reply));
      assert.deepEqual(snapshot(workspace), before);
    }
  });

  it("creates only an authorized local override, emits both platforms and survives save/reopen", async () => {
    const before = snapshot(workspace);
    assert.equal(existsSync(fileIn(workspace, source).fsPath), false);
    const result = await preview();
    const changes = { ...result.files, ...result.generated };
    assert.deepEqual(snapshot(workspace), before, "preview wrote files");
    const diskBefore = Object.fromEntries(Object.keys(changes).map(path => [path, existsSync(fileIn(workspace, path).fsPath) ? readFileSync(fileIn(workspace, path).fsPath, "utf8") : ""]));
    const reply = await ask({ type: "write", changes });
    assert.ok(reply.ok, JSON.stringify(reply));
    for (const [path, text] of Object.entries(changes)) {
      const doc = await vscode.workspace.openTextDocument(fileIn(workspace, path));
      assert.equal(doc.getText(), text);
      assert.equal(doc.isDirty, true);
      assert.equal(readFileSync(doc.uri.fsPath, "utf8"), diskBefore[path], "content was saved without permission");
    }
    const after = snapshot(workspace);
    for (const [path, hash] of Object.entries(before)) assert.equal(after[path], hash, `${path} changed`);
    assert.deepEqual(Object.keys(after).filter(path => !(path in before)).sort(), Object.keys(changes).filter(path => !(path in before)).sort());
    assert.ok(Object.values(result.generated).some(text => text.includes("depth: Int = 7")), "no Swift default");
    assert.ok(Object.values(result.generated).some(text => text.includes("depth: Long = 7L")), "no Kotlin default");
    const replay = await ask({ type: "write", changes });
    assert.equal(replay.ok, false);
    for (const path of Object.keys(changes)) {
      const doc = await vscode.workspace.openTextDocument(fileIn(workspace, path));
      assert.ok(await doc.save(), `could not save owned fixture ${path}`);
      assert.equal(readFileSync(doc.uri.fsPath, "utf8"), changes[path]);
    }
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml"));
    assert.ok(project);
    const reopened = await project.core.components(await airframe.projects.files(project));
    assert.ok(JSON.stringify(reopened).includes("inherited-row"));
    assert.ok(readFileSync(fileIn(workspace, source).fsPath, "utf8").includes("accent"));
  });
});
