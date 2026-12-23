// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { describe, expect, it, vi } from "vitest";

import { DeletionRefusedError, NoProjectError } from "../../src/host/host.ts";
import type { ScopeFn } from "../../src/host/host.ts";
import {
  canOpenInPlace,
  memoryRecentStore,
  openFolder,
  PermissionDeniedError,
  reconnect,
  rememberSummary,
  restoreRecent,
  summaryRecorder,
} from "../../src/host/fsaccess.ts";
import { FakeDir, folder } from "./fake-fs.ts";
import { fakeScope } from "./fake-scope.ts";

// The host tests' core.scope stands in for the real one (host.test.ts's
// fakeScope): content root ds/, consumers under web/src/, gantry.yaml and
// its rulings, an implementation and an output.
const scope = fakeScope;

function project() {
  return folder("brand-kit", {
    "airframe.yaml": "version: 1\ncontent: ds\n",
    "ds/a.tokens.json": "{}\n",
    "ds/components/button.yaml": "id: button\nimplementations: {web: impl/Button.tsx}\n",
    "web/src/app.css": ".a { color: var(--a); }\n",
    "web/src/node_modules/kit/x.css": ".k {}\n",
    "gantry.yaml": "version: 1\n",
    "docs/rulings/tab-strip.md": "---\nid: tab-strip\n---\n",
    "impl/Button.tsx": "export {}\n",
    "out/tokens.css": ":root {}\n",
    "notes/todo.txt": "unrelated\n",
    "node_modules/x/package.json": "{}\n",
    "dist/bundle.js": "x",
    ".git/HEAD": "ref: refs/heads/main\n",
  });
}

describe("feature detection", () => {
  it("edits in place only where showDirectoryPicker exists", () => {
    expect(canOpenInPlace({ showDirectoryPicker: () => undefined })).toBe(true);
    expect(canOpenInPlace({})).toBe(false);
  });
});

describe("openFolder", () => {
  it("asks for a read-write folder and remembers it", async () => {
    const dir = project();
    const store = memoryRecentStore();
    const modes: string[] = [];
    const host = await openFolder({
      scope,
      store,
      picker: (opts) => {
        modes.push(opts.mode);
        return Promise.resolve(dir);
      },
    });
    expect(modes).toEqual(["readwrite"]);
    expect(host.kind).toBe("fsaccess");
    expect(host.name).toBe("brand-kit");
    expect(host.canWrite).toBe(true);
    const recent = await restoreRecent({ store });
    expect(recent.map((r) => [r.id, r.name, r.permission])).toEqual([[host.recentId, "brand-kit", "granted"]]);
  });

  it("opening the same folder again keeps one recent entry", async () => {
    const dir = project();
    const store = memoryRecentStore();
    const a = await openFolder({ scope, store, picker: () => Promise.resolve(dir) });
    const b = await openFolder({ scope, store, picker: () => Promise.resolve(dir) });
    expect(b.recentId).toBe(a.recentId);
    expect(await restoreRecent({ store })).toHaveLength(1);
  });

  it("refuses a folder without airframe.yaml", async () => {
    const dir = folder("photos", { "a.jpg": "x" });
    await expect(
      openFolder({ scope, store: memoryRecentStore(), picker: () => Promise.resolve(dir) }),
    ).rejects.toBeInstanceOf(NoProjectError);
  });
});

