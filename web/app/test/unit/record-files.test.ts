// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// What History asks of Airframe (record-files.ts): the files people write
// in it, and which one the record showing is in.

import { afterEach, expect, it, vi } from "vitest";

const core = vi.hoisted(() => ({
  lint: vi.fn(async () => ({ version: 1, errors: [], warnings: [] })),
  scope: vi.fn(async () => ({ outputs: ["ds/out.json"] })),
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
  const kept = (config: string) => Object.keys(authoredIn({ ...FILES, "airframe.yaml": config, "design-system/b.json": "1" }, new Set(["ds/out.json"]), new Set(["ds/seen.tsx"])));
  expect(kept("content: ds # tokens\n")).toEqual(["airframe.yaml", "ds/a.json", "ds/button.yaml"]);
  expect(kept('version: 1\ncontent: "./ds/"\n')).toEqual(["airframe.yaml", "ds/a.json", "ds/button.yaml"]);
  expect(kept("version: 1\n")).toEqual(["airframe.yaml", "design-system/b.json"]);
  expect(kept("content: .\n")).not.toContain(".airframe/base/b/a.json");
});

it("finds the content root however core lets its path be written", () => {
  const kept = (content: string) => Object.keys(authoredIn({ "airframe.yaml": `content: ${content}\n`, "a/b/t.json": "1", "b/t.json": "1" }, new Set(), new Set()));
  for (const content of ["a/b", "a//b/", "./a/./b", "b/../a/b"]) expect(kept(content), content).toEqual(["airframe.yaml", "a/b/t.json"]);
  expect(kept("a/../b")).toEqual(["airframe.yaml", "b/t.json"]);
  for (const content of ["./", "a/.."]) expect(kept(content), content).toEqual(["airframe.yaml", "a/b/t.json", "b/t.json"]);
});

it("keeps the files of a content root that is itself named generated", () => {
  const files = { "airframe.yaml": "content: generated\n", "generated/a.json": "1", "generated/generated/css/tokens.css": "x" };
  expect(Object.keys(authoredIn(files, new Set(), new Set()))).toEqual(["airframe.yaml", "generated/a.json"]);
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
