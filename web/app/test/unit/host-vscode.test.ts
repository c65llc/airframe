// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The VS Code host and core proxy over a Channel whose api is a fake: the
// test records what the webview posts and plays the extension's replies.

import { describe, expect, it } from "vitest";

import { createChannel } from "../../src/embed/channel.ts";
import { DeletionRefusedError, VendoredBaseError } from "../../src/host/host.ts";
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

  it("write refuses the vendored base copy without posting", async () => {
    const { posts, channel } = setup();
    const h = new VscodeHost(channel, "proj");
    await expect(h.write({ "a.json": "x", ".airframe/base/app-design/airframe.yaml": "x" })).rejects.toBeInstanceOf(VendoredBaseError);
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

describe("a malformed message for a pending request", () => {
  /** pendingStat starts a request and reports whether it has settled. */
  function pendingStat() {
    const s = setup();
    const p = new VscodeHost(s.channel, "proj").stat("a");
    const state = { settled: false };
    void p.then(
      () => (state.settled = true),
      () => (state.settled = true),
    );
    return { ...s, p, state, id: idOf(s.posts) };
  }

  it("ok that is not a boolean leaves the request pending", async () => {
    const { dispatch, state, id, p } = pendingStat();
    dispatch({ type: "reply", id, ok: "yes", value: { mtime: 1, size: 1 } });
    await Promise.resolve();
    expect(state.settled).toBe(false);
    dispatch({ type: "reply", id, ok: true, value: null });
    expect(await p).toBeNull();
  });

  it("a failed reply without its name leaves the request pending", async () => {
    const { dispatch, state, id, p } = pendingStat();
    dispatch({ type: "reply", id, ok: false, error: "x" });
    await Promise.resolve();
    expect(state.settled).toBe(false);
    dispatch({ type: "reply", id, ok: true, value: null });
    expect(await p).toBeNull();
  });

  it("a project push without a string name does not reach the handlers", () => {
    const { channel, dispatch } = setup();
    const heard: unknown[] = [];
    channel.on("project", (m) => heard.push(m));
    dispatch({ type: "project", name: 7 });
    dispatch({ type: "project" });
    expect(heard).toEqual([]);
    dispatch({ type: "project", name: "p" });
    expect(heard).toEqual([{ type: "project", name: "p" }]);
  });

  it("an unknown push type does not reach the handlers", () => {
    const { channel, dispatch } = setup();
    let n = 0;
    channel.on("reload", () => n++);
    dispatch({ type: "reloadd" });
    dispatch("reload");
    expect(n).toBe(0);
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