describe("restoreRecent and reconnect", () => {
  async function remembered(permission: "granted" | "prompt" | "denied") {
    const dir = project();
    const store = memoryRecentStore();
    await openFolder({ scope, store, picker: () => Promise.resolve(dir) });
    dir.permission = permission; // as after a reload
    return { dir, store };
  }

  it("reports a remembered folder's permission without asking for it", async () => {
    const { dir, store } = await remembered("prompt");
    const [entry] = await restoreRecent({ store });
    expect(entry?.permission).toBe("prompt");
    expect(dir.requests).toEqual([]);
  });

  it("reconnect asks for read-write permission and opens the folder when granted", async () => {
    const { dir, store } = await remembered("prompt");
    dir.answer = "granted";
    const [entry] = await restoreRecent({ store });
    if (!entry) throw new Error("no recent entry");
    const host = await reconnect(entry, { scope, store });
    expect(dir.requests).toEqual(["readwrite"]);
    expect(host.name).toBe("brand-kit");
    expect(Object.keys(await host.readAll())).toContain("ds/a.tokens.json");
  });

  it("reconnect rejects with PermissionDeniedError, never silently, when denied", async () => {
    const { dir, store } = await remembered("prompt");
    dir.answer = "denied";
    const [entry] = await restoreRecent({ store });
    if (!entry) throw new Error("no recent entry");
    const err = await reconnect(entry, { scope, store }).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(PermissionDeniedError);
    expect((err as Error).message).toMatch(/Reconnect folder/);
  });

  it("reconnect rejects when the prompt is dismissed (prompt stays prompt)", async () => {
    const { dir, store } = await remembered("prompt");
    dir.answer = "prompt";
    const [entry] = await restoreRecent({ store });
    if (!entry) throw new Error("no recent entry");
    await expect(reconnect(entry, { scope, store })).rejects.toBeInstanceOf(PermissionDeniedError);
  });

  it("rememberSummary stores the lint summary shown in Recent", async () => {
    const { store } = await remembered("granted");
    const [entry] = await restoreRecent({ store });
    if (!entry) throw new Error("no recent entry");
    await rememberSummary(entry.id, { errors: 0, warnings: 1 }, { store });
    const [again] = await restoreRecent({ store });
    expect(again?.summary).toEqual({ errors: 0, warnings: 1 });
  });

  it("rememberSummary writes nothing when the summary is unchanged", async () => {
    const { store } = await remembered("granted");
    let saves = 0;
    const counting = { load: () => store.load(), save: (r: Parameters<typeof store.save>[0]) => (saves++, store.save(r)) };
    const [entry] = await restoreRecent({ store });
    if (!entry) throw new Error("no recent entry");
    const summary = { errors: 0, warnings: 1 };
    await rememberSummary(entry.id, summary, { store: counting });
    await rememberSummary(entry.id, { ...summary }, { store: counting });
    expect(saves).toBe(1);
    await rememberSummary(entry.id, { ...summary, warnings: 0 }, { store: counting });
    expect(saves).toBe(2);
  });
});

describe("summaryRecorder", () => {
  it("writes in order, one at a time, skips counts already written, and retries counts whose write failed", async () => {
    const writes: string[] = [];
    let fail = true;
    const gates: (() => void)[] = [];
    const record = summaryRecorder(async (id, s) => {
      await new Promise<void>((resolve) => gates.push(resolve));
      if (fail) {
        fail = false;
        throw new Error("IndexedDB is unavailable");
      }
      writes.push(`${id}:${s.errors}`);
    });
    const s = (errors: number) => ({ errors, warnings: 0 });
    const a = record("r", s(1)); // fails
    const b = record("r", s(1)); // retried, as the first never landed
    const c = record("r", s(2));
    const d = record("r", s(2)); // already written by then: skipped
    for (let i = 0; i < 3; i++) {
      await new Promise((r) => setTimeout(r, 0));
      expect(gates).toHaveLength(i + 1); // one write at a time
      gates[i]?.();
    }
    await Promise.all([a, b, c, d]);
    expect(writes).toEqual(["r:1", "r:2"]);
    expect(gates).toHaveLength(3);
  });
});

