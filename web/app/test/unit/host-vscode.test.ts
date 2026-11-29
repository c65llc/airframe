// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The VS Code host and core proxy over a Channel whose api is a fake: the
// test records what the webview posts and plays the extension's replies.

import { describe, expect, it } from "vitest";

import { createChannel } from "../../src/embed/channel.ts";
import { DeletionRefusedError } from "../../src/host/host.ts";
import { VscodeHost, vscodeCore } from "../../src/host/vscode.ts";

/** idOf is the id of the first message the webview posted. */
function idOf(posts: Record<string, unknown>[]): unknown {
  return posts[0]?.["id"];
}

function setup() {
  const posts: Record<string, unknown>[] = [];
  const target = new EventTarget();
  const channel = createChannel({ postMessage: (m) => posts.push(m as Record<string, unknown>) }, target);
  const dispatch = (data: unknown) => target.dispatchEvent(Object.assign(new Event("message"), { data }));
  return { posts, channel, dispatch };
}

describe("VscodeHost", () => {
  it("readAll sends readAll and returns the reply's files", async () => {
    const { posts, channel, dispatch } = setup();
    const h = new VscodeHost(channel, "proj");
    const p = h.readAll();
    expect(posts).toHaveLength(1);
    expect(posts[0]).toMatchObject({ type: "readAll" });
    dispatch({ type: "reply", id: idOf(posts), ok: true, value: { "airframe.yaml": "v" } });
    expect(await p).toEqual({ "airframe.yaml": "v" });
    expect(h.name).toBe("proj");
    expect(h.kind).toBe("vscode");
    expect(h.reloadedNotice).toBe("Reloaded: the editor's files changed");
  });

  it("write refuses a deletion without posting", async () => {
    const { posts, channel } = setup();
    const h = new VscodeHost(channel, "proj");
    await expect(h.write({ a: null })).rejects.toBeInstanceOf(DeletionRefusedError);
    expect(posts).toHaveLength(0);
  });

  it("write sends the text changes", async () => {
    const { posts, channel, dispatch } = setup();
    const h = new VscodeHost(channel, "proj");
    const p = h.write({ "a.json": "x" });
    expect(posts[0]).toMatchObject({ type: "write", changes: { "a.json": "x" } });
    dispatch({ type: "reply", id: idOf(posts), ok: true, value: null });
    await p;
  });

  it("showUsages posts usages", () => {
    const { posts, channel } = setup();
    new VscodeHost(channel, "proj").showUsages("gap");
    expect(posts).toEqual([{ type: "usages", token: "gap" }]);
  });

  it("a refused reply rejects with its name", async () => {
    const { posts, channel, dispatch } = setup();
    const p = new VscodeHost(channel, "proj").stat("a");
    dispatch({ type: "reply", id: idOf(posts), ok: false, error: "x", name: "PanelRefusal" });
    await expect(p).rejects.toMatchObject({ name: "PanelRefusal", message: "x" });
  });

  it("an unchecked message is ignored", async () => {
    const { posts, channel, dispatch } = setup();
    const p = new VscodeHost(channel, "proj").stat("a");
    let settled = false;
    void p.then(
      () => (settled = true),
      () => (settled = true),
    );
    expect(() => dispatch({ type: "reply", id: "x" })).not.toThrow();
    await Promise.resolve();
    expect(settled).toBe(false);
    dispatch({ type: "reply", id: idOf(posts), ok: true, value: null });
    expect(await p).toBeNull();
  });
});

describe("channel.on", () => {
  it("hears its type until stopped", () => {
    const { channel, dispatch } = setup();
    let n = 0;
    const stop = channel.on("reload", () => n++);
    dispatch({ type: "reload" });
    dispatch({ type: "project", name: "p" });
    stop();
    dispatch({ type: "reload" });
    expect(n).toBe(1);
  });
});

describe("vscodeCore", () => {
  it("the core proxy drops files", async () => {
    const { posts, channel, dispatch } = setup();
    const core = vscodeCore(channel);
    const p = core.tokenSet({ a: "x" }, { name: "gap", set: {} });
    expect(posts[0]).toMatchObject({ type: "core", fn: "tokenSet", args: [{ name: "gap", set: {} }] });
    dispatch({ type: "reply", id: idOf(posts), ok: true, value: { files: {} } });
    expect(await p).toEqual({ files: {} });
  });

  it("other core calls throw", () => {
    const core = vscodeCore(setup().channel);
    expect(() => core.diff({}, {})).toThrow(/not available in the VS Code panel/);
    expect(() => core.close()).not.toThrow();
  });
});
