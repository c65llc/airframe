// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The view-only host, ported from Starboard's tests: a picked or dropped
// folder, read as core.scope says, whose edits collect for download.

import { strFromU8, unzipSync } from "fflate";
import { describe, expect, it } from "vitest";

import { DeletionRefusedError, NoProjectError } from "../../src/host/host.ts";
import { fromDirectoryInput, fromDrop } from "../../src/host/readonly.ts";
import type { DropEntry } from "../../src/host/readonly.ts";
import { fakeScope as scope } from "./fake-scope.ts";

/** picked is what <input webkitdirectory> gives for a folder: Files with webkitRelativePath. */
function picked(top: string, files: Record<string, string>, lastModified = 5): File[] {
  return Object.entries(files).map(([path, text]) => {
    const file = new File([text], path.split("/").pop() as string, { lastModified });
    Object.defineProperty(file, "webkitRelativePath", { value: `${top}/${path}` });
    return file;
  });
}

const project = {
  "airframe.yaml": "version: 1\ncontent: ds\n",
  "ds/a.tokens.json": "{}\n",
  "web/src/app.css": ".a {}\n",
  "README.md": "not read\n",
};

describe("fromDirectoryInput", () => {
  it("opens the picked folder view-only, with project-relative paths", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", project), { scope });
    expect(host.kind).toBe("readonly");
    expect(host.canWrite).toBe(false);
    expect(host.name).toBe("brand-kit");
    expect(await host.readAll()).toEqual({
      "airframe.yaml": "version: 1\ncontent: ds\n",
      "ds/a.tokens.json": "{}\n",
      "web/src/app.css": ".a {}\n",
    });
    expect(await host.stat("ds/a.tokens.json")).toEqual({ mtime: 5, size: 3 });
    expect(await host.stat("nope.md")).toBeNull();
  });

  it("finds the project inside a picked parent folder", async () => {
    const files = picked("Projects", Object.fromEntries(Object.entries(project).map(([p, t]) => [`brand-kit/${p}`, t])));
    const host = await fromDirectoryInput(files, { scope });
    expect(host.name).toBe("brand-kit");
    expect(Object.keys(await host.readAll())).toContain("airframe.yaml");
  });

  it("never reads node_modules or .git, even where scope walks", async () => {
    const host = await fromDirectoryInput(
      picked("brand-kit", { ...project, "web/src/node_modules/kit/x.css": "x", ".git/HEAD": "x", "node_modules/y/z.css": "x" }),
      { scope },
    );
    expect(Object.keys(await host.readAll()).sort()).toEqual(["airframe.yaml", "ds/a.tokens.json", "web/src/app.css"]);
  });

  it("refuses a folder with no airframe.yaml", async () => {
    await expect(fromDirectoryInput(picked("photos", { "a.jpg": "x" }), { scope })).rejects.toBeInstanceOf(NoProjectError);
  });
});