describe("the fsaccess host", () => {
  async function opened(opts: { canMove?: boolean } = {}) {
    const dir = opts.canMove === false ? folder("brand-kit", {}, { canMove: false }) : project();
    if (opts.canMove === false) {
      for (const [path, text] of Object.entries({ "airframe.yaml": "version: 1\n", "ds/a.tokens.json": "{}\n" })) dir.put(path, text);
    }
    const host = await openFolder({ scope, store: memoryRecentStore(), picker: () => Promise.resolve(dir) });
    dir.log.ops.length = 0;
    return { dir, host };
  }

  it("readAll reads what scope says the project reaches, and gives an implementation by name", async () => {
    const { dir, host } = await opened();
    const files = await host.readAll();
    expect(files).toEqual({
      "airframe.yaml": "version: 1\ncontent: ds\n",
      "ds/a.tokens.json": "{}\n",
      "ds/components/button.yaml": "id: button\nimplementations: {web: impl/Button.tsx}\n",
      "web/src/app.css": ".a { color: var(--a); }\n",
      "gantry.yaml": "version: 1\n",
      "docs/rulings/tab-strip.md": "---\nid: tab-strip\n---\n",
      "impl/Button.tsx": "",
      "out/tokens.css": ":root {}\n",
    });
    expect([...host.listedOnly()]).toEqual(["impl/Button.tsx"]);
    const read = dir.log.ops.filter((op) => op.startsWith("getFile")).map((op) => op.slice("getFile ".length));
    expect(read).not.toContain("notes/todo.txt");
    expect(read).not.toContain("impl/Button.tsx");
  });

  it("readAll lists only the directories scope walks, and never node_modules or .git", async () => {
    const { dir, host } = await opened();
    await host.readAll();
    const listed = dir.log.ops.filter((op) => op.startsWith("list ")).sort();
    expect(listed).toEqual(["list docs/rulings", "list ds", "list ds/components", "list web/src"]);
  });

  it("readAll walks the whole folder but .git and node_modules when scope says the project can reach anywhere", async () => {
    const whole: ScopeFn = (files) =>
      Promise.resolve({ content: "ds", walk: ["."], named: [], read: Object.keys(files), present: [], outputs: [] });
    const dir = project();
    const host = await openFolder({ scope: whole, store: memoryRecentStore(), picker: () => Promise.resolve(dir) });
    dir.log.ops.length = 0;
    const files = await host.readAll();
    expect(files["dist/bundle.js"]).toBe("x");
    const listed = dir.log.ops.filter((op) => op.startsWith("list "));
    expect(listed).toContain("list dist");
    expect(listed.filter((op) => op.includes(".git") || op.includes("node_modules"))).toEqual([]);
  });

  it("readAll lists nothing under a walked directory that is missing or a file", async () => {
    const odd: ScopeFn = (files) =>
      Promise.resolve({ content: "ds", walk: ["ds", "gone/deeper", "notes/todo.txt"], named: ["notes/todo.txt/x"], read: Object.keys(files), present: [], outputs: [] });
    const dir = project();
    const host = await openFolder({ scope: odd, store: memoryRecentStore(), picker: () => Promise.resolve(dir) });
    expect(Object.keys(await host.readAll()).sort()).toEqual(["airframe.yaml", "ds/a.tokens.json", "ds/components/button.yaml"]);
  });

  it("a named file the browser refuses to open counts as missing, as the CLI finds no such file", async () => {
    const refusing: ScopeFn = (files) =>
      Promise.resolve({
        content: "ds", walk: [],
        named: ["impl/Button.tsx ", "impl/Button.", "impl/Button.tsx", "impl/secret.tsx", "bad:dir/x.tsx"],
        read: [],
        present: Object.keys(files).filter((p) => p.startsWith("impl/")),
        outputs: [],
      });
    const dir = project();
    dir.put("impl/secret.tsx", "x");
    dir.log.denied = ["impl/secret.tsx"];
    const host = await openFolder({ scope: refusing, store: memoryRecentStore(), picker: () => Promise.resolve(dir) });
    const files = await host.readAll();
    expect(Object.keys(files).filter((p) => p.startsWith("impl/"))).toEqual(["impl/Button.tsx"]);
    expect(await host.stat("impl/Button.tsx ")).toBeNull();
    expect(await host.read("bad:dir/x.tsx")).toBeNull();
  });

  it("stat gives the modified time and size, or null", async () => {
    const { dir, host } = await opened();
    dir.put("ds/a.tokens.json", "{\"a\": 1}\n", 42);
    expect(await host.stat("ds/a.tokens.json")).toEqual({ mtime: 42, size: 9 });
    expect(await host.stat("ds/nope.json")).toBeNull();
    expect(await host.stat("nope/deeper.json")).toBeNull();
  });

  it("read gives one file's text, or null", async () => {
    const { dir, host } = await opened();
    dir.put("ds/a.tokens.json", "{}\n", 43);
    expect(await host.read("ds/a.tokens.json")).toBe("{}\n");
    expect(await host.read("ds/nope.json")).toBeNull();
    expect(await host.read("nope/deeper.json")).toBeNull();
  });

  it("writes each file, sources and regenerated outputs, through a temporary file and move()", async () => {
    const { dir, host } = await opened();
    await host.write({ "ds/a.tokens.json": "{ }\n", "out/tokens.css": ":root { --a: red; }\n", "out/new/x.kt": "x\n" });
    expect(dir.read("ds/a.tokens.json")).toBe("{ }\n");
    expect(dir.read("out/tokens.css")).toBe(":root { --a: red; }\n");
    expect(dir.read("out/new/x.kt")).toBe("x\n");
    expect(dir.log.ops).toContain("move ds/.a.tokens.json.airframe-tmp -> a.tokens.json");
    expect(dir.files().some((p) => p.endsWith(".airframe-tmp"))).toBe(false);
  });

  it("overwrites in place, and removes the temporary file, where move() is missing", async () => {
    const { dir, host } = await opened({ canMove: false });
    await host.write({ "ds/a.tokens.json": "t\n" });
    expect(dir.read("ds/a.tokens.json")).toBe("t\n");
    expect(dir.log.ops).toContain("remove ds/.a.tokens.json.airframe-tmp");
    expect(dir.files().some((p) => p.endsWith(".airframe-tmp"))).toBe(false);
  });

  it("removes the temporary file when writing it fails", async () => {
    const { dir, host } = await opened();
    dir.log.failWrite = ".a.tokens.json.airframe-tmp";
    await expect(host.write({ "ds/a.tokens.json": "x\n" })).rejects.toThrow(/disk full/);
    expect(dir.files().some((p) => p.endsWith(".airframe-tmp"))).toBe(false);
    expect(dir.read("ds/a.tokens.json")).toBe("{}\n");
  });

  it("readAll never reads a temporary file left by a crash", async () => {
    const { dir, host } = await opened();
    dir.put("ds/.a.tokens.json.airframe-tmp", "half a fi");
    expect(Object.keys(await host.readAll()).some((p) => p.endsWith(".airframe-tmp"))).toBe(false);
  });

  it("deletes nothing, and refuses the whole write that asks to", async () => {
    const { dir, host } = await opened();
    await expect(host.write({ "ds/a.tokens.json": "x\n", "out/tokens.css": null })).rejects.toBeInstanceOf(DeletionRefusedError);
    // A file this host made goes with the edit that made it, while it holds what the host wrote.
    await host.write({ "ds/made/new.json": "{}" });
    await host.write({ "ds/made/new.json": null });
    expect(await host.stat("ds/made/new.json")).toBeNull();
    expect(dir.read("ds/a.tokens.json")).toBe("{}\n");
    expect(dir.read("out/tokens.css")).toBe(":root {}\n");
  });

  it("still knows a file it made as its own when deleting it failed", async () => {
    const { host } = await opened();
    const made = "ds/made/new.json";
    await host.write({ [made]: "x\n" });
    const refused = vi.spyOn(FakeDir.prototype, "removeEntry").mockRejectedValueOnce(new DOMException("access was refused", "NotAllowedError"));
    await expect(host.write({ [made]: null })).rejects.toThrow("access was refused");
    refused.mockRestore();
    await host.write({ [made]: null });
    expect(await host.stat(made)).toBeNull();
  });

  it("deletes a file it made again, as Save again does when the rest of a save failed", async () => {
    const { dir, host } = await opened();
    const made = "ds/made/new.json";
    await host.write({ [made]: "x\n" });
    await host.write({ [made]: null });
    await host.write({ [made]: null });
    dir.put(made, "theirs\n");
    await expect(host.write({ [made]: null })).rejects.toBeInstanceOf(DeletionRefusedError);
    expect(dir.read(made)).toBe("theirs\n");
  });

  it("refuses paths outside the project", async () => {
    const { host } = await opened();
    await expect(host.write({ "../escape.txt": "x" })).rejects.toThrow(/not a path inside the project/);
  });
});
