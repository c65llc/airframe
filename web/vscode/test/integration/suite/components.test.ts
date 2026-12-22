// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import * as assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import { sep } from "node:path";

import * as vscode from "vscode";
import type { EditResult } from "@c65llc/airframe-core";
import type { AirframeApi } from "../../../src/extension.ts";
import type { ContractControlAction } from "../../../../app/src/host/vscode-messages.ts";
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
  it("authors all four defaults through native webview controls and reopens them", async () => {
    const panel = airframe.tokenPanel();
    assert.ok(panel);
    const path = "design-system/components/outline-row.yaml";
    const disk = readFileSync(fileIn(workspace, path).fsPath, "utf8");
    const defaults = { text: "Native Café 🐟\nالعربية", enabled: false, depth: "9", appearance: "accent" };
    panel.testComponentPreview("outline-row", defaults);
    await waitFor("native component Preview", () => Boolean(panel.testStatus?.preview));
    assert.equal(panel.testStatus?.route, "#/components/outline-row/edit");
    assert.deepEqual(panel.testStatus?.defaults, defaults);
    assert.equal(readFileSync(fileIn(workspace, path).fsPath, "utf8"), disk);
    panel.testApply();
    await waitFor("native component Apply", () => Boolean(panel.testStatus?.status.startsWith("Applied:")));
    const doc = await vscode.workspace.openTextDocument(fileIn(workspace, path));
    assert.equal(doc.isDirty, true);
    assert.equal(readFileSync(doc.uri.fsPath, "utf8"), disk);
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml"));
    assert.ok(project);
    const components = await project.core.components(await airframe.projects.files(project));
    const row = components.components.find(component => component.id === "outline-row");
    assert.ok(row?.contract);
    assert.equal(row.contract.properties["depth"]?.default, 9);
    assert.equal(row.contract.properties["enabled"]?.default, false);
    assert.equal(row.contract.properties["text"]?.default, defaults.text);
    assert.equal(row.contract.properties["appearance"]?.default, "accent");
    assert.deepEqual(row.contract.states, {disabled: {enabled: false}});
    assert.deepEqual(row.contract.events, {commit: ["text"]});
    for (const document of vscode.workspace.textDocuments.filter(document => document.isDirty)) assert.ok(await document.save());
    panel.testComponentPreview("outline-row", {});
    await waitFor("native component reopen", () => panel.testStatus?.status.startsWith("Nothing has changed") === true && panel.testStatus.defaults?.["depth"] === "9");
    assert.deepEqual(panel.testStatus?.defaults, defaults);
  });

  it("refuses invalid defaults without writes and restores the shared contract through its control", async () => {
    const panel = airframe.tokenPanel();
    assert.ok(panel);
    const before = snapshot(workspace);
    panel.testComponentPreview("outline-row", {depth: "-1"});
    await waitFor("invalid native default refusal", () => panel.testStatus?.preview === true && panel.testStatus.text.includes("Nothing would be written"));
    assert.deepEqual(snapshot(workspace), before);
    panel.testComponentPreview("outline-row", {}, true);
    await waitFor("native reset Preview", () => panel.testStatus?.preview === true && !panel.testStatus.text.includes("Nothing would be written"));
    panel.testApply();
    await waitFor("native reset Apply", () => panel.testStatus?.status.startsWith("Applied:") === true);
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml"));
    assert.ok(project);
    const components = await project.core.components(await airframe.projects.files(project));
    const row = components.components.find(component => component.id === "outline-row");
    assert.ok(row?.contract);
    assert.equal(row.contractIsOverride ?? false, false);
    assert.equal(row.contract.properties["depth"]?.default, 0);
    assert.equal(row.contract.properties["text"]?.default, "");
    assert.equal(row.contract.properties["enabled"]?.default, true);
    assert.equal(row.contract.properties["appearance"]?.default, "plain");
    assert.equal(row.noun, "Local outline row");
    assert.deepEqual(row.contract.states, {disabled: {enabled: false}});
    assert.deepEqual(row.contract.events, {commit: ["text"]});
    assert.deepEqual(snapshot(workspace), before, "reset saved sources without permission");
  });

  it("edits shared and combined platform/environment token values through native controls", async () => {
    const panel = airframe.tokenPanel();
    assert.ok(panel);
    const path = "design-system/tokens/gap.tokens.json";
    const disk = readFileSync(fileIn(workspace, path).fsPath, "utf8");
    panel.testPreview("gap", {"$value": '{"value":12,"unit":"px"}', "modes.appearance:light+density:compact+platform:macos": '{"value":16,"unit":"px"}'},
      {appearance: "light", density: "compact", platform: "macos"});
    await waitFor("native platform/environment Preview", () => {
      if (panel.testStatus?.notice.startsWith("test hook:")) throw new Error(JSON.stringify(panel.testStatus));
      return panel.testStatus?.route === "#/tokens/gap/edit" && panel.testStatus.preview;
    });
    panel.testApply();
    await waitFor("native platform/environment Apply", () => panel.testStatus?.status.startsWith("Applied:") === true);
    assert.equal(readFileSync(fileIn(workspace, path).fsPath, "utf8"), disk);
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml"));
    assert.ok(project);
    const files = await airframe.projects.files(project);
    const values = await project.core.values(files, {contexts: [{}, {appearance: "light", density: "compact", platform: "macos"}, {appearance: "light", density: "compact", platform: "android"}, {appearance: "dark", density: "compact", platform: "macos"}]});
    const gap = values.tokens.find(token => token.name === "gap");
    assert.ok(gap);
    assert.deepEqual(gap.values.map(value => value.value), ["12px", "16px", "12px", "12px"]);
    assert.ok(files["generated/Tokens.swift"]?.includes("16.0"));
    assert.ok(files["generated/Tokens.kt"]?.includes("16.dp"));
    for (const document of vscode.workspace.textDocuments.filter(document => document.isDirty)) assert.ok(await document.save());
    const reopened = await project.core.values(await airframe.projects.files(project), {contexts: [{appearance: "light", density: "compact", platform: "macos"}]});
    assert.equal(reopened.tokens.find(token => token.name === "gap")?.values[0]?.value, "16px");
  });

  it("edits every variant field through native controls and explicitly saves/reopens without unrelated changes", async () => {
    const panel = airframe.tokenPanel(); assert.ok(panel);
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml")); assert.ok(project);
    const before = await airframe.projects.files(project);
    const disk = snapshot(workspace);
    panel.testComponentVariants("outline-row", [
      {kind: "description", index: 1, value: "Café 🐟\nالعربية"},
      {kind: "token", index: 1, name: "gap", checked: true},
      {kind: "add"}, {kind: "id", index: 2, value: "third"},
      {kind: "description", index: 2, value: "Temporary"}, {kind: "omit-description", index: 2},
      {kind: "token", index: 2, name: "gap", checked: true}, {kind: "omit-tokens", index: 2},
      {kind: "up", index: 2}, {kind: "down", index: 1}, {kind: "remove", index: 2},
    ]);
    await waitFor("native variant control Preview", () => {
      if (panel.testStatus?.notice.startsWith("test hook:")) throw new Error(JSON.stringify(panel.testStatus));
      return panel.testStatus?.route === "#/components/outline-row/edit" && panel.testStatus.preview && !panel.testStatus.text.includes("Nothing would be written");
    });
    panel.testApply(); await waitFor("native variant Apply", () => panel.testStatus?.status.startsWith("Applied:") === true);
    assert.deepEqual(snapshot(workspace), disk, "Apply saved without explicit permission");
    const files = await airframe.projects.files(project);
    const row = (await project.core.components(files)).components.find(component => component.id === "outline-row"); assert.ok(row);
    assert.deepEqual(row.variantDefinitions, [{id: "plain"}, {id: "accent", description: "Café 🐟\nالعربية", tokens: ["gap"]}]);
    assert.equal(row.variantsInheritedFrom, "foundation"); assert.equal(row.variantsIsOverride, true);
    assert.deepEqual(Object.keys(files).sort(), Object.keys(before).sort());
    for (const [path, bytes] of Object.entries(before)) if (path !== "design-system/components/outline-row.yaml") assert.equal(files[path], bytes, path);
    for (const document of vscode.workspace.textDocuments.filter(document => document.isDirty)) assert.ok(await document.save());
    panel.testComponentVariants("outline-row", [{kind: "id", index: 0, value: "plain"}, {kind: "description", index: 1, value: "Café 🐟\nالعربية"}, {kind: "token", index: 1, name: "gap", checked: true}]);
    await waitFor("native variant reopen through labelled controls", () => panel.testStatus?.status.startsWith("Nothing has changed") === true);
  });

  it("refuses duplicate and empty native variant IDs without source or buffer writes", async () => {
    const panel = airframe.tokenPanel(); assert.ok(panel);
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml")); assert.ok(project);
    const before = await airframe.projects.files(project); const disk = snapshot(workspace);
    for (const value of ["plain", ""]) {
      panel.testComponentVariants("outline-row", []);
      await waitFor("fresh unchanged variant draft before refusal", () => panel.testStatus?.status.startsWith("Nothing has changed") === true);
      panel.testComponentVariants("outline-row", [{kind: "id", index: 1, value}]);
      assert.equal(panel.testStatus, undefined, "previous Preview must not satisfy a new action");
      await waitFor(`native variant refusal for ${JSON.stringify(value)}`, () => panel.testStatus?.preview === true && panel.testStatus.text.includes("Nothing would be written"));
      const forged = await ask({type: "write", changes: {"design-system/components/outline-row.yaml": "forged"}});
      assert.equal(forged.ok, false);
      assert.deepEqual(await airframe.projects.files(project), before);
      assert.deepEqual(snapshot(workspace), disk);
    }
  });

  it("reopens an explicit empty variant override and resets to shared definitions in native controls", async () => {
    const panel = airframe.tokenPanel(); assert.ok(panel);
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml")); assert.ok(project);
    const before = await airframe.projects.files(project); const disk = snapshot(workspace);
    const describe = async () => (await project.core.components(await airframe.projects.files(project))).components.find(component => component.id === "outline-row");
    panel.testComponentVariants("outline-row", [{kind: "empty"}]);
    await waitFor("native empty variants Preview", () => panel.testStatus?.preview === true && !panel.testStatus.text.includes("Nothing would be written"));
    panel.testApply(); await waitFor("native empty variants Apply", () => panel.testStatus?.status.startsWith("Applied:") === true);
    assert.deepEqual((await describe())?.variantDefinitions, []); assert.equal((await describe())?.variantsIsOverride, true);
    assert.deepEqual(snapshot(workspace), disk);
    for (const document of vscode.workspace.textDocuments.filter(document => document.isDirty)) assert.ok(await document.save());
    panel.testComponentVariants("outline-row", []);
    await waitFor("native empty variants reopen", () => panel.testStatus?.status.startsWith("Nothing has changed") === true);
    const savedEmpty = snapshot(workspace);
    panel.testComponentVariants("outline-row", [{kind: "reset"}]);
    await waitFor("native shared variants reset Preview", () => panel.testStatus?.preview === true && !panel.testStatus.text.includes("Nothing would be written"));
    panel.testApply(); await waitFor("native shared variants reset Apply", () => panel.testStatus?.status.startsWith("Applied:") === true);
    assert.deepEqual(snapshot(workspace), savedEmpty);
    const row = await describe(); assert.ok(row);
    assert.deepEqual(row.variantDefinitions, [{id: "plain"}, {id: "accent", description: "", tokens: []}]);
    assert.equal(row.variantsInheritedFrom, "foundation"); assert.equal(row.variantsIsOverride ?? false, false);
    const files = await airframe.projects.files(project);
    assert.deepEqual(Object.keys(files).sort(), Object.keys(before).sort());
    for (const [path, bytes] of Object.entries(before)) if (path !== "design-system/components/outline-row.yaml") assert.equal(files[path], bytes, path);
    for (const document of vscode.workspace.textDocuments.filter(document => document.isDirty)) assert.ok(await document.save());
    panel.testComponentVariants("outline-row", [{kind: "id", index: 0, value: "plain"}]);
    await waitFor("native shared variants restored after save", () => panel.testStatus?.status.startsWith("Nothing has changed") === true);
  });

  it("creates the first inherited variant override through native controls without granting base writes", async () => {
    const panel = airframe.tokenPanel(); assert.ok(panel);
    const project = airframe.projects.projectFor(fileIn(workspace, "airframe.yaml")); assert.ok(project);
    const path = "design-system/components/variant-row.yaml";
    const before = await airframe.projects.files(project); const disk = snapshot(workspace);
    assert.equal(existsSync(fileIn(workspace, path).fsPath), false);
    panel.testComponentVariants("variant-row", [{kind: "id", index: 0, value: "local"}, {kind: "description", index: 0, value: "Café 🐟"}]);
    await waitFor("first inherited variant Preview", () => panel.testStatus?.route === "#/components/variant-row/edit" && panel.testStatus.preview && !panel.testStatus.text.includes("Nothing would be written"));
    assert.deepEqual(snapshot(workspace), disk);
    panel.testApply(); await waitFor("first inherited variant Apply", () => panel.testStatus?.status.startsWith("Applied:") === true);
    // WorkspaceEdit creates an empty file; its contents stay in an unsaved buffer.
    assert.equal(readFileSync(fileIn(workspace, path).fsPath, "utf8"), "");
    const files = await airframe.projects.files(project);
    assert.deepEqual(Object.keys(files).sort(), [...Object.keys(before), path].sort());
    for (const [name, bytes] of Object.entries(before)) assert.equal(files[name], bytes, name);
    const row = (await project.core.components(files)).components.find(component => component.id === "variant-row"); assert.ok(row);
    assert.deepEqual(row.variantDefinitions, [{id: "local", description: "Café 🐟"}, {id: "accent"}]);
    assert.equal(row.variantsInheritedFrom, "foundation"); assert.equal(row.variantsIsOverride, true);
    for (const document of vscode.workspace.textDocuments.filter(document => document.isDirty)) assert.ok(await document.save());
    panel.testComponentVariants("variant-row", [{kind: "id", index: 0, value: "local"}, {kind: "description", index: 0, value: "Café 🐟"}]);
    await waitFor("first inherited variant saved/reopened", () => panel.testStatus?.status.startsWith("Nothing has changed") === true);
  });


  it("authors inherited property definitions and constraints through native controls with explicit save/reopen", async () => {
    const panel = airframe.tokenPanel(); assert.ok(panel);
    const project = airframe.projects.projectFor(fileIn(workspace,"airframe.yaml")); assert.ok(project);
    const before = await airframe.projects.files(project); const disk = snapshot(workspace);
    panel.testComponentProperties("inherited-row", [
      {kind:"add"},{kind:"name",name:"property",value:"mode"},{kind:"type",name:"mode",value:"enum"},
      {kind:"values",name:"mode",value:"plain\naccent"},{kind:"minimum",name:"depth",value:"1.5"},
    ], {mode:"accent",depth:"2"});
    assert.equal(panel.testStatus,undefined);
    await waitFor("native property controls Preview", () => {
      if (panel.testStatus?.notice.startsWith("test hook:")) throw new Error(JSON.stringify(panel.testStatus));
      return panel.testStatus?.preview === true && panel.testStatus.canApply === true && panel.testStatus.defaults?.["mode"] === "accent";
    });
    assert.deepEqual(snapshot(workspace),disk);
    panel.testApply(); await waitFor("native property Apply",()=>panel.testStatus?.status.startsWith("Applied:") === true);
    assert.deepEqual(snapshot(workspace),disk,"Apply saved without explicit File Save");
    const files = await airframe.projects.files(project);
    const row = (await project.core.components(files)).components.find(component=>component.id==="inherited-row"); assert.ok(row?.contract);
    assert.deepEqual(row.contract.properties["mode"],{type:"enum",default:"accent",values:["plain","accent"]});
    assert.equal(row.contract.properties["depth"]?.default,2); assert.equal(row.contract.properties["depth"]?.minimum,1.5);
    assert.deepEqual(row.contract.states,{disabled:{enabled:false}}); assert.deepEqual(row.contract.events,{commit:["text"]});
    const changed = [source,"generated/Tokens.swift","generated/Tokens.kt"];
    assert.deepEqual(Object.keys(files).sort(),Object.keys(before).sort());
    for (const [path,bytes] of Object.entries(before)) if (!changed.includes(path)) assert.equal(files[path],bytes,path);
    assert.ok(files["generated/Tokens.swift"]?.includes("mode: ModeValue = .accent"));
    assert.ok(files["generated/Tokens.kt"]?.includes("mode: ModeValue = ModeValue.Accent"));
    assert.ok(files["generated/Tokens.swift"]?.includes("Swift.Double(_value) >= 1.5"));
    assert.ok(files["generated/Tokens.kt"]?.includes("_value.toDouble() < (1.5).toDouble()"));
    for (const path of changed) assert.ok(await (await vscode.workspace.openTextDocument(fileIn(workspace,path))).save());
    panel.testComponentProperties("inherited-row",[]);
    await waitFor("native property reopen",()=>panel.testStatus?.status.startsWith("Nothing has changed") === true && panel.testStatus.defaults?.["mode"] === "accent");
  });

  it("refuses invalid native property proposals without writes, then removes and resets shared inheritance", async () => {
    const panel = airframe.tokenPanel(); assert.ok(panel);
    const project = airframe.projects.projectFor(fileIn(workspace,"airframe.yaml")); assert.ok(project);
    const before = await airframe.projects.files(project); const disk = snapshot(workspace);
    for (const actions of [
      [{kind:"values" as const,name:"mode",value:"plain\nplain"}],
      [{kind:"minimum" as const,name:"depth",value:"3"}],
      [{kind:"name" as const,name:"mode",value:"text"}],
    ]) {
      panel.testComponentProperties("inherited-row",[]);
      await waitFor("fresh unchanged property draft before refusal",()=>panel.testStatus?.status.startsWith("Nothing has changed") === true && panel.testStatus.canApply === false);
      panel.testComponentProperties("inherited-row",actions); assert.equal(panel.testStatus,undefined);
      await waitFor("native invalid property refusal",()=> {
        if (panel.testStatus?.notice.startsWith("test hook:")) throw new Error(JSON.stringify(panel.testStatus));
        return panel.testStatus?.canApply === false && (panel.testStatus.preview || panel.testStatus.text.includes("duplicate property names"));
      });
      assert.deepEqual(await airframe.projects.files(project),before); assert.deepEqual(snapshot(workspace),disk);
    }
    panel.testComponentProperties("inherited-row",[{kind:"remove",name:"mode"}]);
    await waitFor("native property removal Preview",()=>panel.testStatus?.preview === true && panel.testStatus.canApply === true);
    panel.testApply(); await waitFor("native property removal Apply",()=>panel.testStatus?.status.startsWith("Applied:") === true);
    const removed = await airframe.projects.files(project);
    const describe = async ()=>(await project.core.components(await airframe.projects.files(project))).components.find(component=>component.id==="inherited-row");
    assert.equal((await describe())?.contract?.properties["mode"],undefined);
    assert.ok(!removed["generated/Tokens.swift"]?.includes("mode: ModeValue")); assert.ok(!removed["generated/Tokens.kt"]?.includes("mode: ModeValue"));
    for (const path of [source,"generated/Tokens.swift","generated/Tokens.kt"]) assert.ok(await (await vscode.workspace.openTextDocument(fileIn(workspace,path))).save());
    panel.testComponentProperties("inherited-row",[],{},true);
    await waitFor("native shared contract reset Preview",()=>panel.testStatus?.preview === true && panel.testStatus.canApply === true);
    panel.testApply(); await waitFor("native shared contract reset Apply",()=>panel.testStatus?.status.startsWith("Applied:") === true);
    const row = await describe(); assert.ok(row?.contract); assert.equal(row.contractIsOverride ?? false,false);
    assert.equal(row.contract.properties["depth"]?.default,0); assert.equal(row.contract.properties["depth"]?.minimum,0);
    const restored = await airframe.projects.files(project);
    for (const [path,bytes] of Object.entries(before)) if (path.startsWith(".airframe/base/")) assert.equal(restored[path],bytes,path);
    for (const path of [source,"generated/Tokens.swift","generated/Tokens.kt"]) assert.ok(await (await vscode.workspace.openTextDocument(fileIn(workspace,path))).save());
    panel.testComponentProperties("inherited-row",[]);
    await waitFor("native reset saved/reopened",()=>panel.testStatus?.status.startsWith("Nothing has changed") === true && panel.testStatus.defaults?.["depth"] === "0");
  });

  it("authors inherited state presets and ordered events through real native controls",async()=>{
    const panel=airframe.tokenPanel();assert.ok(panel);
    const project=airframe.projects.projectFor(fileIn(workspace,"airframe.yaml"));assert.ok(project);
    const before=await airframe.projects.files(project);const disk=snapshot(workspace);
    const contract:ContractControlAction[]=[{kind:"add-state"},{kind:"rename-state",name:"state",value:"editing"}];
    for(const [property,value]of Object.entries({text:'Café 🐟\n"العربية"',enabled:false,depth:"7",appearance:"accent"})){
      contract.push({kind:"state-assign",state:"editing",property,checked:true},{kind:"state-value",state:"editing",property,value});
    }
    contract.push({kind:"add-event"},{kind:"rename-event",name:"event",value:"change"},
      {kind:"add-payload",event:"change"},{kind:"payload",event:"change",index:0,value:"text"},
      {kind:"add-payload",event:"change"},{kind:"payload",event:"change",index:1,value:"depth"},
      {kind:"payload-up",event:"change",index:1});
    panel.testComponentContract("inherited-row",contract);assert.equal(panel.testStatus,undefined);
    await waitFor("native preset/event Preview",()=>{
      if(panel.testStatus?.notice.startsWith("test hook:"))throw new Error(JSON.stringify(panel.testStatus));
      return panel.testStatus?.preview===true && panel.testStatus.canApply===true;
    });
    assert.deepEqual(snapshot(workspace),disk);
    panel.testApply();await waitFor("native preset/event Apply",()=>panel.testStatus?.status.startsWith("Applied:")===true);
    assert.deepEqual(snapshot(workspace),disk,"Apply saved without explicit File Save");
    const files=await airframe.projects.files(project);
    const row=(await project.core.components(files)).components.find(component=>component.id==="inherited-row");assert.ok(row?.contract);
    assert.deepEqual(row.contract.states,{disabled:{enabled:false},editing:{text:'Café 🐟\n"العربية"',enabled:false,depth:7,appearance:"accent"}});
    assert.deepEqual(row.contract.events,{commit:["text"],change:["depth","text"]});
    const changed=[source,"generated/Tokens.swift","generated/Tokens.kt"];
    assert.deepEqual(Object.keys(files).sort(),Object.keys(before).sort());
    for(const [path,bytes]of Object.entries(before))if(!changed.includes(path))assert.equal(files[path],bytes,path);
    assert.ok(files["generated/Tokens.swift"]?.includes("case .editing:"));
    assert.ok(files["generated/Tokens.swift"]?.includes('case change = "change"'));
    assert.ok(files["generated/Tokens.kt"]?.includes("State.Editing -> copy(appearance = AppearanceValue.Accent, depth = 7L, enabled = false"));
    for(const path of changed)assert.ok(await(await vscode.workspace.openTextDocument(fileIn(workspace,path))).save());
    panel.testComponentContract("inherited-row",[]);
    await waitFor("native preset/event saved reopen",()=>panel.testStatus?.status.startsWith("Nothing has changed")===true && panel.testStatus.canApply===false);
  });

  it("refuses invalid native preset proposals, persists omission and empty payload, then resets inheritance",async()=>{
    const panel=airframe.tokenPanel();assert.ok(panel);
    const project=airframe.projects.projectFor(fileIn(workspace,"airframe.yaml"));assert.ok(project);
    const before=await airframe.projects.files(project);const disk=snapshot(workspace);
    const invalid:ContractControlAction[][]=[
      [{kind:"state-value",state:"editing",property:"depth",value:"9007199254740993"}],
      [{kind:"state-value",state:"editing",property:"depth",value:"-1"}],
      [{kind:"rename-state",name:"editing",value:"disabled"}],
      [{kind:"payload",event:"change",index:0,value:"unknown"}],
    ];
    for(const actions of invalid){
      panel.testComponentContract("inherited-row",[]);
      await waitFor("fresh native contract draft before refusal",()=>panel.testStatus?.status.startsWith("Nothing has changed")===true && panel.testStatus.canApply===false);
      panel.testComponentContract("inherited-row",actions);assert.equal(panel.testStatus,undefined);
      await waitFor("native contract refusal",()=>panel.testStatus?.canApply===false && (panel.testStatus.preview || panel.testStatus.text.includes("duplicate contract names") || panel.testStatus.notice.startsWith("test hook:")));
      assert.deepEqual(await airframe.projects.files(project),before);assert.deepEqual(snapshot(workspace),disk);
    }
    // The last refusal's notice must not reach the edits below, which fail on one.
    panel.testComponentContract("inherited-row",[]);
    await waitFor("native contract draft after the refusals",()=>panel.testStatus?.status.startsWith("Nothing has changed")===true && !panel.testStatus.notice.startsWith("test hook:"));
    const save=async()=>{for(const path of [source,"generated/Tokens.swift","generated/Tokens.kt"])assert.ok(await(await vscode.workspace.openTextDocument(fileIn(workspace,path))).save());};
    const apply=async()=>{
      await waitFor("native contract edit Preview",()=>{
        if(panel.testStatus?.notice.startsWith("test hook:"))throw new Error(JSON.stringify(panel.testStatus));
        return panel.testStatus?.preview===true && panel.testStatus.canApply===true;
      });
      panel.testApply();await waitFor("native contract edit Apply",()=>panel.testStatus?.status.startsWith("Applied:")===true);await save();
    };
    panel.testComponentContract("inherited-row",[{kind:"state-assign",state:"editing",property:"depth",checked:false},
      {kind:"payload-down",event:"change",index:0},{kind:"remove-payload",event:"change",index:0},{kind:"remove-payload",event:"change",index:0}]);
    await apply();
    const describe=async()=>(await project.core.components(await airframe.projects.files(project))).components.find(component=>component.id==="inherited-row");
    let row=await describe();assert.ok(row?.contract);assert.equal(Object.hasOwn(row.contract.states?.["editing"] ?? {},"depth"),false);assert.deepEqual(row.contract.events?.["change"],[]);
    panel.testComponentContract("inherited-row",[]);
    await waitFor("native omitted assignment reopen",()=>panel.testStatus?.status.startsWith("Nothing has changed")===true);
    panel.testComponentContract("inherited-row",[{kind:"remove-state",name:"editing"},{kind:"remove-event",name:"change"}]);await apply();
    row=await describe();assert.deepEqual(row?.contract?.states,{disabled:{enabled:false}});assert.deepEqual(row?.contract?.events,{commit:["text"]});
    panel.testComponentContract("inherited-row",[],true);await apply();
    row=await describe();assert.equal(row?.contractIsOverride ?? false,false);
    const restored=await airframe.projects.files(project);
    for(const [path,bytes]of Object.entries(before))if(path.startsWith(".airframe/base/"))assert.equal(restored[path],bytes,path);
    panel.testComponentContract("inherited-row",[]);
    await waitFor("native shared contract reset reopen",()=>panel.testStatus?.status.startsWith("Nothing has changed")===true && panel.testStatus.canApply===false);
  });

});
