// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. WorkspaceHost against the real
// airframe.wasm: core.scope picks the files, the skipped folders stay out,
// and unsaved buffers are laid over the disk.

import { afterAll, beforeEach, describe, expect, it } from "vitest";

import { WorkspaceHost } from "../../src/host.ts";
import { Uri } from "vscode";

import { core, loadProject } from "./wasm.ts";
import type { ScopeResult } from "@c65llc/airframe-core";

import { disk, listed, symlinks } from "./vscode-stub.ts";

afterAll(() => core.close());

beforeEach(() => {
  disk.clear();
  symlinks.clear();
  listed.length = 0;
  loadProject("/p", {
    "README.md": "not reached",
    ".git/HEAD": "ref: refs/heads/main\n",
    "web/src/node_modules/pkg/x.css": ".x { color: var(--nope); }\n",
    "elsewhere/stray.css": ".y { color: var(--nope); }\n",
  });
});

const host = () => new WorkspaceHost(Uri.file("/p"), (files) => core.scope(files));

describe("WorkspaceHost", () => {
  it("reads what core.scope names, and only that", async () => {
    const files = await host().readAll();
    expect(Object.keys(files)).toContain("airframe.yaml");
    expect(Object.keys(files)).toContain("design-system/tokens/semantic.tokens.json");
    expect(Object.keys(files)).toContain("web/src/app.css");
    expect(Object.keys(files)).toContain("web/src/generated/tokens.css");
    expect(Object.keys(files)).not.toContain("README.md");
    expect(Object.keys(files)).not.toContain("elsewhere/stray.css");
  });

  it("skips .git and node_modules at any depth, even where a consumer glob matches", async () => {
    const files = await host().readAll();
    for (const name of Object.keys(files)) {
      expect(name.split("/")).not.toContain(".git");
      expect(name.split("/")).not.toContain("node_modules");
    }
  });

  it("reads an unsaved buffer instead of the file, and the file again once it is cleared", async () => {
    const h = host();
    const disked = (await h.readAll())["web/src/app.css"];
    h.overlay("web/src/app.css", ".z { color: var(--ink); }\n");
    expect((await h.readAll())["web/src/app.css"]).toBe(".z { color: var(--ink); }\n");
    expect(h.overlaid()).toEqual(["web/src/app.css"]);
    h.overlay("web/src/app.css", null);
    expect((await h.readAll())["web/src/app.css"]).toBe(disked);
    expect(h.overlaid()).toEqual([]);
  });

  it("lists a buffer whose file is not on disk, and an overlaid airframe.yaml rescopes", async () => {
    const h = host();
    h.overlay("web/src/new.css", ".n { color: var(--ink); }\n");
    expect((await h.readAll())["web/src/new.css"]).toBe(".n { color: var(--ink); }\n");
    const config = new TextDecoder().decode(disk.get("/p/airframe.yaml"));
    h.overlay("airframe.yaml", config.replace('"design-system/**/*.css"', '"elsewhere/**/*.css"'));
    expect(Object.keys(await h.readAll())).toContain("elsewhere/stray.css");
  });

  it("never lists or reads a path outside the project, whatever scope names (I1)", async () => {
    const encoder = new TextEncoder();
    disk.set("/secret.css", encoder.encode("outside"));
    disk.set("/q/x.css", encoder.encode("outside too"));
    const hostile: ScopeResult = {
      content: "web",
      walk: ["../../..", "..", "/q", "web/../../q", "web/src"],
      named: ["../secret.css", "/q/x.css", "web/./src/app.css"],
      read: ["../secret.css", "/q/x.css", "../q/x.css", "web/src/app.css"],
      present: [],
      outputs: [],
    };
    const h = new WorkspaceHost(Uri.file("/p"), async () => hostile);
    const files = await h.readAll();
    expect(Object.keys(files).sort()).toEqual(["airframe.yaml", "web/src/app.css"]);
    for (const dir of listed) expect(dir === "/p" || dir.startsWith("/p/"), dir).toBe(true);
    expect(listed.length).toBeGreaterThan(0);
  });

  it("follows no symbolic link, to a file or a folder (M1)", async () => {
    const encoder = new TextEncoder();
    disk.set("/p/design-system/tokens/linked.tokens.json", encoder.encode('{"x": {"$type": "color", "$value": "#fff"}}'));
    symlinks.add("/p/design-system/tokens/linked.tokens.json");
    disk.set("/p/web/src/linked/app.css", encoder.encode(".a { color: var(--nope); }"));
    symlinks.add("/p/web/src/linked");
    const files = await host().readAll();
    expect(Object.keys(files)).not.toContain("design-system/tokens/linked.tokens.json");
    expect(Object.keys(files)).not.toContain("web/src/linked/app.css");
    expect(Object.keys(files)).toContain("design-system/tokens/semantic.tokens.json");
  });
});
