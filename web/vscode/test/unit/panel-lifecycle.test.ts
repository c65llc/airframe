// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AirframeCore } from "@c65llc/airframe-core";
import type * as vscode from "vscode";
import { Uri } from "vscode";
import { disk, memoryConfigWatch } from "./vscode-stub.ts";
import { TokenPanel } from "../../src/panel.ts";
import { Projects } from "../../src/projects.ts";

const harness = vi.hoisted(() => {
  const state = { ready: false, messages: [] as unknown[], editor: undefined as ((event: unknown) => void) | undefined };
  const disposable = () => ({ dispose: () => undefined });
  const panel = {
    visible: true,
    webview: {
      html: "", cspSource: "vscode-webview://test",
      asWebviewUri: (uri: unknown) => uri,
      onDidReceiveMessage: disposable,
      postMessage: async (message: unknown) => { if (state.ready) state.messages.push(message); return state.ready; },
    },
    onDidChangeViewState: disposable, onDidDispose: disposable,
    reveal: () => undefined, dispose: () => undefined,
  };
  return { state, panel };
});
vi.mock("vscode", async (original) => {
  const actual = await original<typeof import("./vscode-stub.ts")>();
  return { ...actual, ViewColumn: { Beside: -2 }, window: { ...actual.window,
    createWebviewPanel: () => harness.panel,
    onDidChangeActiveTextEditor: (listener: (event: unknown) => void) => { harness.state.editor = listener; return { dispose: () => undefined }; },
  } };
});

let projects: Projects;
beforeEach(async () => {
  vi.stubEnv("AIRFRAME_PANEL_TEST", "1");
  harness.state.ready = false; harness.state.messages.length = 0;
  disk.clear();
  for (const name of ["a", "b"]) disk.set(`/w/${name}/airframe.yaml`, new TextEncoder().encode("version: 1\n"));
  projects = new Projects(() => ({ close: () => undefined }) as unknown as AirframeCore, memoryConfigWatch);
  await projects.refresh();
  await TokenPanel.show({ extensionUri: Uri.file("/extension") } as vscode.ExtensionContext, projects, "accent");
});
afterEach(() => { TokenPanel.current?.dispose(); projects.dispose(); vi.useRealTimers(); vi.unstubAllEnvs(); });

describe("panel ready synchronization", () => {
  it("recovers a project switch whose message was dropped before the page became ready", async () => {
    harness.state.editor?.({ document: { uri: Uri.file("/w/b/app.css") } });
    expect(harness.state.messages).toEqual([]);
    harness.state.ready = true;
    await TokenPanel.current?.testReceive({ type: "ready" });
    expect(harness.state.messages).toEqual([{ type: "project", name: "b" }]);
  });
  it("keeps the initial token route without reloading an unchanged project", async () => {
    harness.state.ready = true;
    await TokenPanel.current?.testReceive({ type: "ready" });
    expect(harness.state.messages).toEqual([]);
    expect(harness.panel.webview.html).toContain("tokens/accent");
  });
  it("reports no project if the selected project disappeared before readiness", async () => {
    harness.state.editor?.({ document: { uri: Uri.file("/w/b/app.css") } });
    disk.delete("/w/b/airframe.yaml"); await projects.refresh();
    harness.state.ready = true;
    await TokenPanel.current?.testReceive({ type: "ready" });
    expect(harness.state.messages).toEqual([{ type: "project", name: "" }]);
  });
});

describe("reload ownership across page renders", () => {
  it("does not deliver the previous page's queued reload to a freshly rendered token page", async () => {
    vi.useFakeTimers();
    harness.state.ready = true;
    const project = projects.all()[0];
    if (!project) throw new Error("Missing fixture project");
    projects.invalidate(project);
    await TokenPanel.show({ extensionUri: Uri.file("/extension") } as vscode.ExtensionContext, projects, "surface");
    await vi.runAllTimersAsync();
    expect(harness.state.messages).toEqual([]);
  });

  it("still reloads for a new file invalidation after the replacement page is rendered", async () => {
    vi.useFakeTimers();
    harness.state.ready = true;
    const project = projects.all()[0];
    if (!project) throw new Error("Missing fixture project");
    projects.invalidate(project);
    await TokenPanel.show({ extensionUri: Uri.file("/extension") } as vscode.ExtensionContext, projects, "surface");
    projects.invalidate(project);
    await vi.runAllTimersAsync();
    expect(harness.state.messages).toEqual([{ type: "reload" }]);
  });
});


describe("native variant test action synchronization", () => {
  it("clears the previous refusal before posting another variant action", () => {
    harness.state.ready = true;
    const panel = TokenPanel.current; expect(panel).toBeDefined();
    if (!panel) throw new Error("Missing test panel");
    panel.testStatus = {project: "a", route: "#/components/outline-row/edit", status: "", notice: "", text: "refused: duplicate ID", preview: true};
    panel.testComponentVariants("outline-row", [{kind: "id", index: 1, value: ""}]);
    expect(panel.testStatus).toBeUndefined();
    expect(harness.state.messages).toEqual([{type: "test-component-variants", component: "outline-row", actions: [{kind: "id", index: 1, value: ""}]}]);
  });

  it("ignores a status from before the asked-for preview, until the page starts again", async () => {
    harness.state.ready = true;
    const panel = TokenPanel.current;
    if (!panel) throw new Error("Missing test panel");
    await panel.testReceive({type: "ready"});
    const shown = {type: "test-status", project: "a", route: "#/contrast/body/edit", status: "", notice: "", text: "", preview: true, canApply: true};
    panel.testContrastPreview("body", {remove: true});
    await panel.testReceive({...shown, drives: 0});
    expect(panel.testStatus).toBeUndefined();
    await panel.testReceive({...shown, drives: 1});
    expect(panel.testStatus?.preview).toBe(true);
    panel.testContrastPreview("body", {remove: true});
    await panel.testReceive({type: "ready"});
    await panel.testReceive({...shown, preview: false, drives: 0});
    expect(panel.testStatus?.preview).toBe(false);
  });
});

describe("explicit panel snapshot refresh", () => {
  it("reads the current scoped project before a delayed watcher notification", async () => {
    harness.state.ready = true;
    const project = projects.all()[0];
    const panel = TokenPanel.current;
    if (!project || !panel) throw new Error("Missing fixture project or panel");
    const old = { "airframe.yaml": "version: 1\n", "generated/tokens.css": "old" };
    const current = { "airframe.yaml": "version: 1\n" };
    const read = vi.spyOn(project.host, "readAll").mockResolvedValueOnce(old).mockResolvedValueOnce(current);
    expect(await projects.files(project)).toEqual(old);
    // Providers keep their cache until a watcher signals the change.
    expect(await projects.files(project)).toEqual(old);
    const result = await panel.testRequest({ type: "readAll", id: 43 });
    expect(result.ok).toBe(true);
    if (!result.ok) throw new Error(result.error);
    expect(result.value).toEqual(current);
    expect(await projects.files(project)).toEqual(current);
    expect(read).toHaveBeenCalledTimes(2);
  });
});
