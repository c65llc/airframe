// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// What History asks of Airframe (record-files.ts): the files people write
// in it, and which one the record showing is in.

import { afterEach, expect, it, vi } from "vitest";

const core = vi.hoisted(() => ({
  lint: vi.fn(async () => ({ version: 1, errors: [], warnings: [] })),
  scope: vi.fn(async () => ({ content: "ds", outputs: ["ds/out.json"] })),
  values: vi.fn(async () => ({ tokens: [{ name: "ink", path: ["color", "ink"], file: "ds/a.json" }] })),
  components: vi.fn(async () => ({ components: [{ id: "button", file: "ds/button.yaml" }] })),
  contrastRules: vi.fn(async () => [{ id: "body", file: "airframe.yaml" }]),
}));
vi.mock("../../src/core.ts", () => ({ getCore: () => core }));
import { MemoryHost } from "../../src/host/memory.ts";
import { authoredIn, followRecord, historyFiles, recordShowing } from "../../src/record-files.ts";
import { navigate } from "../../src/router.ts";
import { app } from "../../src/store.ts";

afterEach(() => app.close());

const FILES = { "airframe.yaml": "content: ds # tokens\n", "ds/a.json": "1", "ds/button.yaml": "x", "ds/out.json": "1", "ds/generated/x.css": "x", "ds/seen.tsx": "", ".airframe/base/b/a.json": "1", "docs/design/rulings/r.md": "x", "src/app.css": "x" };

it("keeps airframe.yaml and the content root, but not outputs, generated folders, vendored copies or other programs' files", () => {
  const kept = (content: string) => Object.keys(authoredIn({ ...FILES, "design-system/b.json": "1" }, content, new Set(["ds/out.json"]), new Set(["ds/seen.tsx"])));
  expect(kept("ds")).toEqual(["airframe.yaml", "ds/a.json", "ds/button.yaml"]);
  expect(kept("design-system")).toEqual(["airframe.yaml", "design-system/b.json"]);
  expect(kept(".")).toContain("ds/a.json");
  expect(kept(".")).not.toContain(".airframe/base/b/a.json");
});

it("takes the content root as core parsed it, and as it last was while airframe.yaml does not load", async () => {
  await app.open(new MemoryHost({ "airframe.yaml": '"content": ds\n', "ds/a.json": "1", "design-system/b.json": "1" }, { name: "Example" }));
  expect(Object.keys(historyFiles())).toEqual(["airframe.yaml", "ds/a.json"]);
  core.scope.mockResolvedValue({ content: "", outputs: [] });
  await app.applyChanges({ "airframe.yaml": "content: [" });
  expect(Object.keys(historyFiles())).toEqual(["airframe.yaml", "ds/a.json"]);
  app.close();
  await app.open(new MemoryHost({ "airframe.yaml": "content: [", "ds/a.json": "1", "design-system/b.json": "1" }, { name: "Other" }));
  expect(Object.keys(historyFiles())).toEqual(["airframe.yaml", "design-system/b.json"]);
  core.scope.mockResolvedValue({ content: "ds", outputs: ["ds/out.json"] });
});

it("keeps the files of a content root that is itself named generated", () => {
  const files = { "airframe.yaml": "", "generated/a.json": "1", "generated/generated/css/tokens.css": "x" };
  expect(Object.keys(authoredIn(files, "generated", new Set(), new Set()))).toEqual(["airframe.yaml", "generated/a.json"]);
});

it("follows the record showing to the file it is in", async () => {
  const stop = followRecord();
  expect(recordShowing.value).toBeNull();
  await app.open(new MemoryHost(FILES, { name: "Example" }));
  expect(Object.keys(historyFiles())).toEqual(["airframe.yaml", "ds/a.json", "ds/button.yaml", "ds/seen.tsx"]);
  const shows = async (to: Parameters<typeof navigate>[0], want: unknown) => {
    navigate(to);
    await vi.waitFor(() => expect(recordShowing.value).toEqual(want));
  };
  await shows({ name: "tokens", token: "ink" }, { name: "ink", files: ["ds/a.json"] });
  await shows({ name: "componentEdit", component: "button" }, { name: "button", files: ["ds/button.yaml"] });
  await shows({ name: "contrastEdit", rule: "body" }, { name: "body", files: ["airframe.yaml"] });
  await shows({ name: "tokens", token: "gone" }, null);
  await shows({ name: "modes" }, { name: "Modes", files: ["airframe.yaml"] });
  core.values.mockRejectedValueOnce(new Error("does not parse"));
  await shows({ name: "tokens", token: "ink" }, null);
  stop();
  navigate({ name: "tokens" });
});
