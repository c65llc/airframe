// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// After Gantry's multi-root suite. A workspace of two roots and two
// Airframe projects, one of them in a subfolder (fixtures.multiroot), and
// a third folder added and removed while it runs. Each airframe.yaml has
// its own core session; a project's findings land on its own files, a
// hover, a completion and the token panel answer from the project the
// file is in, and a file under no project gets nothing, even one that
// would be a finding inside a project.

import * as assert from "node:assert/strict";
import { dirname, join } from "node:path";

import * as vscode from "vscode";

import type { TestStatus } from "../../../../app/src/host/vscode-messages.ts";
import { APP_CSS, MULTI_ADDED, MULTI_DESCRIPTIONS, MULTI_STRAY, SEMANTIC } from "../../fixtures/fixtures.ts";
import type { AirframeApi } from "../../../src/extension.ts";
import { airframe, airframeHover, api, completions, fileIn, inside, label, rule, waitFor } from "./helpers.ts";

const root = dirname(process.env["AIRFRAME_WORKSPACE"] ?? "");
const one = join(root, "one");
const app = join(root, "two", "app");
const three = join(root, MULTI_ADDED);
const stray = fileIn(root, MULTI_STRAY);

/** fsPath is the folder as VS Code spells its path. */
const fsPath = (dir: string) => vscode.Uri.file(dir).fsPath;

/** focus opens uri in the first column, beside the token panel, and returns its editor. */
const focus = async (uri: vscode.Uri): Promise<vscode.TextEditor> =>
  vscode.window.showTextDocument(uri, { viewColumn: vscode.ViewColumn.One, preview: false });

/** closeAll reverts and closes every editor, so no buffer of a folder outlives it. */
const closeAll = async () => {
  for (const doc of vscode.workspace.textDocuments.filter((d) => d.isDirty)) {
    await vscode.window.showTextDocument(doc, { viewColumn: vscode.ViewColumn.One });
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
  }
  await vscode.commands.executeCommand("workbench.action.closeAllEditors");
};

