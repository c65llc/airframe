// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token panel, on fixtures.panel (three copies of the demo: a, b and
// gone). Show Tokens opens web/app's own token views beside the editor;
// an edit applied there leaves the token file and every output it
// regenerates changed and unsaved, and nothing on disk; an edit whose
// source moved, or one previewed in another project, is refused; and the
// panel follows the active editor and outlives its project. What the
// page shows, and the edit form's Preview and Apply, come through the
// test-only messages AIRFRAME_PANEL_TEST turns on (runTest.ts); forged
// messages go straight to the panel's own handler, as a page would send
// them.

import * as assert from "node:assert/strict";
import { existsSync, lstatSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";

import * as vscode from "vscode";

import type { ComponentsResult, EditResult } from "@c65llc/airframe-core";

import type { TestStatus } from "../../../../app/src/host/vscode-messages.ts";
import { APP_CSS, DANGLING_OUTPUTS, NAMES_DESCRIPTION, NAMES_FILES, EVIL_OUTPUTS, LINKED_DIR, LINKED_OUTPUT, PANEL_B_DESCRIPTION, SEMANTIC } from "../../fixtures/fixtures.ts";
import type { AirframeApi } from "../../../src/extension.ts";
import type { Project } from "../../../src/projects.ts";
import { EDITED_NOTICE } from "../../../src/panel.ts";
import type { Reply, TokenPanel } from "../../../src/panel.ts";
import { api, fileIn, settles, waitFor, WAIT_MS } from "./helpers.ts";

const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";
const inA = (rel: string) => fileIn(`${workspace}/a`, rel);
const inB = (rel: string) => fileIn(`${workspace}/b`, rel);
const inGone = (rel: string) => fileIn(`${workspace}/gone`, rel);
const inEvil = (rel: string) => fileIn(`${workspace}/evil`, rel);
const inLinked = (rel: string) => fileIn(`${workspace}/linked`, rel);
const inDangling = (rel: string) => fileIn(`${workspace}/dangling`, rel);
const inNames = (rel: string) => fileIn(`${workspace}/names`, rel);

/** The edit the suite previews and applies: accent's value, as the form's JSON field takes it and as tokenSet does. */
const ACCENT = { $value: '"{blue.300}"' };
const ACCENT_SET = { $value: "{blue.300}" };

/** How long a revert's clean state may take to reach the extension host before revert takes it that the command reverted another editor. */
const REVERT_SETTLE_MS = 2_000;

/** applied is the edit form's status after an apply of n files. */
const applied = (n: number) => `Applied: changed ${n} files. They are unsaved: save them with File: Save All, or undo.`;

describe("the token panel", () => {
  let airframe: AirframeApi;
  let next = 1_000_000;

  const panel = (): TokenPanel => {
    const p = airframe.tokenPanel();
    assert.ok(p, "no token panel is open");
    return p;
  };
  /** status waits until the page's report satisfies ok, and returns it. */
  const status = async (what: string, ok: (s: TestStatus) => boolean): Promise<TestStatus> => {
    let last: TestStatus | undefined;
    try {
      await waitFor(what, () => {
        last = airframe.tokenPanel()?.testStatus;
        return last !== undefined && ok(last);
      });
    } catch (err) {
      throw new Error(
        `${err instanceof Error ? err.message : String(err)}; the page last reported ${JSON.stringify({ ...last, text: last?.text.slice(0, 400) })}`,
        { cause: err },
      );
    }
    return last as TestStatus;
  };
  /** ask sends raw to the panel as its page would, and is the reply. */
  const ask = (raw: Record<string, unknown>): Promise<Reply> => panel().testRequest({ ...raw, id: next++ });
  /** expected is what the extension's own core makes of accent's edit (set) on project dir's files now. */
  const expected = async (dir: string, set: Record<string, unknown> = ACCENT_SET): Promise<EditResult> => {
    const p = airframe.projects.projectFor(fileIn(`${workspace}/${dir}`, "airframe.yaml"));
    assert.ok(p, `no project ${dir}`);
    return p.core.tokenSet(await airframe.projects.files(p), { name: "accent", set });
  };
  const dirty = () => vscode.workspace.textDocuments.filter((d) => d.isDirty);
  /**
   * closeTabs closes uri's text tabs and nothing else. The editor commands
   * act on whichever editor is active, and showTextDocument can resolve
   * before its editor is: closeActiveEditor then closes the panel instead.
   */
  const closeTabs = async (uri: vscode.Uri) => {
    const tabs = vscode.window.tabGroups.all
      .flatMap((g) => g.tabs)
      .filter((t) => t.input instanceof vscode.TabInputText && t.input.uri.toString() === uri.toString());
    await vscode.window.tabGroups.close(tabs);
  };
  /**
   * revert reverts doc, shown in the first column so the panel beside stays
   * open. The revert command takes no document: it reverts the active
   * editor as the workbench sees it when the command arrives, and the
   * check that doc's editor is active is made a moment before, here. The
   * panel's webview can take focus in between (a page that focuses an
   * element, or a reveal landing late), and the command then reverts the
   * panel, which has nothing to revert, and resolves with doc still dirty.
   * So each round shows doc again and reverts it, until doc is clean, for
   * as long as waitFor would wait for it.
   */
  const revert = async (doc: vscode.TextDocument) => {
    const start = Date.now();
    let rounds = 0;
    while (doc.isDirty) {
      if (Date.now() - start > WAIT_MS) {
        throw new Error(`timed out after ${WAIT_MS} ms waiting for ${doc.uri.path} reverted (${rounds} reverts, the active editor ${vscode.window.activeTextEditor?.document.uri.path ?? "none"})`);
      }
      rounds++;
      await vscode.window.showTextDocument(doc, { viewColumn: vscode.ViewColumn.One, preview: false });
      // revert acts on the active editor, so wait until that is doc's.
      await waitFor(`${doc.uri.path} active`, () => vscode.window.activeTextEditor?.document === doc);
      await vscode.commands.executeCommand("workbench.action.files.revert");
      // The command resolves once the revert is done; the clean state reaches the extension host just after.
      await settles(() => !doc.isDirty, REVERT_SETTLE_MS);
    }
    await closeTabs(doc.uri);
  };
  /** revertAll reverts every dirty buffer. */
  const revertAll = async () => {
    for (const doc of dirty()) await revert(doc);
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
  };
  /**
   * holdCore keeps p's core busy until the function it returns is called:
   * the core runs one call at a time (projects.ts's serial), so every call
   * after this one waits. The wait is a function set on the client behind
   * serial's proxy, which queues it like any core call.
   */
  const holdCore = (p: Project): (() => void) => {
    let open: () => void = () => undefined;
    const wait = new Promise<void>((resolve) => {
      open = resolve;
    });
    const core = p.core as unknown as Record<string, unknown>;
    core["testGate"] = () => wait;
    void (core["testGate"] as () => Promise<void>)();
    delete core["testGate"];
    return () => open();
  };
  /** focus opens uri in the first column, beside the panel. */
  const focus = async (uri: vscode.Uri) => {
    await vscode.window.showTextDocument(uri, { viewColumn: vscode.ViewColumn.One, preview: false });
  };

  before(async () => {
    airframe = await api();
    assert.equal(airframe.projects.all().length, 7);
  });

  // A test that fails before its own revertAll leaves its buffers dirty,
  // and every later test that checks nothing is dirty would fail on them
  // too: revert them here, so one failure stays one. A revert that fails
  // here is reported and the suite goes on (a failing hook would skip
  // every later test); a test that then finds a buffer dirty says so.
  afterEach(async function () {
    if (dirty().length === 0) return;
    try {
      await revertAll();
    } catch (err) {
      console.error(`after "${this.currentTest?.title ?? ""}": ${err instanceof Error ? err.message : String(err)}`);
    }
  });

  it("opens beside and shows the active project", async () => {
    await focus(inA(APP_CSS));
    await vscode.commands.executeCommand("airframe.showTokens");
    const p = panel();
    assert.equal(p.panel.viewType, "airframe.tokens");
    await status("project a's tokens", (s) => s.project === "a" && s.text.includes("accent"));
    assert.equal(p.panel.viewColumn, vscode.ViewColumn.Two, "the panel is not beside the editor");
    // Run again, it reveals the same panel.
    await vscode.commands.executeCommand("airframe.showTokens");
    assert.equal(airframe.tokenPanel(), p);
  });

  it("previews and applies Figma scopes and a non-native name through the actual token form", async () => {
    await focus(inA(APP_CSS));
    await vscode.commands.executeCommand("airframe.showTokens", "accent");
    await status("accent in project a", (s) => s.project === "a" && s.route === "#/tokens/accent");
    const disk = readFileSync(inA(SEMANTIC).fsPath, "utf8");
    const want = await expected("a", { "figma.scopes": ["TEXT_FILL"], "names.json": "accent" });
    assert.equal(want.refused, undefined);
    assert.ok(want.files[SEMANTIC]);

    panel().testPreview("accent", { "figma.scopes": '["TEXT_FILL"]', "names.json": "accent" });
    await status("scope and name preview", (s) => s.preview && s.canApply === true);
    panel().testApply();
    await status("the scope and name applied", (s) => s.status.startsWith("Applied: changed "));
    const doc = vscode.workspace.textDocuments.find((document) => document.uri.toString() === inA(SEMANTIC).toString());
    assert.ok(doc?.isDirty);
    assert.equal(doc.getText(), want.files[SEMANTIC]);
    assert.match(doc.getText(), /"TEXT_FILL"/);
    assert.match(doc.getText(), /"json": "accent"/);
    assert.equal(readFileSync(inA(SEMANTIC).fsPath, "utf8"), disk);
    await revertAll();
  });

  it("applies an edit as unsaved changes", async () => {
    const want = await expected("a");
    assert.equal(want.refused, undefined);
    const changes = { ...want.files, ...want.generated };
    assert.ok(Object.keys(want.generated).length > 0, "the edit regenerates no output");
    const disk = readFileSync(inA(SEMANTIC).fsPath, "utf8");
    panel().testPreview("accent", ACCENT);
    await status("the preview", (s) => s.preview);
    panel().testApply();
    const n = Object.keys(changes).length;
    await status("the applied status", (s) => s.status === applied(n));
    for (const [path, text] of Object.entries(changes)) {
      const doc = vscode.workspace.textDocuments.find((d) => d.uri.toString() === inA(path).toString());
      assert.ok(doc, `${path} is not open`);
      assert.equal(doc.isDirty, true, `${path} is not dirty`);
      assert.equal(doc.getText(), text, `${path} does not hold the edit`);
    }
    assert.equal(readFileSync(inA(SEMANTIC).fsPath, "utf8"), disk, "the token file was saved");
    await revertAll();
  });

  it("reports a Storybook mapping from the current unsaved component in the embedded panel", async () => {
    const path = "design-system/components/button.yaml";
    const disk = readFileSync(inA(path).fsPath, "utf8");
    const document = await vscode.workspace.openTextDocument(inA(path));
    const stories = "stories/Button.stories.tsx";
    const edit = new vscode.WorkspaceEdit();
    edit.insert(document.uri, document.positionAt(document.getText().length), `\nstorybook: {framework: react, component: Button, stories: ${stories}}\n`);
    assert.ok(await vscode.workspace.applyEdit(edit));
    const reply = await ask({ type: "core", fn: "components", args: [] });
    assert.ok(reply.ok, JSON.stringify(reply));
    const button = (reply.value as ComponentsResult).components.find(component => component.id === "button");
    assert.deepEqual(button?.storybook, { framework: "react", component: "Button", stories });
    assert.equal(readFileSync(inA(path).fsPath, "utf8"), disk);
    await revertAll();
  });

  it("applies a component preview through its original core operation without saving source files", async () => {
    const path = "design-system/components/button.yaml";
    const disk = readFileSync(inA(path).fsPath, "utf8");
    const preview = await ask({ type: "core", fn: "componentSet", args: [{ id: "button", set: { noun: "Native authored button" } }] });
    assert.ok(preview.ok, JSON.stringify(preview));
    const result = preview.value as EditResult;
    assert.equal(result.refused, undefined);
    assert.ok(result.files[path]?.includes("Native authored button"));
    const changes = { ...result.files, ...result.generated };
    const write = await ask({ type: "write", changes });
    assert.ok(write.ok, JSON.stringify(write));
    const doc = vscode.workspace.textDocuments.find(document => document.uri.toString() === inA(path).toString());
    assert.ok(doc);
    assert.equal(doc.getText(), result.files[path]);
    assert.equal(doc.isDirty, true);
    assert.equal(readFileSync(inA(path).fsPath, "utf8"), disk);
    const replay = await ask({ type: "write", changes });
    assert.equal(replay.ok, false);
    await revertAll();
  });

  it("a refused component preview clears an earlier token write authorization", async () => {
    const token = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    assert.ok(token.ok, JSON.stringify(token));
    const result = token.value as EditResult;
    assert.equal(result.refused, undefined);
    const component = await ask({ type: "core", fn: "componentSet", args: [{ id: "button", set: { "contract.properties": { enabled: { type: "boolean", default: "invalid" } } } }] });
    assert.ok(component.ok, JSON.stringify(component));
    assert.ok((component.value as EditResult).refused);
    const stale = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(stale.ok, false);
    assert.deepEqual(dirty(), []);
  });

  it("a late component preview cannot replace a newer token authorization", async () => {
    const project = airframe.projects.projectFor(inA("airframe.yaml"));
    assert.ok(project);
    const original = project.core;
    const componentSet = original.componentSet.bind(original);
    let release: (() => void) | undefined;
    const gate = new Promise<void>(resolve => { release = resolve; });
    assert.ok(release);
    let hasEntered = false;
    project.core = new Proxy(original, {
      get(target, key, receiver) {
        if (key === "componentSet") return async (...args: Parameters<typeof componentSet>) => {
          const result = await componentSet(...args);
          hasEntered = true;
          await gate;
          return result;
        };
        return Reflect.get(target, key, receiver);
      },
    });
    let older: Promise<Reply> | undefined;
    try {
      older = ask({ type: "core", fn: "componentSet", args: [{ id: "button", set: { noun: "Older component draft" } }] });
      await waitFor("the older component result held before delivery", () => hasEntered);
      const newer = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
      assert.ok(newer.ok, JSON.stringify(newer));
      const result = newer.value as EditResult;
      assert.equal(result.refused, undefined);
      release();
      const prior = await older;
      assert.ok(prior.ok, JSON.stringify(prior));
      const write = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
      assert.ok(write.ok, JSON.stringify(write));
      await revertAll();
    } finally {
      release();
      await older?.catch(() => undefined);
      project.core = original;
    }
  });

  it("creates a missing output empty on disk, its text unsaved", async () => {
    const css = "web/src/generated/tokens.css";
    const was = readFileSync(inA(css).fsPath, "utf8");
    // An output is regenerated whole, so it is the same whether or not one is there.
    const want = (await expected("a", { $value: "{gray.600}" })).generated[css];
    assert.ok(want?.includes("--accent: var(--gray-600);"));
    rmSync(inA(css).fsPath);
    try {
      // The page starts again, so it reads the files as the last revert left them.
      await focus(inA(APP_CSS));
      await vscode.commands.executeCommand("airframe.showTokens", "accent");
      await status("the page afresh", (s) => s.route === "#/tokens/accent" && s.text.includes("brand colour"));
      panel().testPreview("accent", { $value: '"{gray.600}"' });
      await status("the preview", (s) => s.preview && s.status === "");
      panel().testApply();
      await status("the applied status", (s) => s.status.startsWith("Applied: changed "));
      assert.equal(statSync(inA(css).fsPath).size, 0, "the new output is not empty on disk");
      const doc = vscode.workspace.textDocuments.find((d) => d.uri.toString() === inA(css).toString());
      assert.ok(doc?.isDirty, "the new output is not changed in the editor");
      assert.equal(doc.getText(), want);
      await revertAll();
    } finally {
      writeFileSync(inA(css).fsPath, was);
    }
  });

  it("refuses an apply after the source was typed in", async () => {
    await focus(inA(APP_CSS));
    // Not the value just applied and reverted: the page may not have read the revert yet.
    panel().testPreview("accent", { $value: '"{gray.900}"' });
    await status("the preview", (s) => s.preview && s.status === "");
    const doc = await vscode.workspace.openTextDocument(inA(SEMANTIC));
    const typed = new vscode.WorkspaceEdit();
    typed.insert(doc.uri, doc.positionAt(doc.getText().length), "\n");
    assert.ok(await vscode.workspace.applyEdit(typed));
    const text = doc.getText();
    panel().testApply();
    await status("the refusal", (s) => s.status.startsWith("Not written"));
    assert.equal(doc.getText(), text);
    assert.deepEqual(dirty().map((d) => d.uri.path), [doc.uri.path], "only the typed buffer is dirty");

    // And the extension's own check: an edit held, then its source typed in.
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    assert.equal(held.ok, true, JSON.stringify(held));
    const result = (held as { value: EditResult }).value;
    const more = new vscode.WorkspaceEdit();
    more.insert(doc.uri, doc.positionAt(doc.getText().length), "\n");
    assert.ok(await vscode.workspace.applyEdit(more));
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false);
    assert.equal(reply.ok ? "" : reply.name, "PanelRefusal");
    assert.equal(reply.ok ? "" : reply.error, EDITED_NOTICE);
    assert.deepEqual(dirty().map((d) => d.uri.path), [doc.uri.path]);
    await revertAll();
  });

  it("refuses an apply whose re-run differs from the preview", async () => {
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    assert.equal(held.ok, true, JSON.stringify(held));
    const result = (held as { value: EditResult }).value;
    // Not a source of the edit, but it changes what the edit regenerates.
    const doc = await vscode.workspace.openTextDocument(inA("design-system/tokens/primitive.tokens.json"));
    const at = doc.getText().indexOf("0.98");
    assert.ok(at >= 0);
    const typed = new vscode.WorkspaceEdit();
    typed.replace(doc.uri, new vscode.Range(doc.positionAt(at), doc.positionAt(at + 4)), "0.97");
    assert.ok(await vscode.workspace.applyEdit(typed));
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false);
    assert.match(reply.ok ? "" : reply.error, /preview/);
    assert.deepEqual(dirty().map((d) => d.uri.path), [doc.uri.path]);
    await revertAll();
  });

  it("previews on unsaved text", async () => {
    const marker = "Typed into the editor, not saved";
    const doc = await vscode.workspace.openTextDocument(inA(SEMANTIC));
    const at = doc.getText().indexOf("The brand colour, for primary actions.");
    assert.ok(at >= 0);
    const typed = new vscode.WorkspaceEdit();
    typed.replace(doc.uri, new vscode.Range(doc.positionAt(at), doc.positionAt(at + "The brand colour".length)), marker);
    assert.ok(await vscode.workspace.applyEdit(typed));
    await focus(inA(APP_CSS));
    await vscode.commands.executeCommand("airframe.showTokens", "accent");
    await status("the typed description", (s) => s.project === "a" && s.text.includes(marker));
    await revertAll();
  });

  it("clears a switched project preview and refuses its held apply", async () => {
    await focus(inA(APP_CSS));
    panel().testPreview("accent", ACCENT);
    await status("the preview in a", (s) => s.project === "a" && s.preview && s.status === "");
    // An edit held for a, as the preview left it.
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    const result = (held as { value: EditResult }).value;
    await focus(inB(APP_CSS));
    // Switching projects removes the old draft/preview, so there is no stale
    // Apply button to press. Wait for b's fresh form, then exercise the held write.
    await status("project b with a fresh form", (s) =>
      s.project === "b" && !s.preview && s.status === "" && s.text.includes("Preview"));
    const forged = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(forged.ok, false);
    assert.equal(forged.ok ? "" : forged.name, "PanelRefusal");
    assert.deepEqual(dirty().map((d) => d.uri.path), [], "nothing is dirty");
    assert.ok(readFileSync(inB(SEMANTIC).fsPath, "utf8").includes(PANEL_B_DESCRIPTION), "b's token file is its own");
  });

  it("refuses disallowed messages", async () => {
    await focus(inA(APP_CSS));
    await status("project a", (s) => s.project === "a");
    const diff = await ask({ type: "core", fn: "diff", args: [] });
    assert.equal(diff.ok, false);
    const scope = await ask({ type: "core", fn: "scope", args: [] });
    assert.equal(scope.ok, false);
    const disk = readFileSync(inA(SEMANTIC).fsPath, "utf8");
    const forged = await ask({ type: "write", changes: { [SEMANTIC]: "{}\n" } });
    assert.equal(forged.ok, false);
    assert.equal(forged.ok ? "" : forged.name, "PanelRefusal");
    const config = await ask({ type: "write", changes: { ".vscode/settings.json": "{}\n" } });
    assert.equal(config.ok, false);
    // A held edit, changed by the page before it asks to write it.
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    const result = (held as { value: EditResult }).value;
    const altered = Object.fromEntries(Object.entries({ ...result.files, ...result.generated }).map(([p, t]) => [p, `${t}/* injected */`]));
    const reply = await ask({ type: "write", changes: altered });
    assert.equal(reply.ok, false);
    // Core speaks only of the extension's files: a files key in the arguments is refused.
    const files = await ask({ type: "core", fn: "values", args: [{ files: { "airframe.yaml": "version: 1\n" } }] });
    assert.equal(files.ok, false);
    assert.equal(readFileSync(inA(SEMANTIC).fsPath, "utf8"), disk);
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
  });

  it("the Usages button runs the Usages command", async () => {
    await focus(inA(APP_CSS));
    await status("project a", (s) => s.project === "a");
    await panel().testReceive({ type: "usages", token: "accent" });
    // The Usages quick pick opens; accepting its first item opens that usage.
    const before = vscode.window.activeTextEditor?.document.uri.toString();
    await waitFor(
      "a usage of accent opened from the quick pick",
      () => {
        void vscode.commands.executeCommand("workbench.action.acceptSelectedQuickOpenItem");
        const e = vscode.window.activeTextEditor;
        if (!e || e.document.uri.toString() === before) return false;
        return e.document.lineAt(e.selection.active.line).text.includes("accent");
      },
    );
  });

  it("a preview that settles after a switch away and back holds nothing", async () => {
    await focus(inA(APP_CSS));
    await status("project a", (s) => s.project === "a");
    const p = airframe.projects.projectFor(inA("airframe.yaml"));
    assert.ok(p);
    const gate = holdCore(p);
    let settled = false;
    const late = ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] }).then((r) => {
      settled = true;
      return r;
    });
    await focus(inB(APP_CSS));
    await status("project b", (s) => s.project === "b");
    await focus(inA(APP_CSS));
    await status("project a again", (s) => s.project === "a");
    assert.equal(settled, false, "the preview settled before the switch: the test proves nothing");
    gate();
    const held = await late;
    assert.equal(held.ok, true, JSON.stringify(held));
    const result = (held as { value: EditResult }).value;
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false, "a write of the late preview was applied");
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
  });

  it("a write in flight when the panel switches away and back applies nothing", async () => {
    await focus(inA(APP_CSS));
    await status("project a", (s) => s.project === "a");
    const p = airframe.projects.projectFor(inA("airframe.yaml"));
    assert.ok(p);
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    const result = (held as { value: EditResult }).value;
    const gate = holdCore(p);
    let settled = false;
    const write = ask({ type: "write", changes: { ...result.files, ...result.generated } }).then((r) => {
      settled = true;
      return r;
    });
    await focus(inB(APP_CSS));
    await status("project b", (s) => s.project === "b");
    await focus(inA(APP_CSS));
    await status("project a again", (s) => s.project === "a");
    assert.equal(settled, false, "the write settled before the switch: the test proves nothing");
    gate();
    const reply = await write;
    assert.equal(reply.ok, false, "the write in flight was applied");
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
  });

  it("never writes into .git or .vscode, whatever the config says", async () => {
    await focus(inEvil(APP_CSS));
    await status("project evil", (s) => s.project === "evil");
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    assert.equal(held.ok, true, JSON.stringify(held));
    const result = (held as { value: EditResult }).value;
    for (const o of EVIL_OUTPUTS) assert.ok(Object.hasOwn(result.generated, o), `the edit does not regenerate ${o}`);
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false);
    assert.equal(reply.ok ? "" : reply.name, "PanelRefusal");
    assert.match(reply.ok ? "" : reply.error, /\.git folder|\.vscode folder/);
    // And through the page's own Apply.
    panel().testPreview("accent", { $value: '"{gray.600}"' });
    await status("the preview", (s) => s.project === "evil" && s.preview && s.status === "");
    panel().testApply();
    await status("the refusal", (s) => s.status.startsWith("Not written"));
    for (const o of EVIL_OUTPUTS) assert.equal(existsSync(inEvil(o).fsPath), false, `${o} was written`);
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
  });

  it("never writes through a folder that links into .git", async function () {
    const link = inLinked(LINKED_DIR).fsPath;
    if (!existsSync(link) || !lstatSync(link).isSymbolicLink()) {
      // fixtures.ts could not make the link (Windows without the privilege).
      this.skip();
    }
    await focus(inLinked(APP_CSS));
    await status("project linked", (s) => s.project === "linked");
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    assert.equal(held.ok, true, JSON.stringify(held));
    const result = (held as { value: EditResult }).value;
    assert.ok(Object.hasOwn(result.generated, LINKED_OUTPUT), `the edit does not regenerate ${LINKED_OUTPUT}`);
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false);
    assert.equal(reply.ok ? "" : reply.name, "PanelRefusal");
    assert.match(reply.ok ? "" : reply.error, /leads to \.git\/hooks\/pre-commit/);
    assert.deepEqual(readdirSync(inLinked(".git/hooks").fsPath), [], "something was written into .git/hooks");
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
  });

  it("never writes through a link whose target is missing", async function () {
    if (!lstatSync(inDangling("out.css").fsPath, { throwIfNoEntry: false })?.isSymbolicLink()) {
      // fixtures.ts could not make the links (Windows without the privilege).
      this.skip();
    }
    await focus(inDangling(APP_CSS));
    await status("project dangling", (s) => s.project === "dangling");
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    assert.equal(held.ok, true, JSON.stringify(held));
    const result = (held as { value: EditResult }).value;
    for (const o of DANGLING_OUTPUTS) assert.ok(Object.hasOwn(result.generated, o), `the edit does not regenerate ${o}`);
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false);
    assert.equal(reply.ok ? "" : reply.name, "PanelRefusal");
    assert.match(reply.ok ? "" : reply.error, /is a link to something that does not exist/);
    // And through the page's own Apply.
    panel().testPreview("accent", { $value: '"{gray.600}"' });
    await status("the preview", (s) => s.project === "dangling" && s.preview && s.status === "");
    panel().testApply();
    await status("the refusal", (s) => s.status.startsWith("Not written"));
    assert.deepEqual(readdirSync(inDangling(".git/hooks").fsPath), [], "something was created under .git/hooks");
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
  });

  it("opens a project whose file names it would never write", async () => {
    const p = airframe.projects.projectFor(inNames("airframe.yaml"));
    assert.ok(p);
    const files = await airframe.projects.files(p);
    for (const f of NAMES_FILES) assert.ok(Object.hasOwn(files, f), `${f} is not one of the project's files`);
    // Started afresh on names, so the page's first read is names's own.
    await focus(inNames(APP_CSS));
    await vscode.commands.executeCommand("airframe.showTokens", "accent");
    const s = await status("project names, its accent shown", (x) => x.project === "names" && (x.text.includes(NAMES_DESCRIPTION) || x.text.includes("could not read")));
    assert.ok(s.text.includes(NAMES_DESCRIPTION), `the panel did not read names: ${s.text.slice(0, 300)}`);
    assert.doesNotMatch(s.notice, /could not|invisible|Could not/);
  });

  it("a write held from before the panel was hidden is refused once it is shown again", async () => {
    await focus(inA(APP_CSS));
    await status("project a", (s) => s.project === "a");
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    assert.equal(held.ok, true, JSON.stringify(held));
    const result = (held as { value: EditResult }).value;
    // Another tab in the panel's column hides it.
    await vscode.window.showTextDocument(inA(SEMANTIC), { viewColumn: vscode.ViewColumn.Two, preview: false });
    await waitFor("the panel hidden", () => !panel().panel.visible);
    await vscode.commands.executeCommand("airframe.showTokens");
    await waitFor("the panel shown again", () => panel().panel.visible);
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false, "the stale write was applied");
    assert.equal(reply.ok ? "" : reply.name, "PanelRefusal");
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
    await closeTabs(inA(SEMANTIC));
  });

  it("survives the project disappearing", async () => {
    await focus(inGone(APP_CSS));
    await status("project gone", (s) => s.project === "gone");
    const held = await ask({ type: "core", fn: "tokenSet", args: [{ name: "accent", set: ACCENT_SET }] });
    const result = (held as { value: EditResult }).value;
    rmSync(inGone("airframe.yaml").fsPath);
    await status("no project", (s) => s.project === "");
    const reply = await ask({ type: "write", changes: { ...result.files, ...result.generated } });
    assert.equal(reply.ok, false);
    assert.match(reply.ok ? "" : reply.error, /No Airframe project is open/);
    const read = await ask({ type: "readAll" });
    assert.equal(read.ok, false);
    assert.deepEqual(dirty().map((d) => d.uri.path), []);
    // The panel is still there, and follows the editor back to a project.
    await focus(inA(APP_CSS));
    await status("project a again", (s) => s.project === "a");
  });
});
