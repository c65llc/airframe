// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { describe, expect, it } from "vitest";

import { checkChanges, DeletionRefusedError, InvalidPathError, MAX_OUTPUT_BYTES, NoProjectError, selectFiles } from "../../src/host/host.ts";
import type { ScopeFn } from "../../src/host/host.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
import { empty, fakeScope, tree } from "./fake-scope.ts";

const folder = {
  "airframe.yaml": "version: 1\ncontent: ds\n",
  "ds/a.tokens.json": "{}\n",
  "ds/components/button.yaml": "id: button\nimplementations: {web: impl/Button.tsx}\n",
  "web/src/app.css": ".a { color: var(--a); }\n",
  "gantry.yaml": "version: 1\n",
  "docs/rulings/tab-strip.md": "---\nid: tab-strip\n---\n",
  "docs/other.md": "not a ruling\n",
  "impl/Button.tsx": "export {}\n",
  "out/tokens.css": ":root {}\n",
  "out/big.css": "x".repeat(MAX_OUTPUT_BYTES + 1),
  "notes/todo.txt": "unrelated\n",
};

describe("selectFiles", () => {
  it("reads what scope says, asking again as each answer names more", async () => {
    const t = tree(folder);
    const { files, listedOnly } = await selectFiles(t, fakeScope);
    expect(Object.keys(files).sort()).toEqual([
      "airframe.yaml",
      "docs/rulings/tab-strip.md",
      "ds/a.tokens.json",
      "ds/components/button.yaml",
      "gantry.yaml",
      "impl/Button.tsx",
      "out/tokens.css",
      "web/src/app.css",
    ]);
    expect(files["impl/Button.tsx"]).toBe("");
    expect([...listedOnly]).toEqual(["impl/Button.tsx"]);
    expect(t.walks).toEqual(["ds", "web/src", "docs/rulings"]);
    expect(t.reads).not.toContain("notes/todo.txt");
    expect(t.reads).not.toContain("impl/Button.tsx");
    expect(t.probes).toContain("impl/Gone.tsx");
  });

  it("gives what it walked and was named, for a host that watches the folder", async () => {
    const { watched } = await selectFiles(tree(folder), fakeScope);
    expect(watched.dirs).toEqual(["docs/rulings", "ds", "web/src"]);
    expect(watched.files).toContain("airframe.yaml");
    expect(watched.files).toContain("gantry.yaml");
    expect(watched.files).toContain("out/tokens.css");
    expect(watched.files).not.toContain("notes/todo.txt");
  });

  it("leaves out an output over 1 MiB, and never reads it", async () => {
    const t = tree(folder);
    const { files } = await selectFiles(t, fakeScope);
    expect(files).not.toHaveProperty("out/big.css");
    expect(t.reads).not.toContain("out/big.css");
  });

  it("walks each directory once, however often scope names it", async () => {
    const t = tree(folder);
    await selectFiles(t, fakeScope);
    expect(new Set(t.walks).size).toBe(t.walks.length);
  });

  it("stops when scope names nothing more", async () => {
    let asked = 0;
    const scope: ScopeFn = () => {
      asked++;
      return Promise.resolve(empty);
    };
    const { files } = await selectFiles(tree({ "airframe.yaml": "version: 1\n" }), scope);
    expect(files).toEqual({ "airframe.yaml": "version: 1\n" });
    expect(asked).toBe(1);
  });
});

describe("checkChanges", () => {
  it("refuses any deletion: Airframe never deletes a file", () => {
    expect(() => checkChanges({ "ds/a.tokens.json": "{}\n", "out/tokens.css": ":root {}\n" })).not.toThrow();
    expect(() => checkChanges({ "out/tokens.css": null })).toThrow(DeletionRefusedError);
  });

  it("refuses a path that is not a clean path from the project root", () => {
    for (const p of ["", "/abs", "a/../b", "a//b", "a\\b", "./a"]) {
      expect(() => checkChanges({ [p]: "x" }), p).toThrow(InvalidPathError);
    }
  });
});

describe("the memory host", () => {
  it("refuses a project without airframe.yaml, as the folder hosts do", async () => {
    const host = createMemoryHost({ "ds/a.tokens.json": "{}\n" }, { name: "loose" });
    await expect(host.readAll()).rejects.toBeInstanceOf(NoProjectError);
    await expect(host.readAll()).rejects.toThrow(/^loose has no airframe\.yaml/);
  });

  it("reads one file, or null for a missing one", async () => {
    const host = createMemoryHost({ "airframe.yaml": "version: 1\n" }, { name: "p" });
    expect(await host.read("airframe.yaml")).toBe("version: 1\n");
    expect(await host.read("nope.md")).toBeNull();
  });

  it("writes sources and outputs, advancing each file's stamp, and refuses a deletion", async () => {
    const host = createMemoryHost({ "airframe.yaml": "version: 1\n", "out/tokens.css": "old\n" }, { name: "p" });
    const before = await host.stat("out/tokens.css");
    await host.write({ "out/tokens.css": "new\n", "out/new.css": "x\n" });
    expect(await host.read("out/tokens.css")).toBe("new\n");
    expect(await host.read("out/new.css")).toBe("x\n");
    expect((await host.stat("out/tokens.css"))?.mtime).toBeGreaterThan(before?.mtime ?? 0);
    await expect(host.write({ "out/tokens.css": null })).rejects.toBeInstanceOf(DeletionRefusedError);
    expect(await host.read("out/tokens.css")).toBe("new\n");
  });

  it("view only, writes nothing", async () => {
    const host = createMemoryHost({ "airframe.yaml": "version: 1\n" }, { name: "p", canWrite: false });
    await host.write({ "a.css": "x" });
    expect(await host.read("a.css")).toBeNull();
  });
});