describe("a multi-root workspace: two roots, a project in a subfolder, a folder added and removed", () => {
  let airframeApi: AirframeApi;
  const at = (uri: vscode.Uri) => airframeApi.projects.projectFor(uri)?.root.fsPath;
  const roots = () => airframeApi.projects.all().map((p) => p.root.fsPath);

  /** status waits until the token panel's page reports what ok wants, and returns it. */
  const status = async (what: string, ok: (s: TestStatus) => boolean): Promise<TestStatus> => {
    let last: TestStatus | undefined;
    try {
      await waitFor(what, () => {
        last = airframeApi.tokenPanel()?.testStatus;
        return last !== undefined && ok(last);
      });
    } catch (err) {
      throw new Error(`${err instanceof Error ? err.message : String(err)}; the page last reported ${JSON.stringify({ ...last, text: last?.text.slice(0, 400) })}`, {
        cause: err,
      });
    }
    return last as TestStatus;
  };

  /** accentHover is the text of the Airframe hover on the first --accent) of APP_CSS in dir. */
  const accentHover = async (dir: string) => {
    const doc = await vscode.workspace.openTextDocument(fileIn(dir, APP_CSS));
    // The card escapes project text as Markdown; read it as it shows.
    return (await airframeHover(doc.uri, inside(doc, "--accent)", 3)))?.value.replace(/\\(.)/g, "$1");
  };

  /** gapDocs is the documentation of the gap completion at the end of a `var(--` typed into APP_CSS in dir. */
  const gapDocs = async (dir: string) => {
    const editor = await focus(fileIn(dir, APP_CSS));
    const doc = editor.document;
    assert.ok(await editor.edit((e) => e.insert(doc.lineAt(doc.lineCount - 1).range.end, "\n.y { padding: var(--")));
    const items = await completions(doc.uri, doc.lineAt(doc.lineCount - 1).range.end, "-");
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
    const gap = items.find((i) => label(i) === "gap");
    assert.ok(gap, `gap in ${items.map(label).join(", ")}`);
    // appendText writes the description's spaces as &nbsp;.
    return (typeof gap.documentation === "string" ? gap.documentation : gap.documentation?.value)?.replaceAll("&nbsp;", " ");
  };

  before(async () => {
    airframeApi = await api();
  });

  after(async () => {
    await closeAll();
  });

  it("opens both roots, and gives each airframe.yaml its own core session", () => {
    assert.deepEqual(
      (vscode.workspace.workspaceFolders ?? []).map((f) => f.uri.fsPath),
      [fsPath(one), fsPath(join(root, "two"))],
    );
    const projects = airframeApi.projects.all();
    assert.deepEqual(roots(), [fsPath(one), fsPath(app)]);
    assert.notEqual(projects[0]?.core, projects[1]?.core);
  });

  it("puts a file in the nearest project above it, and a file under none in none", () => {
    assert.equal(at(fileIn(app, APP_CSS)), fsPath(app));
    assert.equal(at(fileIn(one, APP_CSS)), fsPath(one));
    assert.equal(at(stray), undefined);
    assert.equal(at(fileIn(root, "two/airframe.yaml")), undefined);
  });

  it("lints each project on its own files, and a file under no project not at all", async () => {
    await waitFor("app's undeclared reference", () => airframe(fileIn(app, APP_CSS)).some((d) => rule(d) === "reference-undeclared"));
    await waitFor("each project's contrast findings", () =>
      [one, app].every((dir) => airframe(fileIn(dir, SEMANTIC)).some((d) => rule(d) === "contrast-below")),
    );
    assert.deepEqual(airframe(fileIn(one, APP_CSS)), [], "one's app.css is clean");
    for (const [uri] of vscode.languages.getDiagnostics().filter(([, ds]) => ds.some((d) => d.source === "airframe"))) {
      assert.ok([one, app].some((dir) => uri.fsPath.startsWith(fsPath(dir))), `${uri.fsPath} is in no project, yet has findings`);
    }
  });

  it("gives a file under no project nothing, open or dirty", async () => {
    const editor = await focus(stray);
    assert.ok(await editor.edit((e) => e.insert(new vscode.Position(0, 0), ".more { color: var(--inkier); }\n")));
    await airframeApi.diagnostics.settled();
    await new Promise((r) => setTimeout(r, 500));
    assert.deepEqual(airframe(stray), []);
    assert.equal(await airframeHover(stray, inside(editor.document, "--inky)", 3)), undefined, "no hover outside a project");
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
  });

  it("re-lints only the project whose buffer changed", async () => {
    const css = fileIn(one, APP_CSS);
    const editor = await focus(css);
    const doc = editor.document;
    assert.ok(await editor.edit((e) => e.replace(doc.lineAt(1).range, "  color: var(--inky);")));
    await waitFor("one's undeclared reference", () => airframe(css).some((d) => rule(d) === "reference-undeclared"));
    assert.ok(airframe(fileIn(app, APP_CSS)).some((d) => rule(d) === "reference-undeclared"), "app keeps its own finding");
    await vscode.commands.executeCommand("workbench.action.revertAndCloseActiveEditor");
    await waitFor("one to clear", () => airframe(css).length === 0);
    assert.ok(airframe(fileIn(app, APP_CSS)).some((d) => rule(d) === "reference-undeclared"), "app still keeps its own finding");
  });

  it("hovers and completes from the file's own project", async () => {
    assert.ok((await accentHover(one))?.includes(MULTI_DESCRIPTIONS.one), "one's hover shows one's accent");
    assert.ok((await accentHover(app))?.includes(MULTI_DESCRIPTIONS.app), "app's hover shows app's accent");
    assert.equal(await gapDocs(one), MULTI_DESCRIPTIONS.one);
    assert.equal(await gapDocs(app), MULTI_DESCRIPTIONS.app);
  });

  it("shows the token panel for the active editor's project, and follows it to the other root", async () => {
    await focus(fileIn(one, APP_CSS));
    await vscode.commands.executeCommand("airframe.showTokens");
    await status("project one's tokens", (s) => s.project === "one" && s.text.includes("accent"));
    await focus(fileIn(app, APP_CSS));
    await status("project app's tokens", (s) => s.project === "app" && s.text.includes("accent"));
    // A file under no project keeps the project shown.
    await focus(stray);
    await new Promise((r) => setTimeout(r, 500));
    assert.equal(airframeApi.tokenPanel()?.testStatus?.project, "app");
  });

  it("finds the project in a folder added to the workspace, and answers from it", async () => {
    const folders = vscode.workspace.workspaceFolders ?? [];
    const added = new Promise<void>((resolve) => {
      const sub = vscode.workspace.onDidChangeWorkspaceFolders(() => {
        sub.dispose();
        resolve();
      });
    });
    assert.ok(vscode.workspace.updateWorkspaceFolders(folders.length, 0, { uri: vscode.Uri.file(three) }));
    await added;
    await waitFor("the added folder's project", () => roots().includes(fsPath(three)));
    assert.deepEqual(roots(), [fsPath(one), fsPath(three), fsPath(app)]);
    assert.equal(at(fileIn(three, APP_CSS)), fsPath(three));
    await waitFor("the added project's findings", () => airframe(fileIn(three, SEMANTIC)).some((d) => rule(d) === "contrast-below"));
    assert.ok((await accentHover(three))?.includes(MULTI_DESCRIPTIONS.three), "three's hover shows three's accent");
    assert.equal(await gapDocs(three), MULTI_DESCRIPTIONS.three);
    await focus(fileIn(three, APP_CSS));
    await status("project three's tokens", (s) => s.project === "three" && s.text.includes("accent"));
  });

  it("drops the project, its findings and the panel's hold on it when its folder is removed", async () => {
    // Close the folder's editor first; the token panel, beside it, stays open on three.
    await focus(fileIn(three, APP_CSS));
    await vscode.commands.executeCommand("workbench.action.closeActiveEditor");
    assert.equal(airframeApi.tokenPanel()?.testStatus?.project, "three");
    const index = (vscode.workspace.workspaceFolders ?? []).findIndex((f) => f.uri.fsPath === fsPath(three));
    assert.ok(index > 0, "three is a root, and not the first");
    const removed = new Promise<void>((resolve) => {
      const sub = vscode.workspace.onDidChangeWorkspaceFolders(() => {
        sub.dispose();
        resolve();
      });
    });
    assert.ok(vscode.workspace.updateWorkspaceFolders(index, 1));
    await removed;
    await waitFor("the removed folder's project to go", () => !roots().includes(fsPath(three)));
    assert.deepEqual(roots(), [fsPath(one), fsPath(app)]);
    assert.equal(at(fileIn(three, APP_CSS)), undefined);
    await waitFor("the removed project's findings to clear", () => airframe(fileIn(three, SEMANTIC)).length === 0);
    assert.ok(airframe(fileIn(app, APP_CSS)).some((d) => rule(d) === "reference-undeclared"), "app keeps its own finding");
    assert.ok(airframe(fileIn(one, SEMANTIC)).some((d) => rule(d) === "contrast-below"), "one keeps its own findings");
    // The panel shows no project until an editor names one.
    await status("no project", (s) => s.project === "");
    await focus(fileIn(one, APP_CSS));
    await status("project one again", (s) => s.project === "one" && s.text.includes("accent"));
  });
});
