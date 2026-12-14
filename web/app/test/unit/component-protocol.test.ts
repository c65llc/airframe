// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { describe, expect, it } from "vitest";
import { createChannel } from "../../src/embed/channel.ts";
import { vscodeCore } from "../../src/host/vscode.ts";
import { checkToExtension } from "../../src/host/vscode-messages.ts";

const request = (fn: string, args: unknown[]) => ({ type: "core", id: 1, fn, args });

describe("bounded native component protocol", () => {
  it.each([
    request("components", []),
    request("componentSet", [{ id: "outline-row", set: { "contract.properties": { text: { type: "string", default: "Café 🐟" } } } }]),
    request("componentSet", [{ id: "outline-row", set: { contract: null }, create: false }]),
    request("componentSet", [{ id: "outline-row", set: { "contract.properties": { files: { type: "string", default: "" } } }, create: true }]),
  ])("accepts the declared component call %#", value => {
    expect(checkToExtension(value)).toEqual({ ok: true, value });
  });

  it.each([
    request("components", [{}]),
    request("components", [{ files: { "airframe.yaml": "forged" } }]),
    request("componentSet", []),
    request("componentSet", [{ id: "outline-row", set: {} }, {}]),
    request("componentSet", [null]),
    request("componentSet", [{ set: {} }]),
    request("componentSet", [{ id: "", set: {} }]),
    request("componentSet", [{ id: 1, set: {} }]),
    request("componentSet", [{ id: "outline-row", set: [] }]),
    request("componentSet", [{ id: "outline-row", set: null }]),
    request("componentSet", [{ id: "outline-row", set: {}, create: "true" }]),
    request("componentSet", [{ id: "outline-row", set: {}, create: 1 }]),
    request("componentSet", [{ id: "outline-row", set: {}, file: "arbitrary.yaml" }]),
    ...["files", "base", "head"].map(key => request("componentSet", [{ id: "outline-row", set: {}, [key]: {} }])),
    request("componentRemove", [{ id: "outline-row" }]),
    request("diff", [{}]),
  ])("refuses malformed or unrelated component call %#", value => {
    expect(checkToExtension(value).ok).toBe(false);
  });

  it("forwards only component arguments and returns the extension's own reply", async () => {
    const posts: Record<string, unknown>[] = [];
    const target = new EventTarget();
    const channel = createChannel({ postMessage: message => posts.push(message as Record<string, unknown>) }, target);
    const core = vscodeCore(channel);
    const files = { "airframe.yaml": "untrusted webview source" };
    const args = { id: "outline-row", set: { "contract.states": { disabled: { enabled: false } } }, create: true };
    const read = core.components(files);
    expect(posts[0]).toMatchObject({ type: "core", fn: "components", args: [] });
    target.dispatchEvent(Object.assign(new Event("message"), { data: { type: "reply", id: posts[0]?.id, ok: true, value: { components: [], platforms: [] } } }));
    expect(await read).toEqual({ components: [], platforms: [] });
    const edit = core.componentSet(files, args);
    expect(posts[1]).toMatchObject({ type: "core", fn: "componentSet", args: [args] });
    expect(JSON.stringify(posts)).not.toContain("untrusted webview source");
    target.dispatchEvent(Object.assign(new Event("message"), { data: { type: "reply", id: posts[1]?.id, ok: true, value: { files: {}, refused: "Fix the component definition and preview again." } } }));
    await expect(edit).resolves.toMatchObject({ refused: "Fix the component definition and preview again." });
  });
});
