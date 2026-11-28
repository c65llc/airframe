// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. WorkspaceHost against the real
// airframe.wasm: core.scope picks the files, the skipped folders stay out,
// and unsaved buffers are laid over the disk.

import { afterAll, beforeEach, describe, expect, it } from "vitest";

import { WorkspaceHost } from "../../src/host.ts";
import { Uri } from "vscode";

import { core, loadProject } from "./wasm.ts";
import { disk } from "./vscode-stub.ts";

afterAll(() => core.close());

beforeEach(() => {
  disk.clear();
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
});
