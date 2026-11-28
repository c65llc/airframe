// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// docs/guides/app.md stays true to the app: every route it names is one
// the router answers, every view the router has is described, and every
// make target and pnpm script it tells you to run exists.

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

import { parseRoute } from "../../src/router.ts";
import type { RouteName } from "../../src/router.ts";

const repo = fileURLToPath(new URL("../../../../", import.meta.url));
const guide = readFileSync(`${repo}docs/guides/app.md`, "utf8");
const makefile = readFileSync(`${repo}Makefile`, "utf8");
/** scriptsOf lists the pnpm scripts of the package in dir, from the repository root. */
const scriptsOf = (dir: string) =>
  Object.keys((JSON.parse(readFileSync(`${repo}${dir}/package.json`, "utf8")) as { scripts: Record<string, string> }).scripts);

/** The routes the guide names, as written: #/… inside backticks, placeholders such as <name> filled in. */
const routes = [...guide.matchAll(/`(#\/[^`\s]*)`/g)].map((m) => (m[1] as string).replace(/<[a-z-]+>/g, "x"));

describe("docs/guides/app.md", () => {
  it("names routes the router answers", () => {
    expect(routes.length).toBeGreaterThan(5);
    for (const r of routes) expect(parseRoute(r).name, r).not.toBe("notFound");
  });

  it("describes every view", () => {
    const named = new Set(routes.map((r) => parseRoute(r).name));
    const views: RouteName[] = ["open", "tokens", "tokenEdit", "contrast", "components", "componentEdit", "usages", "diff", "lint", "specimen"];
    for (const v of views) expect(named, v).toContain(v);
  });

  it("runs make targets and pnpm scripts that exist", () => {
    const targets = [...guide.matchAll(/`make ([a-z -]+)`/g)].flatMap((m) => (m[1] as string).split(" "));
    expect(targets).toContain("wasm");
    expect(targets).toContain("web-install");
    for (const t of targets) expect(makefile, `make ${t}`).toMatch(new RegExp(`^${t}:`, "m"));
    const run = [...guide.matchAll(/`pnpm -C (web(?:\/[a-z]+)?) ([a-z]+)`/g)].map((m) => [m[1] as string, m[2] as string] as const);
    expect(run.filter(([dir]) => dir === "web/app").map(([, s]) => s)).toEqual(expect.arrayContaining(["dev", "preview"]));
    for (const [dir, s] of run) expect(scriptsOf(dir), `pnpm -C ${dir} ${s}`).toContain(s);
  });
});
