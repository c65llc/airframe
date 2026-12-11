// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A project that extends a base opens in the app from its vendored copy
// (.airframe/base/<name>/, which `airframe extends vendor` writes): the
// app's own design project, web/app, which extends app-design, is opened
// as the app opens a folder (the fsaccess host, and in memory, as the
// example and the tests do) and run through the real airframe.wasm, which
// has no git. The hosts read the copy and the lock, the base's tokens show
// read-only under the base's name, and nothing is written into the copy.
// Needs `make wasm` (web/core/dist/), as web/core's tests do.

import { cpSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { createClient } from "@c65llc/airframe-core";
import type { AirframeCore, Files } from "@c65llc/airframe-core";
import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { nodeTransport } from "../../../core/test/node-transport.ts";
import { memoryRecentStore, openFolder } from "../../src/host/fsaccess.ts";
import { checkChanges, inVendorDir, VendoredBaseError, VENDOR_DIR } from "../../src/host/host.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
import { NodeDir } from "./node-dir.ts";

const appDir = fileURLToPath(new URL("../../", import.meta.url));
const vendored = `${VENDOR_DIR}/app-design`;

let core: AirframeCore;
let files: Files;

beforeAll(async () => {
  core = createClient(nodeTransport());
  const host = await openFolder({
    scope: (f) => core.scope(f),
    store: memoryRecentStore(),
    picker: () => Promise.resolve(new NodeDir(appDir, "app")),
  });
  files = await host.readAll();
});

afterAll(() => core.close());

describe("a project with a vendored base", () => {
  it("is read with the copy and the lock, as scope says", () => {
    expect(files).toHaveProperty(`${vendored}/airframe.yaml`);
    expect(files).toHaveProperty(`${vendored}/design-system/tokens/semantic.tokens.json`);
    expect(files).toHaveProperty(`${vendored}/design-system/invariants.yaml`);
    expect(files).toHaveProperty("airframe.lock.json");
    expect(Object.keys(files).some((p) => p.includes("node_modules"))).toBe(false);
  });

  it("lints clean in the core, with no git: the copy matches the lock", async () => {
    const report = await core.lint(files, true);
    expect(report.errors).toEqual([]);
    expect(report.warnings).toEqual([]);
  });

  it("shows the base's tokens, marked with the base's name, beside the app's own", async () => {
    const { tokens } = await core.values(files);
    const accent = tokens.find((t) => t.name === "accent");
    expect(accent?.layer).toBe("app-design");
    expect(accent?.file.startsWith("extends/app-design/")).toBe(true);
    const own = tokens.filter((t) => t.layer === undefined);
    expect(own.length).toBeGreaterThan(0); // the start screen's brand tokens are the app's
    expect(own.every((t) => !t.file.startsWith("extends/"))).toBe(true);
  });

  it("refuses to edit a base token", async () => {
    await expect(core.tokenSet(files, { name: "accent", set: { $description: "x" } })).rejects.toThrow(/belongs to app-design/);
  });

  it("reports a copy that drifted from the lock, and still opens", async () => {
    const edited = { ...files, [`${vendored}/design-system/invariants.yaml`]: `${files[`${vendored}/design-system/invariants.yaml`]}\n` };
    const report = await core.lint(edited);
    const stale = report.errors.filter((d) => d.rule === "extends-vendor-stale");
    expect(stale).toHaveLength(1);
    expect(stale[0]?.message).toContain("airframe extends vendor");
    expect((await core.values(edited)).tokens.some((t) => t.layer === "app-design")).toBe(true);
  });

  it("without a copy, does not load, and says to vendor the base", async () => {
    const bare = Object.fromEntries(Object.entries(files).filter(([p]) => !p.startsWith(`${VENDOR_DIR}/`)));
    const report = await core.lint(bare);
    expect(report.errors.map((d) => d.rule)).toEqual(["extends-unsupported"]);
    expect(report.errors[0]?.message).toContain("run airframe extends vendor");
  });
});

describe("the vendored copy is never written", () => {
  it("checkChanges refuses a path in it, in any case, and writes nothing of that call", async () => {
    expect(inVendorDir(`${vendored}/airframe.yaml`)).toBe(true);
    expect(inVendorDir(".Airframe/Base/x/a.json")).toBe(true);
    expect(inVendorDir(".airframe/skills.lock.json")).toBe(false);
    expect(inVendorDir("design-system/.airframe/base/x")).toBe(false);
    expect(() => checkChanges({ [`${vendored}/airframe.yaml`]: "version: 1\n" })).toThrow(VendoredBaseError);

    const host = createMemoryHost(files, { name: "app" });
    await expect(host.write({ "design-system/x.tokens.json": "{}", [`${vendored}/airframe.yaml`]: "x" })).rejects.toThrow(VendoredBaseError);
    expect(await host.read("design-system/x.tokens.json")).toBeNull();
    expect(await host.read(`${vendored}/airframe.yaml`)).toBe(files[`${vendored}/airframe.yaml`]);
  });

  it("the fsaccess host refuses it on disk too", async () => {
    const dir = mkdtempSync(join(tmpdir(), "airframe-vendored-"));
    try {
      cpSync(join(appDir, "airframe.yaml"), join(dir, "airframe.yaml"));
      cpSync(join(appDir, "airframe.lock.json"), join(dir, "airframe.lock.json"));
      cpSync(join(appDir, "design-system"), join(dir, "design-system"), { recursive: true });
      cpSync(join(appDir, ".airframe"), join(dir, ".airframe"), { recursive: true });
      const host = await openFolder({ scope: (f) => core.scope(f), store: memoryRecentStore(), picker: () => Promise.resolve(new NodeDir(dir, "app")) });
      await expect(host.write({ [`${vendored}/airframe.yaml`]: "version: 1\n" })).rejects.toThrow(VendoredBaseError);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });
});