describe("pending changes", () => {
  it("write collects changes instead of writing, and readAll shows them", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", project), { scope });
    await host.write({ "ds/a.tokens.json": "{ }\n" });
    await host.write({ "out/tokens.css": ":root {}\n" });
    await host.write({ "ds/a.tokens.json": "{  }\n" });
    expect(host.pending).toEqual({ "ds/a.tokens.json": "{  }\n", "out/tokens.css": ":root {}\n" });
    const files = await host.readAll();
    expect(files["ds/a.tokens.json"]).toBe("{  }\n");
    expect(files["out/tokens.css"]).toBe(":root {}\n");
    // The folder on disk is unchanged, so its stamp is too.
    expect(await host.stat("ds/a.tokens.json")).toEqual({ mtime: 5, size: 3 });
  });

  it("read gives any picked file, beyond what scope reaches, with changes over it", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", { ...project, "starboard.yaml": "version: 1\n" }), { scope });
    expect(await host.readAll()).not.toHaveProperty("starboard.yaml");
    expect(await host.read("starboard.yaml")).toBe("version: 1\n");
    expect(await host.read("missing.yaml")).toBeNull();
    await host.write({ "ds/a.tokens.json": "{ }\n" });
    expect(await host.read("ds/a.tokens.json")).toBe("{ }\n");
    host.clearPending();
    expect(await host.read("ds/a.tokens.json")).toBe("{ }\n");
  });

  it("refuses to delete anything", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", project), { scope });
    await expect(host.write({ "ds/a.tokens.json": null })).rejects.toBeInstanceOf(DeletionRefusedError);
    // One the app made is only forgotten.
    await host.write({ "ds/made.json": "{}" });
    expect(host.summary()).toContain("ds/made.json");
    await host.write({ "ds/made.json": null });
    expect(await host.read("ds/made.json")).toBeNull();
    expect(host.summary()).not.toContain("ds/made.json");
    expect(host.pending).toEqual({});
  });

  it("downloadPending gives one changed file as itself", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", project), { scope });
    await host.write({ "ds/a.tokens.json": "{ }\n" });
    expect(host.downloadName()).toBe("a.tokens.json");
    expect(host.downloadPath()).toBe("ds/a.tokens.json");
    const blob = host.downloadPending();
    expect(blob.type).toBe("text/plain");
    expect(await blob.text()).toBe("{ }\n");
  });

  it("downloadPending gives several files as a zip with project-relative paths, the same bytes every time", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", project), { scope });
    await host.write({ "ds/a.tokens.json": "{ }\n", "out/tokens.css": ":root {}\n" });
    expect(host.downloadName()).toBe("brand-kit-changes.zip");
    expect(host.downloadPath()).toBeNull();
    const blob = host.downloadPending();
    expect(blob.type).toBe("application/zip");
    const zip = unzipSync(new Uint8Array(await blob.arrayBuffer()));
    expect(Object.fromEntries(Object.entries(zip).map(([p, b]) => [p, strFromU8(b)]))).toEqual({
      "ds/a.tokens.json": "{ }\n",
      "out/tokens.css": ":root {}\n",
    });
    const again = new Uint8Array(await host.downloadPending().arrayBuffer());
    expect(again).toEqual(new Uint8Array(await blob.arrayBuffer()));
  });

  it("clearPending forgets the changes once downloaded, but the app keeps showing them", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", project), { scope });
    await host.write({ "ds/a.tokens.json": "{ }\n" });
    host.clearPending();
    expect(host.pending).toEqual({});
    expect(host.summary()).toEqual([]);
    expect((await host.readAll())["ds/a.tokens.json"]).toBe("{ }\n");
  });

  it("after a download, the same changes download again until the next edit", async () => {
    const host = await fromDirectoryInput(picked("brand-kit", project), { scope });
    expect(host.isDownloaded()).toBe(false);
    await host.write({ "ds/a.tokens.json": "{ }\n", "out/tokens.css": "x\n" });
    const first = await host.downloadPending().arrayBuffer();
    host.clearPending();
    expect(host.isDownloaded()).toBe(true);
    expect(host.downloadSummary()).toEqual(["ds/a.tokens.json", "out/tokens.css"]);
    expect(new Uint8Array(await host.downloadPending().arrayBuffer())).toEqual(new Uint8Array(first));
    await host.write({}); // a save that carries nothing is not an edit
    expect(host.isDownloaded()).toBe(true);
    await host.write({ "web/src/app.css": ".b {}\n" });
    expect(host.isDownloaded()).toBe(false);
    expect(host.downloadSummary()).toEqual(["web/src/app.css"]);
  });
});

describe("fromDrop", () => {
  // Entries as webkitGetAsEntry gives them; readEntries answers in batches.
  function dirEntry(name: string, children: DropEntry[]): DropEntry {
    let batches = [children.slice(0, 1), children.slice(1), []];
    return {
      isFile: false,
      isDirectory: true,
      name,
      createReader: () => ({
        readEntries: (ok: (entries: DropEntry[]) => void) => {
          const [next = [], ...rest] = batches;
          batches = rest;
          ok(next);
        },
      }),
    };
  }
  function fileEntry(name: string, text: string): DropEntry {
    return { isFile: true, isDirectory: false, name, file: (ok: (f: File) => void) => ok(new File([text], name)) };
  }
  function items(...entries: DropEntry[]): DataTransferItemList {
    return Object.assign(
      entries.map((e) => ({ kind: "file", webkitGetAsEntry: () => e })),
      { length: entries.length },
    ) as unknown as DataTransferItemList;
  }

  it("opens a dropped project folder, never reading node_modules", async () => {
    let listedPackages = false;
    const packages = dirEntry("node_modules", [fileEntry("x.css", "x")]);
    const watched: DropEntry = {
      ...packages,
      createReader: () => {
        listedPackages = true;
        return (packages.createReader as NonNullable<DropEntry["createReader"]>)();
      },
    };
    const root = dirEntry("brand-kit", [
      fileEntry("airframe.yaml", "version: 1\ncontent: ds\n"),
      dirEntry("ds", [fileEntry("a.tokens.json", "{}\n")]),
      watched,
    ]);
    const host = await fromDrop(items(root), { scope });
    expect(host.name).toBe("brand-kit");
    expect(await host.readAll()).toEqual({ "airframe.yaml": "version: 1\ncontent: ds\n", "ds/a.tokens.json": "{}\n" });
    expect(listedPackages).toBe(false);
  });

  it("asks for a folder when files are dropped", async () => {
    await expect(fromDrop(items(fileEntry("airframe.yaml", "")), { scope })).rejects.toThrow(/Drop the project folder/);
  });
});
