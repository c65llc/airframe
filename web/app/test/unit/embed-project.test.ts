// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, render } from "preact";
import { useState } from "preact/hooks";
import { act } from "preact/test-utils";
import { afterAll, beforeAll, beforeEach, expect, it, vi } from "vitest";
import type { MockInstance } from "vitest";
import type { FromExtension } from "../../src/host/vscode-messages.ts";

const channel = vi.hoisted(() => ({
  request: vi.fn(), post: vi.fn(),
  handlers: new Map<string, (message: FromExtension) => void>(),
}));
vi.mock("../../src/components/Toasts.tsx", () => ({ Toasts: () => null }));
vi.mock("../../src/core.ts", () => ({ getCore: () => ({}) }));
vi.mock("../../src/embed/channel.ts", () => ({ getChannel: () => ({
  request: channel.request, post: channel.post,
  on: (type: string, handler: (message: FromExtension) => void) => channel.handlers.set(type, handler),
}) }));
vi.mock("../../src/views/TokenEdit.tsx", () => ({ TokenEdit: Draft }));

// The view's local state must belong to one project, even when its route and files match.
function Draft() {
  const [text, setText] = useState("Original");
  return h("input", { value: text, onInput: (event: Event) => setText((event.currentTarget as HTMLInputElement).value) });
}

let app: typeof import("../../src/store.ts").app;
let open: MockInstance<typeof app.open>;
let originalHost: typeof app.host.value;
let root: HTMLElement;

async function project(name: string) {
  const handler = channel.handlers.get("project");
  if (!handler) throw new Error("Missing project message handler");
  await act(async () => { handler({ type: "project", name }); });
}

beforeAll(async () => {
  ({ app } = await import("../../src/store.ts"));
  originalHost = app.host.value;
  open = vi.spyOn(app, "open").mockImplementation(async (host) => { app.host.value = host; });
  document.body.innerHTML = '<div id="app"></div><script id="airframe-embed" type="application/json">{"project":"demo","route":"tokens/accent/edit"}</script>';
  const element = document.getElementById("app");
  if (!element) throw new Error("Missing embedded root");
  root = element;
  await act(async () => { await import("../../src/embed.tsx"); });
});

beforeEach(async () => {
  open.mockReset().mockImplementation(async (host) => { app.host.value = host; });
  app.notice.value = null;
  await project("demo");
  open.mockClear();
});

afterAll(async () => {
  await act(async () => { render(null, root); });
  document.body.innerHTML = "";
  app.host.value = originalHost;
  vi.restoreAllMocks();
});

it("replaces the embedded host and draft for a same-name project switch", async () => {
  const firstHost = app.host.value;
  const input = root.querySelector("input");
  if (!input) throw new Error("Missing draft input");
  await act(async () => {
    input.value = "Old project draft";
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
  await project("demo");
  expect(open).toHaveBeenCalledTimes(1);
  expect(app.host.value).not.toBe(firstHost);
  expect(root.querySelector("input")?.value).toBe("Original");
});

it("hides the previous draft while a new project is opening", async () => {
  let finish!: () => void;
  const pending = new Promise<void>((resolve) => { finish = resolve; });
  open.mockImplementationOnce(async (host) => { await pending; app.host.value = host; });
  await project("next");
  try {
    expect(root.querySelector("input")).toBeNull();
    expect(root.textContent).toContain("Reading the project");
  } finally {
    await act(async () => { finish(); await pending; });
  }
});

it("shows the project read failure and a recovery action", async () => {
  open.mockRejectedValueOnce(new Error("Permission denied"));
  await project("unreadable");
  expect(root.querySelector("input")).toBeNull();
  expect(root.textContent).toContain("Permission denied");
  expect(root.textContent).toContain("Reopen the token panel");
});

it("ignores an older project read error after a newer project opened", async () => {
  let reject!: (error: Error) => void;
  const pending = new Promise<void>((_resolve, no) => { reject = no; });
  void pending.catch(() => undefined);
  open.mockReturnValueOnce(pending);
  await project("older");
  await project("newer");
  await act(async () => { reject(new Error("Older project failed")); });
  expect(root.querySelector("input")?.value).toBe("Original");
  expect(root.textContent).not.toContain("Older project failed");
  expect(app.host.value?.name).toBe("newer");
});


it("ignores an older reload error after switching projects", async () => {
  let reject!: (error: Error) => void;
  const pending = new Promise<void>((_resolve, no) => { reject = no; });
  const reload = vi.spyOn(app, "reload").mockReturnValue(pending);
  try {
    const handler = channel.handlers.get("reload");
    if (!handler) throw new Error("Missing reload message handler");
    await act(async () => { handler({ type: "reload" }); });
    await project("newer");
    await act(async () => { reject(new Error("Previous project read failed")); });
    expect(app.notice.value).toBeNull();
  } finally {
    reload.mockRestore();
  }
});

it("offers component inventory and authoring beside tokens and contrast", async () => {
  const { availableRoutes } = await import("../../src/router.ts");
  expect([...availableRoutes.value ?? []].sort()).toEqual(["componentEdit", "components", "contrast", "contrastEdit", "tokenEdit", "tokens"]);
  const tab = [...root.querySelectorAll("nav a")].find(link => link.textContent === "Components");
  expect(tab?.getAttribute("href")).toBe("#/components");
});
