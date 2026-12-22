// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// Airframe's ShellHost (src/shell-adapter.ts): what the shared shell shows
// of Airframe.

import { h, render } from "preact";
import { afterEach, describe, expect, it } from "vitest";

import { keepDraft } from "../../src/drafts.ts";
import { hrefFor, route } from "../../src/router.ts";
import { shellHost, subtitleFor } from "../../src/shell-adapter.ts";
import { subtitle } from "../../src/shell.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
import { app, createProject, newProjectBlocker, newProjectOpen } from "../../src/store.ts";

afterEach(() => {
  subtitle.value = "";
  render(null, document.body);
  delete (globalThis as Record<string, unknown>)["__TAURI_INTERNALS__"];
});

describe("Airframe's shell host", () => {
  it("names Airframe and its links, and the menu's Open Folder… shortcut", () => {
    expect(shellHost.name).toBe("Airframe");
    expect(shellHost.projectFile).toBe("airframe.yaml");
    expect(shellHost.docs).toBe("https://airframe.uijig.com/guides/app/");
    expect(shellHost.source).toBe("https://github.com/c65llc/airframe");
    expect(shellHost.openFolderKbd).toBe("⌘O");
  });

  it("says what a link followed here opens, for the start screen", () => {
    const at = route.value;
    for (const [to, words] of [
      [{ name: "tokens", token: "accent" }, "the token accent"],
      [{ name: "tokenEdit", token: "accent" }, "the token accent"],
      [{ name: "usages", token: "accent" }, "the token accent"],
      [{ name: "components", component: "button" }, "the component button"],
      [{ name: "componentEdit", component: "button" }, "the component button"],
      [{ name: "contrastEdit", rule: "button-text" }, "the contrast rule button-text"],
      [{ name: "tokens" }, null],
      [{ name: "lint" }, null],
    ] as const) {
      route.value = to;
      expect(shellHost.linkedTo()).toBe(words);
    }
    route.value = at;
  });

  it("switches between its six views, and Problems is the Lint view", () => {
    expect(shellHost.views.map((v) => [v.label, hrefFor(v.to)])).toEqual([
      ["Tokens", "#/tokens"],
      ["Modes", "#/modes"],
      ["Contrast", "#/contrast"],
      ["Components", "#/components"],
      ["Diff", "#/diff"],
      ["Specimen", "#/specimen"],
    ]);
    expect(shellHost.problems).toEqual({ to: { name: "lint" }, isView: true });
  });

  it("says whether the edits are saved, then the selection", () => {
    expect(shellHost.subtitle).toBe(subtitleFor);
    expect(subtitleFor({ name: "contrast" }, false)).toBe("Saved");
    expect(subtitleFor({ name: "contrast" }, true)).toBe("View only");
    subtitle.value = "button";
    expect(subtitleFor({ name: "components" }, false)).toBe("Saved · button");
    expect(subtitleFor({ name: "tokens", token: "color.bg" }, true)).toBe("View only · color.bg");
  });

  it("offers Import CSS…, Format Files, Build Outputs, Export for Figma, Export Specimen Sheets, Declare Starboard Widget…, Retire Treatment… and Extract Patterns… on an open project, not in VS Code, and a recent row says only how it lints", () => {
    expect(shellHost.commands()).toEqual([]);
    // The host alone, not opened: opening lints, through a worker jsdom lacks.
    const host = createMemoryHost({ "airframe.yaml": "version: 1\n" }, { name: "p" });
    app.host.value = host;
    expect(shellHost.commands().map((c) => [c.id, c.label, c.menu])).toEqual([
      ["import-css", "Import CSS…", "file"],
      ["undo-edit", "Undo Last Edit", "project"],
      ["redo-edit", "Redo Last Edit", "project"],
      ["format", "Format Files", "project"],
      ["build", "Build Outputs", "project"],
      ["export-figma", "Export for Figma", "project"],
      ["export-specimen", "Export Specimen Sheets", "project"],
      ["declare-widget", "Declare Starboard Widget…", "project"],
      ["retire-treatment", "Retire Treatment…", "project"],
      ["extract-patterns", "Extract Patterns…", "project"],
    ]);
    app.host.value = Object.assign(host, { kind: "vscode" as const });
    expect(shellHost.commands()).toEqual([]);
    app.host.value = null;
    expect(shellHost.nativeMenu).toBeNull();
    expect(shellHost.recentCounts({ errors: 1, warnings: 0 } as Parameters<typeof shellHost.recentCounts>[0])).toBeNull();
  });

  it("offers New Project… with no project open where a browser writes folders, and it opens the dialog", () => {
    const g = globalThis as unknown as Record<string, unknown>;
    g["showDirectoryPicker"] = () => Promise.reject(new DOMException("cancelled", "AbortError"));
    try {
      const commands = shellHost.commands();
      expect(commands.map((c) => [c.id, c.label, c.menu, c.enabled])).toEqual([["new-project", "New Project…", "file", true]]);
      commands[0]?.run();
      expect(newProjectOpen.value).toBe(true);
    } finally {
      newProjectOpen.value = false;
      delete g["showDirectoryPicker"];
    }
  });

  it("says why New Project cannot run, and runs nothing then", async () => {
    expect(newProjectBlocker()).toMatch(/needs the desktop app or a browser that edits folders in place/);
    expect(newProjectBlocker(true)).toBeNull();
    await createProject("minimal");
    expect(app.notice.value).toMatch(/needs the desktop app/);
    app.notice.value = null;
  });

  it("draws an external link with ExternalLink: a link in a browser, text in the desktop app", () => {
    render(h(shellHost.ExternalLink, { href: "https://example.test", external: true, children: "Docs" }), document.body);
    expect(document.body.querySelector("a")?.getAttribute("href")).toBe("https://example.test");
    (globalThis as Record<string, unknown>)["__TAURI_INTERNALS__"] = {};
    render(h(shellHost.ExternalLink, { href: "https://example.test", external: true, children: "Docs" }), document.body);
    expect(document.body.querySelector("a")).toBeNull();
    expect(document.body.textContent).toBe("Docs: https://example.test");
  });

  it("is the browser's outside the desktop app", () => {
    expect(shellHost.desktop()).toBeNull();
    expect(shellHost.cliSetup()).toBeNull();
    expect(shellHost.notice()).toBeNull();
    expect(shellHost.pendingChanges()).toBe(0);
    // What is typed and not saved is lost with the project too, so closing it asks.
    keepDraft("a form", "typed");
    expect(shellHost.pendingChanges()).toBe(1);
    keepDraft("a form", undefined);
  });
});
