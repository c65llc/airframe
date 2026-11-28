// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Lint parity with the CLI, ported from Starboard's: the hosts read only
// what core.scope says the project reaches, so the app's lint of what it
// read must still be the CLI's lint of the whole folder. The project is
// testdata/consumers with a Gantry project beside it, a ruled component,
// installed packages and unrelated files, written to disk, opened as the
// app opens it, through the fsaccess host (Chromium) and as a dropped
// folder (the view-only host, Safari and Firefox), and linted by the real
// airframe.wasm; `airframe lint --json` lints the same folder. Needs `make
// build wasm` (bin/airframe and web/core/dist/), as web/core's tests do.
//
// One difference is by design (plan 8a): the app never reads node_modules,
// where the CLI follows a consumer glob into it. The last test pins it.

import { execFileSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

import { createClient } from "@c65llc/airframe-core";
import type { AirframeCore, LintReport } from "@c65llc/airframe-core";
import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { nodeTransport } from "../../../core/test/node-transport.ts";
import { memoryRecentStore, openFolder } from "../../src/host/fsaccess.ts";
import type { Host } from "../../src/host/host.ts";
import { MAX_OUTPUT_BYTES } from "../../src/host/host.ts";
import { fromDrop } from "../../src/host/readonly.ts";
import { NodeDir, nodeDropEntry } from "./node-dir.ts";

const repo = fileURLToPath(new URL("../../../../", import.meta.url));
const cli = join(repo, "bin", "airframe");

let dir: string;
let core: AirframeCore;

function put(path: string, text: string): void {
  const abs = join(dir, path);
  mkdirSync(dirname(abs), { recursive: true });
  writeFileSync(abs, text);
}

beforeAll(() => {
  if (!existsSync(cli)) throw new Error(`${cli} is missing: run make build first`);
  dir = mkdtempSync(join(tmpdir(), "airframe-parity-"));
  cpSync(join(repo, "testdata", "consumers"), dir, { recursive: true });
  cpSync(join(repo, "testdata", "gantry-project", "gantry.yaml"), join(dir, "gantry.yaml"));
  cpSync(join(repo, "testdata", "gantry-project", "docs"), join(dir, "docs"), { recursive: true });
  put(
    "design-system/components/button.yaml",
    'id: button\nruling: "@ruling:tab-strip"\ntokens: [button-bg, button-ink]\nowners: [web/src/button/**]\n' +
      'implementations: {web: web/src/button/Button.tsx, apple: apple/Sources/Missing.swift, android: "n/a: not yet"}\n',
  );
  put("node_modules/kit/index.css", ".x { color: var(--surface); }\n");
  put("notes/todo.txt", "unrelated\n");
  put(".git/HEAD", "ref: refs/heads/main\n");
  core = createClient(nodeTransport());
});

afterAll(() => {
  core.close();
  rmSync(dir, { recursive: true, force: true });
});

function cliLint(): LintReport {
  try {
    return JSON.parse(execFileSync(cli, ["--root", dir, "lint", "--json"], { encoding: "utf8" })) as LintReport;
  } catch (err) {
    const { status, stdout } = err as { status: number; stdout: string };
    if (status !== 1) throw err;
    return JSON.parse(stdout) as LintReport;
  }
}

async function lintThrough(host: Host): Promise<LintReport> {
  return core.lint(await host.readAll());
}

const scope = (files: Record<string, string>) => core.scope(files);

describe("lint parity with the CLI", () => {
  it("the fsaccess host reads what lint needs, and no more", async () => {
    const root = new NodeDir(dir, "consumers");
    const host = await openFolder({ scope, store: memoryRecentStore(), picker: () => Promise.resolve(root) });
    const want = cliLint();
    expect(want.errors.length + want.warnings.length).toBeGreaterThan(0); // not vacuous
    expect(await lintThrough(host)).toEqual(want);
    const read = await host.readAll();
    expect(read).toHaveProperty("docs/design/rulings/tab-strip.md");
    expect(read).not.toHaveProperty("notes/todo.txt");
    expect(Object.keys(read).some((p) => p.includes("node_modules"))).toBe(false);
    expect(root.listed).not.toContain("notes");
    expect(root.listed.some((p) => p.includes("node_modules") || p.startsWith(".git"))).toBe(false);
  });

  it("a dropped folder (the view-only host) lints as the CLI does", async () => {
    const entry = nodeDropEntry(dir, "consumers");
    const items = Object.assign([{ kind: "file", webkitGetAsEntry: () => entry }], { length: 1 }) as unknown as DataTransferItemList;
    const host = await fromDrop(items, { scope });
    expect(await lintThrough(host)).toEqual(cliLint());
  });

  it("unlike the CLI, never reads a consumer under node_modules, though a glob reaches it", async () => {
    const pkg = "web/src/node_modules/kit/x.css";
    put(pkg, ".y { color: var(--nope); }\n");
    try {
      const want = cliLint();
      expect(want.errors.some((d) => d.file === pkg)).toBe(true); // the CLI reads it
      const host = await openFolder({ scope, store: memoryRecentStore(), picker: () => Promise.resolve(new NodeDir(dir, "consumers")) });
      const got = await lintThrough(host);
      expect(got.errors.some((d) => d.file === pkg)).toBe(false);
      expect(got.errors).toEqual(want.errors.filter((d) => d.file !== pkg));
    } finally {
      rmSync(join(dir, "web", "src", "node_modules"), { recursive: true, force: true });
    }
  });

  it("an output over 1 MiB is left out, and lint says it is stale, as for a missing one", async () => {
    const big = "web/src/generated/tokens.css";
    put(big, `/* ${"x".repeat(MAX_OUTPUT_BYTES)} */\n`);
    try {
      const host = await openFolder({ scope, store: memoryRecentStore(), picker: () => Promise.resolve(new NodeDir(dir, "consumers")) });
      const files = await host.readAll();
      expect(files).not.toHaveProperty(big);
      const lint = await core.lint(files);
      expect(lint.errors.some((d) => d.file === big && /stale/.test(d.message))).toBe(true);
    } finally {
      cpSync(join(repo, "testdata", "consumers", big), join(dir, big));
    }
  });
});
