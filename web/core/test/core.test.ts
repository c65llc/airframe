// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The real airframe.wasm, run in a worker thread through the same client
// the browser uses, against the CLI built from the same source (ported
// from Starboard's). Each function runs on testdata/consumers read as a
// files map. Needs `make build wasm` (web/core/dist/ and bin/airframe).

import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";
import { brotliCompressSync } from "node:zlib";
import type { Worker } from "node:worker_threads";

import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { AirframeCrashError, AirframeError, createClient } from "../src/client.ts";
import type { AirframeCore } from "../src/client.ts";
import type { Component, Files, ShownToken } from "../src/types.ts";
import {
  ADAPTER_OPENER,
  BUILD,
  CAN_READ,
  COMPLETION,
  COMPONENT,
  COMPONENTS,
  COMPONENT_TOKEN,
  CONSUMER_FILE,
  CONTRAST_CELL,
  DIAGNOSTIC,
  DIFF,
  DIFF_CHANGED,
  DIFF_RENAME,
  DIFF_TOKEN,
  DIFF_VALUE,
  EDIT,
  FORMAT,
  GAMUT,
  GAMUT_ROW,
  HIT,
  keysMatch,
  LINT,
  LINT_DELTA,
  LITERAL,
  REF,
  RULING,
  VARIANT,
  SCOPE,
  SHOWN_TOKEN,
  SHOWN_VALUE,
  USAGE_ALIAS,
  USAGE_REF,
  USAGES,
  EMIT_NAME,
  VALUES,
  VALUES_AXIS,
  VALUES_TOKEN,
  TRIGGERS,
  WRAPPER_OPENER,
} from "./keys.ts";
import { dist, nodeTransport } from "./node-transport.ts";

const repo = fileURLToPath(new URL("../../../", import.meta.url));
const cli = join(repo, "bin", "airframe");
const wasm = fileURLToPath(new URL("airframe.wasm", dist));
const consumersDir = join(repo, "testdata", "consumers");
const minimalDir = join(repo, "testdata", "minimal");

beforeAll(() => {
  for (const [path, how] of [
    [wasm, "make wasm"],
    [cli, "make build"],
  ] as const) {
    if (!existsSync(path)) throw new Error(`${path} is missing: run ${how} first`);
  }
});

/** at is xs[i], failing the test when there is none. */
function at<T>(xs: T[], i: number): T {
  const x = xs[i];
  if (x === undefined) throw new Error(`no element ${i} of ${xs.length}`);
  return x;
}

/** read loads every file under dir as Files, keyed by slash path. */
function read(dir: string): Files {
  const out: Files = {};
  for (const entry of readdirSync(dir, { recursive: true, withFileTypes: true })) {
    if (entry.isFile()) {
      const abs = join(entry.parentPath, entry.name);
      out[relative(dir, abs).split(sep).join("/")] = readFileSync(abs, "utf8");
    }
  }
  return out;
}

/** run runs `airframe --root dir …args` and returns its stdout; exit 1 (findings) counts as a run. */
function run(dir: string, ...args: string[]): string {
  try {
    return execFileSync(cli, ["--root", dir, ...args], { encoding: "utf8" });
  } catch (err) {
    const { status, stdout } = err as { status: number; stdout: string };
    if (status !== 1) throw err;
    return stdout;
  }
}

/** json is the --json document `airframe --root dir …args` prints. */
function json(dir: string, ...args: string[]): unknown {
  return JSON.parse(run(dir, ...args)) as unknown;
}

/** copy is dir copied to a new temporary directory, for a command that writes. */
const copies: string[] = [];
function copy(dir: string): string {
  const out = mkdtempSync(join(tmpdir(), "airframe-core-"));
  cpSync(dir, out, { recursive: true });
  copies.push(out);
  return out;
}
afterAll(() => {
  for (const dir of copies) rmSync(dir, { recursive: true, force: true });
});

/** withoutVersion is a shown record without the recordVersion show adds. */
function withoutVersion<T extends { recordVersion: string }>(shown: T): Omit<T, "recordVersion"> {
  const { recordVersion, ...rest } = shown;
  expect(recordVersion).toMatch(/\S/);
  return rest;
}

const none = { unknown: [], missing: [] };

describe("airframe.wasm", () => {
  let core: AirframeCore;
  const files = read(consumersDir);

  beforeAll(() => {
    core = createClient(nodeTransport());
  });
  afterAll(() => core.close());

  for (const strict of [false, true]) {
    it(`lint is the CLI's lint --json (strict: ${strict})`, async () => {
      const report = await core.lint(files, strict);
      expect(report).toEqual(json(consumersDir, "lint", "--json", ...(strict ? ["--strict"] : [])));
      expect(report.errors.length).toBeGreaterThan(0); // the comparison is not vacuous
      expect(keysMatch(report, LINT)).toEqual(none);
      for (const d of [...report.errors, ...report.warnings]) expect(keysMatch(d, DIAGNOSTIC)).toEqual(none);
    });
  }

  it("format is what airframe fmt writes", async () => {
    const dir = copy(consumersDir);
    const listed = run(dir, "fmt").split("\n").filter(Boolean).sort();
    const res = await core.format(files);
    expect(keysMatch(res, FORMAT)).toEqual(none);
    expect(Object.keys(res.files).sort()).toEqual(listed);
    expect(listed.length).toBeGreaterThan(0);
    for (const name of listed) expect(res.files[name]).toBe(readFileSync(join(dir, name), "utf8"));
  });

  it("exportFigma gives the whole figma folder, at the default out when no platform emits figma", async () => {
    const res = await core.exportFigma(files);
    expect(res.configured).toBe(false);
    expect(res.dir).toBe("design-system/generated/figma");
    expect(res.diagnostics.errors).toEqual([]);
    expect(Object.keys(res.files)).toContain("design-system/generated/figma/IMPORT.md");
    expect(Object.keys(res.files).every((p) => p.startsWith(`${res.dir}/`))).toBe(true);
  });

  it("exportSpecimen gives every sheet airframe specimen writes, with the same text", async () => {
    const dir = copy(consumersDir);
    const wrote = run(dir, "specimen")
      .split("\n")
      .filter((l) => l.startsWith("wrote "))
      .map((l) => l.slice("wrote ".length))
      .sort();
    const res = await core.exportSpecimen(files);
    expect(res.dir).toBe("design-system/generated/specimen");
    expect(res.diagnostics.errors).toEqual([]);
    expect(Object.keys(res.files).sort()).toEqual(wrote);
    expect(wrote.length).toBeGreaterThan(0);
    for (const name of wrote) expect(res.files[name]).toBe(readFileSync(join(dir, name), "utf8"));
  });

  it("declareWidget asks for the Starboard files, lists the widgets and plans what the CLI writes", async () => {
    const dir = copy(minimalDir);
    const minimal = read(minimalDir);
    const starboard: Record<string, string> = {};
    expect((await core.declareWidget(minimal, starboard)).needs).toEqual(["starboard.yaml"]);
    starboard["starboard.yaml"] = "version: 1\n";
    expect((await core.declareWidget(minimal, starboard)).needs).toEqual(["docs/flows/screens.yaml"]);
    starboard["docs/flows/screens.yaml"] = "widgets:\n  card:\n    title: Card\n    layout: [{region: box, kind: section, style: {surface: surface}}]\n";
    expect((await core.declareWidget(minimal, starboard)).widgets).toEqual([{ id: "card", title: "Card" }]);
    const res = await core.declareWidget(minimal, starboard, "card");
    expect(res.refused).toBeFalsy();
    for (const [name, text] of Object.entries(starboard)) {
      mkdirSync(dirname(join(dir, name)), { recursive: true });
      writeFileSync(join(dir, name), text);
    }
    run(dir, "widget", "declare", "card");
    expect(res.file).toBe("design-system/widgets/card.tokens.json");
    expect(res.files?.[res.file ?? ""]).toBe(readFileSync(join(dir, res.file ?? ""), "utf8"));
    await expect(core.declareWidget(minimal, starboard, "nope")).rejects.toThrow("no widget nope");
  });

  it("retireTreatment writes what airframe retire --treatment writes", async () => {
    const dir = copy(consumersDir);
    const out = run(dir, "retire", "--treatment", "hairline-shadow", "--spelling", "css=0 0 0 1px", "--spelling", "swift=\\.shadow\\(", "--ruling", "@ruling:x");
    const res = await core.retireTreatment(files, {
      id: "hairline-shadow",
      spellings: [
        { adapter: "css", pattern: "0 0 0 1px" },
        { adapter: "swift", pattern: "\\.shadow\\(" },
      ],
      ruling: "@ruling:x",
    });
    expect(res.refused).toBeUndefined();
    expect(res.files).toEqual({ [res.file]: readFileSync(join(dir, res.file), "utf8") });
    for (const u of res.uses) expect(out).toContain(`  ${u.platform}  ${u.file}:${u.line}:${u.col}  ${u.raw}\n`);
    expect(res.uses.length).toBeGreaterThan(0);

    const refused = await core.retireTreatment(files, { id: "t", spellings: [{ adapter: "go", pattern: "x" }] });
    expect(refused.refused).toContain('unknown adapter "go"');
    expect(refused.files).toEqual({});
  });

  it("extract lists the comps boards and reports one as airframe extract --json does", async () => {
    const dir = join(repo, "internal", "selftest", "fixtures", "flag", "comp-pattern-unmodelled");
    const fixture = read(dir);
    const listed = await core.extract(fixture);
    expect(listed.boards).toEqual(["design/home.html"]);
    expect(listed.report).toBeUndefined();
    const res = await core.extract(fixture, "design/home.html");
    expect(res.report).toEqual(json(dir, "extract", "--json", join(dir, "design", "home.html")));
    expect(res.report?.patterns.length).toBeGreaterThan(0);
  });

  it("importCSS writes what airframe import css writes", async () => {
    const fixture = read(join(repo, "testdata", "import"));
    const dir = mkdtempSync(join(tmpdir(), "airframe-core-"));
    copies.push(dir);
    writeFileSync(join(dir, "airframe.yaml"), fixture["airframe.yaml"] ?? "");
    writeFileSync(join(dir, "theme.css"), fixture["theme.css"] ?? "");
    const out = run(dir, "import", "css", join(dir, "theme.css"));
    const project = { "airframe.yaml": fixture["airframe.yaml"] ?? "" };
    const res = await core.importCSS(project, { "theme.css": fixture["theme.css"] ?? "" });
    expect(res.failed).toBe(false);
    expect(out).toContain(`${res.summary}\n`);
    const written = read(dir);
    expect(Object.keys(res.files).sort()).toEqual(Object.keys(written).filter((p) => p.endsWith(".tokens.json")).sort());
    for (const [name, text] of Object.entries(res.files)) expect(text).toBe(written[name]);
    expect(res.existing).toEqual([]);

    // Later stylesheets win, in the CLI's argument order and in order here.
    const ordered = mkdtempSync(join(tmpdir(), "airframe-core-"));
    copies.push(ordered);
    writeFileSync(join(ordered, "airframe.yaml"), fixture["airframe.yaml"] ?? "");
    writeFileSync(join(ordered, "base.css"), ":root { --space: 4px; }");
    writeFileSync(join(ordered, "adjust.css"), ":root { --space: 8px; }");
    run(ordered, "import", "css", join(ordered, "adjust.css"), join(ordered, "base.css"));
    const sheets = { "base.css": ":root { --space: 4px; }", "adjust.css": ":root { --space: 8px; }" };
    const picked = await core.importCSS(project, sheets, ["adjust.css", "base.css"]);
    for (const [name, text] of Object.entries(picked.files)) expect(text).toBe(read(ordered)[name]);
    expect(Object.values(picked.files).join("")).toContain('"value": 4,');

    const bad = await core.importCSS(project, { "bad.css": ":root { --a: var(--missing); }" });
    expect(bad.failed).toBe(true);
    expect(bad.files).toEqual({});
    expect(bad.diagnostics.errors.length).toBeGreaterThan(0);
  });

  it("rename writes what airframe rename writes", async () => {
    const dir = copy(consumersDir);
    run(dir, "rename", "gap", "spacing");
    const after = read(dir);
    const changed = Object.keys(after).filter((p) => after[p] !== files[p]).sort();
    const res = await core.rename(files, "gap", "spacing");
    expect(res.refused).toBeUndefined();
    expect(Object.keys(res.files).sort()).toEqual(changed);
    for (const name of changed) expect(res.files[name]).toBe(after[name]);
    expect(res.stale).toEqual([]);

    const refused = await core.rename(files, "gap", "hairline");
    expect(refused.refused).toBe("rename: token hairline already exists");
    expect(refused.files).toEqual({});
  });

  it("init gives every file airframe init writes, byte for byte", async () => {
    for (const profile of ["minimal", "base"]) {
      const dir = join(mkdtempSync(join(tmpdir(), "airframe-core-")), "p");
      copies.push(dirname(dir));
      execFileSync(cli, ["--root", dir, "init", "--profile", profile], { encoding: "utf8" });
      expect(await core.init(profile)).toEqual(read(dir));
    }
    expect(await core.init()).toEqual(await core.init("minimal"));
    await expect(core.init("nope")).rejects.toThrow("unknown profile nope");
  });

  it("build is what airframe build writes", async () => {
    const dir = copy(consumersDir);
    const wrote = run(dir, "build")
      .split("\n")
      .filter((l) => l.startsWith("wrote "))
      .map((l) => l.slice("wrote ".length))
      .sort();
    const res = await core.build(files);
    expect(keysMatch(res, BUILD)).toEqual(none);
    expect(keysMatch(res.diagnostics, LINT)).toEqual(none);
    expect(res.diagnostics.errors).toEqual([]);
    expect(Object.keys(res.files).sort()).toEqual(wrote);
    expect(wrote.length).toBeGreaterThan(0);
    for (const name of wrote) expect(res.files[name]).toBe(readFileSync(join(dir, name), "utf8"));
  });

  it("show is the CLI's show --json, with a recordVersion", async () => {
    for (const name of ["surface", "accent", "gap", "button-bg"]) {
      const shown = await core.show(files, name);
      expect(keysMatch(shown, SHOWN_TOKEN), name).toEqual(none);
      for (const v of (shown as ShownToken).values) expect(keysMatch(v, SHOWN_VALUE)).toEqual(none);
      expect(withoutVersion(shown)).toEqual(json(consumersDir, "show", "--json", name));
    }
    const button = await core.show(files, "button", { component: true });
    expect(withoutVersion(button)).toEqual(json(consumersDir, "show", "--json", "--component", "button"));
  });

  it("find is the CLI's find --json; file is from the project root", async () => {
    const hits = await core.find(files, "surface");
    expect(hits).toEqual(json(consumersDir, "find", "--json", "surface"));
    expect(at(hits, 0).name).toBe("surface");
    for (const h of hits) expect(keysMatch(h, HIT)).toEqual(none);

    const file = "web/src/button/Button.tsx";
    const scoped = await core.find(files, "button", { file, limit: 3, type: "color" });
    expect(scoped).toEqual(
      json(consumersDir, "find", "--json", `--file=${join(consumersDir, file)}`, "--limit=3", "--type=color", "button"),
    );
    expect(scoped.every((h) => typeof h.why === "string")).toBe(true);
  });

  it("usages is the CLI's usages --json", async () => {
    const all = await core.usages(files, "button-bg");
    expect(all).toEqual(json(consumersDir, "usages", "--json", "button-bg"));
    expect(all.references.length).toBeGreaterThan(0);
    expect(keysMatch(all, USAGES)).toEqual(none);
    for (const r of all.references) expect(keysMatch(r, USAGE_REF)).toEqual(none);
    const web = await core.usages(files, "surface", "web");
    expect(web).toEqual(json(consumersDir, "usages", "--json", "--platform=web", "surface"));
    expect(web.references.every((r) => r.platform === "web")).toBe(true);
    const aliased = await core.usages(files, "gray-50");
    expect(aliased.aliasedBy.length).toBeGreaterThan(0);
    for (const a of aliased.aliasedBy) expect(keysMatch(a, USAGE_ALIAS)).toEqual(none);
  });

  it("canRead says whether a file may read a token, with find --file's why", async () => {
    const owner = await core.canRead(files, "web/src/button/Button.tsx", "button-bg");
    expect(keysMatch(owner, CAN_READ)).toEqual(none);
    expect(owner.allowed).toBe(true);
    const hits = json(consumersDir, "find", "--json", "--limit=50", `--file=${join(consumersDir, "web/src/button/Button.tsx")}`, "button-bg") as {
      name: string;
      why: string;
    }[];
    expect(hits.find((h) => h.name === "button-bg")?.why).toContain(owner.why);
    const stranger = await core.canRead(files, "web/src/page.tsx", "button-bg");
    expect(stranger.allowed).toBe(false);
    expect(stranger.why).not.toBe("");
  });

  it("matrix is every declared contrast pair per context, with lint's ratios", async () => {
    const minimal = read(minimalDir);
    const cells = await core.matrix(minimal);
    expect(cells.map((c) => [c.invariant, c.fg, c.bg, c.context, c.min, c.pass])).toEqual([
      ["ink-on-surface", "ink", "surface", "appearance:light", 4.5, true],
      ["ink-on-surface", "ink", "surface", "appearance:dark", 4.5, true],
    ]);
    for (const c of cells) expect(keysMatch(c, CONTRAST_CELL)).toEqual(none);

    // A failing pair is lint's contrast-below finding, at the same ratio.
    const failing = read(join(repo, "internal", "selftest", "fixtures", "flag", "contrast-below"));
    const bad = (await core.matrix(failing)).filter((c) => !c.pass);
    expect(bad.length).toBeGreaterThan(0);
    const messages = (await core.lint(failing)).errors.filter((d) => d.rule === "contrast-below").map((d) => d.message);
    for (const c of bad) {
      // A stacked bg is named from the top layer down.
      const on = c.stack ? [...c.stack].reverse().join(" over ") : c.bg;
      expect(messages.some((m) => m.startsWith(`${c.invariant}: ${c.fg} on ${on} is ${c.ratioText}`))).toBe(true);
    }
    // The fixture's stacked pair: black at 60% on black at 50% over white.
    const stacked = bad.filter((c) => c.stack);
    expect(stacked.map((c) => [c.bg, c.stack, c.composite, c.ratioText])).toEqual([
      ["selection", ["paper", "selection"], "#808080", "3.18:1"],
      ["selection", ["paper", "selection"], "#808080", "3.18:1"],
    ]);
    for (const c of bad) expect(keysMatch(c, CONTRAST_CELL)).toEqual(none);
    expect(await core.matrix(files)).toEqual([]); // no invariants declared
  });

  it("components is show --component --json for each component, with the configured platforms", async () => {
    const res = await core.components(files);
    expect(keysMatch(res, COMPONENTS)).toEqual(none);
    expect(res.platforms).toEqual(["web", "apple", "android", "windows"]);
    const all = res.components;
    expect(all.map((c) => c.id)).toEqual(["button"]);
    const button: Component = at(all, 0);
    expect(button).toEqual(json(consumersDir, "show", "--json", "--component", "button"));
    expect(keysMatch(button, COMPONENT)).toEqual(none);
    expect(keysMatch(button.ruling, RULING)).toEqual(none);
    for (const r of button.rulings) expect(keysMatch(r, RULING)).toEqual(none);
    for (const v of button.variants) expect(keysMatch(v, VARIANT)).toEqual(none);
    for (const t of button.tokens) expect(keysMatch(t, COMPONENT_TOKEN)).toEqual(none);
    for (const f of Object.values(button.consumers).flat()) expect(keysMatch(f, CONSUMER_FILE)).toEqual(none);
  });

  it("components exposes the authored Storybook mapping through the worker", async () => {
    const path = "design-system/components/button.yaml";
    const source = files[path];
    if (!source) throw new Error("missing fixture component");
    const stories = "storybook/Button.stories.tsx";
    const result = await core.components({ ...files, [path]: source + `\nstorybook: {framework: react, component: Button, stories: ${stories}}\n` });
    const button = at(result.components, 0);
    expect(button.storybook).toEqual({ framework: "react", component: "Button", stories });
    expect(keysMatch(button, COMPONENT)).toEqual(none);
  });
  it("components exposes a validated Figma mapping through the worker", async () => {
    const path = "design-system/components/button.yaml";
    const figma = "https://www.figma.com/design/ExampleKey/Button?node-id=12-34";
    const source = files[path];
    if (!source) throw new Error("component fixture is missing");
    const actual = await core.components({ ...files, [path]: source + `\nfigma: ${figma}\n` });
    const button = at(actual.components, 0);
    expect(button.figma).toBe(figma);
    expect(keysMatch(button, COMPONENT)).toEqual(none);
  });

  it("diff is diff --format json's report between two files maps", async () => {
    const name = "design-system/tokens/semantic.tokens.json";
    const head: Files = {
      ...files,
      [name]: (files[name] ?? "").replace('"{blue.500}"', '"{gray.900}"').replace('"hairline"', '"rule"'),
    };
    const report = await core.diff(files, head);
    expect(keysMatch(report, DIFF)).toEqual(none);
    expect(report.version).toBe(1);
    expect(report.from).toEqual({ workingTree: true });
    expect(report.changed.map((c) => c.name)).toContain("accent");
    expect(report.renamed).toEqual([{ from: "hairline", to: "rule" }]);
    for (const c of report.changed) expect(keysMatch(c, DIFF_CHANGED)).toEqual(none);
    for (const r of report.renamed) expect(keysMatch(r, DIFF_RENAME)).toEqual(none);
    for (const t of [...report.added, ...report.removed]) {
      expect(keysMatch(t, DIFF_TOKEN)).toEqual(none);
      expect(keysMatch(t.value, DIFF_VALUE)).toEqual(none);
    }
    const change = at(at(report.changed, 0).changes, 0);
    expect(change).toEqual({
      kind: "value",
      context: "base",
      before: { value: "oklch(55% 0.2 260)", hex: "#1c69e3" },
      after: { value: "oklch(20% 0.01 250)", hex: "#13161a" },
    });
  });

  it("specimen is the SVG airframe specimen writes", async () => {
    const dir = copy(consumersDir);
    run(dir, "specimen", "--out=sheets");
    for (const sheet of ["colors", "type", "spacing"] as const) {
      expect(await core.specimen(files, sheet)).toBe(readFileSync(join(dir, "sheets", `${sheet}.svg`), "utf8"));
    }
  });

  it("authors contrast policies through the real worker without losing source ownership or versions", async () => {
    const project: Files = {
      "airframe.yaml": "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime}\nplatforms:\n  web: {emit: [css], out: {css: generated.css}}\n",
      "ds/tokens/main.tokens.json": JSON.stringify({ ink: { $type: "color", $value: { colorSpace: "srgb", components: [0, 0, 0] } }, surface: { $type: "color", $value: { colorSpace: "srgb", components: [1, 1, 1] } } }),
    };
    const before = { ...project };
    const created = await core.contrastRuleSet(project, { id: "error-text", create: true, set: { fg: "ink", bg: ["surface"], min: 4.5, forEach: ["appearance"] } });
    expect(created.refused).toBeUndefined();
    expect(project).toEqual(before);
    expect(Object.keys(created.generated)).toContain("generated.css");
    const saved = { ...project, ...created.files };
    const rules = await core.contrastRules(saved);
    expect(rules).toHaveLength(1);
    const rule = rules[0];
    if (!rule) throw new Error("Created contrast rule was not returned");
    expect(rule).toMatchObject({ id: "error-text", file: "ds/invariants.yaml", inherited: false, set: { bg: ["surface"], forEach: ["appearance"] } });
    expect(rule.recordVersion).toMatch(/^sha256:/);
    expect(await core.matrix(saved)).toHaveLength(2);
    const changed = await core.contrastRuleSet(saved, { id: rule.id, baseVersion: rule.recordVersion, set: { id: "renamed-café", min: 7 } });
    const edited = { ...saved, ...changed.files };
    await expect(core.contrastRuleSet(edited, { id: rule.id, baseVersion: rule.recordVersion, remove: true })).rejects.toThrow(/does not exist/);
    await expect(core.contrastRuleSet(edited, { id: "renamed-café", baseVersion: rule.recordVersion, remove: true })).rejects.toThrow(/conflict/);
    const current = (await core.contrastRules(edited))[0];
    if (!current) throw new Error("Edited contrast rule was not returned");
    expect(current.id).toBe("renamed-café");
    expect(current.recordVersion).not.toBe(rule.recordVersion);
    const removed = await core.contrastRuleSet(edited, { id: current.id, baseVersion: current.recordVersion, remove: true });
    expect(await core.contrastRules({ ...edited, ...removed.files })).toEqual([]);
    const invalid = await core.contrastRuleSet(saved, { id: rule.id, set: { min: "large" } });
    expect(invalid.refused).toMatch(/^refused:/);
    expect(invalid.generated).toEqual({});
    expect(project).toEqual(before);
    const broken = { ...saved, "ds/invariants.yaml": saved["ds/invariants.yaml"] + "---\n[]\n" };
    const brokenBefore = { ...broken };
    await expect(core.contrastRules(broken)).rejects.toThrow(/ds\/invariants.yaml.*fix the policy file/);
    expect(broken).toEqual(brokenBefore);
  });

  it("tokenSet returns what the edit would write, and writes nothing", async () => {
    const before = { ...files };
    const res = await core.tokenSet(files, { name: "accent", set: { $description: "The accent." } });
    expect(keysMatch(res, EDIT)).toEqual(none);
    expect(Object.keys(res.files)).toEqual(["design-system/tokens/semantic.tokens.json"]);
    expect(res.files["design-system/tokens/semantic.tokens.json"]).toContain('"$description": "The accent."');
    expect(Object.keys(res.generated)).toContain("web/src/generated/tokens.css");
    expect(keysMatch(res.lintDelta, LINT_DELTA)).toEqual(none);
    expect(res.diffs["design-system/tokens/semantic.tokens.json"]).toContain("+++ b/design-system/tokens/semantic.tokens.json");
    expect(keysMatch(res.lint, LINT)).toEqual(none);
    expect(files).toEqual(before);

    // The edited project shows the edit.
    const shown = (await core.show({ ...files, ...res.files }, "accent")) as ShownToken;
    expect(shown.description).toBe("The accent.");

    const refused = await core.tokenSet(files, { name: "accent", set: { $value: "{nope}" } });
    expect(refused.refused).toMatch(/^refused: /);
    expect(refused.generated).toEqual({});
  });

  it("round-trips authored variant omissions, empty overrides and inheritance through WASM", async () => {
    const source = "design-system/components/row.yaml";
    const pin = { name: "foundation", repo: "https://example.com/base", commit: "a".repeat(40) };
    const base: Files = {
      "airframe.yaml": "version: 1\n",
      [source]: "id: row\nshared: true\nvariants: [{id: plain}, {id: accent, description: '', tokens: []}]\n",
    };
    const hash = (text: string) => createHash("sha256").update(text).digest("hex");
    const digest = `sha256:${hash(Object.keys(base).sort().map(path => `${hash(base[path] ?? "")}  ${path}\n`).join(""))}`;
    let project: Files = {
      "airframe.yaml": `version: 1\nextends: ${JSON.stringify(pin)}\n`,
      "design-system/app.tokens.json": '{"gap":{"$type":"number","$value":8}}',
      "airframe.lock.json": JSON.stringify({version: 1, extends: {...pin, digest}, tokens: []}),
      ...Object.fromEntries(Object.entries(base).map(([path, bytes]) => [`.airframe/base/foundation/${path}`, bytes])),
    };
    const original = structuredClone(project);
    const inspect = async () => at((await core.components(project)).components, 0);
    expect(await inspect()).toMatchObject({ variantsInheritedFrom: "foundation", variantDefinitions: [{id: "plain"}, {id: "accent", description: "", tokens: []}] });
    for (const field of ["description", "tokens"]) {
      await expect(core.componentSet(project, {id: "row", create: true, set: {variants: [{id: "plain", [field]: null}]}})).rejects.toThrow(new RegExp(`${field} cannot be null; omit`));
      expect(project).toEqual(original);
    }
    const edited = await core.componentSet(project, {id: "row", create: true, set: {variants: [{id: "plain"}, {id: "accent", description: "Café 🐟", tokens: []}]}});
    expect(edited.refused).toBeUndefined();
    project = {...project, ...edited.files};
    expect(await inspect()).toMatchObject({variantsIsOverride: true, variantDefinitions: [{id: "plain"}, {id: "accent", description: "Café 🐟", tokens: []}]});
    const empty = await core.componentSet(project, {id: "row", set: {variants: []}});
    expect(empty.refused).toBeUndefined();
    project = {...project, ...empty.files};
    expect(await inspect()).toMatchObject({variantsIsOverride: true, variantDefinitions: [], variants: []});
    const reset = await core.componentSet(project, {id: "row", set: {variants: null}});
    expect(reset.refused).toBeUndefined();
    project = {...project, ...reset.files};
    expect(await inspect()).toMatchObject({variantsInheritedFrom: "foundation", variantDefinitions: [{id: "plain"}, {id: "accent", description: "", tokens: []}]});
    expect((await inspect()).variantsIsOverride).toBeUndefined();
    for (const [path, bytes] of Object.entries(original)) expect(project[path]).toBe(bytes);
  });

  it("componentSet returns what the edit would write", async () => {
    const res = await core.componentSet(files, { id: "button", set: { noun: "Button" } });
    expect(keysMatch(res, EDIT)).toEqual(none);
    expect(res.files["design-system/components/button.yaml"]).toContain("noun: Button");
    const made = await core.componentSet(files, { id: "chip", set: { noun: "Chip" }, create: true });
    expect(made.files["design-system/components/chip.yaml"]).toBe("id: chip\nnoun: Chip\n");
  });

  it("values resolves every token as show does, and says what a file may read", async () => {
    const res = await core.values(files, { contexts: [{ appearance: "light" }, { appearance: "dark" }], file: "web/src/page.tsx" });
    expect(keysMatch(res, VALUES)).toEqual(none);
    for (const a of res.axes) expect(keysMatch(a, VALUES_AXIS)).toEqual(none);
    expect(res.sheets).toEqual([""]);
    const surface = res.tokens.find((t) => t.name === "surface");
    if (!surface) throw new Error("no surface");
    expect(keysMatch(surface, VALUES_TOKEN)).toEqual(none);
    for (const n of surface.names) expect(keysMatch(n, EMIT_NAME)).toEqual(none);
    expect(surface.varies).toEqual(["appearance"]);
    // The dark value is show's resolved value for appearance:dark.
    const shown = json(consumersDir, "show", "--json", "surface") as ShownToken;
    const dark = shown.values.find((v) => v.key === "appearance:dark");
    expect(at(surface.values, 1).value).toBe(dark?.resolved);
    expect(at(surface.values, 1).hex).toMatch(/^#[0-9a-f]{6}$/);
    // readable is canRead's.
    expect(surface.readable).toEqual(await core.canRead(files, "web/src/page.tsx", "surface"));
  });

  it("reports opted-in authored origins for the actual resolved contexts", async () => {
    const res = await core.values(files, { contexts: [{ appearance: "light" }, { appearance: "dark" }], origins: true });
    const surface = res.tokens.find((token) => token.name === "surface");
    expect(surface?.origins?.[0]).toMatchObject({ mode: "", file: surface?.file });
    expect(surface?.origins?.[1]).toMatchObject({ mode: "appearance:dark" });
    expect(surface?.origins?.[1]?.line).toBeGreaterThan(0);
    const normal = await core.values(files, { contexts: [{ appearance: "dark" }] });
    expect(normal.tokens.find((token) => token.name === "surface")?.origins).toBeUndefined();
  });

  it("refs are the scanner's references in one file, as usages reports them", async () => {
    const refs = await core.refs(files, "web/src/app.css");
    for (const r of refs) expect(keysMatch(r, REF)).toEqual(none);
    const surface = refs.find((r) => r.token === "surface");
    if (!surface) throw new Error("no surface ref");
    expect(surface).toMatchObject({ raw: "--surface", via: "direct", platform: "web" });
    expect(surface.endCol - surface.col).toBe("--surface".length);
    // The same place usages gives for it.
    const usages = json(consumersDir, "usages", "--json", "surface") as { references: { file: string; line: number; col: number }[] };
    expect(usages.references).toContainEqual(expect.objectContaining({ file: "web/src/app.css", line: surface.line, col: surface.col }));
    // An undeclared reference is one too, with no token.
    expect(refs).toContainEqual(expect.objectContaining({ raw: "--accnet", token: "" }));
    expect(await core.refs(files, "README.md")).toEqual([]);
  });

  it("complete offers what canRead allows, spelt for the file's adapter", async () => {
    const app = await core.complete(files, "web/src/app.css");
    for (const c of app) expect(keysMatch(c, COMPLETION)).toEqual(none);
    const names = app.filter((c) => c.via === "direct").map((c) => c.token);
    expect(names).toContain("surface");
    expect(names).not.toContain("button-bg");
    expect(names).not.toContain("gray-50");
    for (const c of app) expect((await core.canRead(files, "web/src/app.css", c.token)).allowed).toBe(true);
    expect(app.find((c) => c.token === "surface")?.spelling).toBe("var(--surface)");
    const owner = await core.complete(files, "web/src/button/Button.tsx");
    expect(owner.map((c) => c.token)).toContain("button-bg");
    const swift = await core.complete(files, "apple/Sources/ContentView.swift");
    expect(swift.find((c) => c.token === "ink" && c.via === "direct")?.spelling).toBe("DesignTokens.ink");
  });

  it("agentTools lists the MCP tools less airframe_diff, and agentCall proposes without writing", async () => {
    const catalog = await core.agentTools();
    const names = catalog.tools.map((t) => t.name);
    expect(names).toContain("airframe_token_set");
    expect(names).not.toContain("airframe_diff");
    expect(catalog.instructions).toContain("proposals");
    const read = await core.agentCall(files, "airframe_show", { name: "surface" });
    expect(read.isError).toBe(false);
    expect(read.changes).toEqual({});
    const set = await core.agentCall(files, "airframe_token_set", { name: "surface", set: { $description: "The page." } });
    expect(set.isError).toBe(false);
    expect(Object.values(set.changes).some((t) => t?.includes("The page."))).toBe(true);
    await expect(core.agentCall(files, "airframe_diff", {})).rejects.toThrow(/unknown tool/);
  });

  it("triggers gives where every adapter's references open, and every stem complete gives ends with one", async () => {
    const got = await core.triggers();
    expect(keysMatch(got, TRIGGERS)).toEqual(none);
    expect(keysMatch(got.wrapper, WRAPPER_OPENER)).toEqual(none);
    for (const a of got.adapters) {
      expect(keysMatch(a, ADAPTER_OPENER)).toEqual(none);
      expect(a.triggers.length, a.adapter).toBeGreaterThan(0);
    }
    expect(got.adapters.map((a) => a.adapter)).toEqual(["css", "swift", "kotlin", "xaml", "cs"]);
    const opens = [...got.adapters.flatMap((a) => a.opens), ...got.wrapper.opens];
    for (const file of ["web/src/app.css", "apple/Sources/ContentView.swift", "android/src/main/Screen.kt", "windows/App/MainPage.xaml", "windows/App/MainPage.xaml.cs"]) {
      const list = await core.complete(files, file);
      expect(list.length, file).toBeGreaterThan(0);
      for (const c of list) {
        for (const stem of c.stems) expect(opens.some((o) => stem.endsWith(o)), `${file}: ${stem}`).toBe(true);
      }
    }
  });

  it("literals lists the tokens a literal equals, readable first", async () => {
    const got = await core.literals(files, "web/src/app.css", "1px");
    for (const l of got) expect(keysMatch(l, LITERAL)).toEqual(none);
    expect(at(got, 0)).toMatchObject({ token: "hairline", spelling: "var(--hairline)", readable: { allowed: true } });
    expect(await core.literals(files, "web/src/app.css", "")).toEqual([]);
  });

  it("scope names what the project reaches, more as more is read", async () => {
    const first = await core.scope({ "airframe.yaml": files["airframe.yaml"] ?? "" });
    expect(keysMatch(first, SCOPE)).toEqual(none);
    expect(first.content).toBe("design-system");
    expect(first.walk).toContain("design-system");
    expect(first.walk).toContain("web/src");
    expect(first.named).toContain("gantry.yaml");
    const all = await core.scope(files);
    expect(all.read).toContain("web/src/app.css");
    expect(all.outputs).toContain("web/src/generated/tokens.css");
  });

  it("gamut gives what each platform writes for a colour, as the CLI's build writes it", async () => {
    const red = { colorSpace: "oklch", components: [0.7, 0.35, 30] };
    const got = await core.gamut(files, red);
    expect(keysMatch(got, GAMUT)).toEqual(none);
    for (const r of got.platforms) expect(keysMatch(r, GAMUT_ROW)).toEqual(none);
    expect(got).toMatchObject({ oklch: "oklch(70% 0.35 30)", value: red, inSRGB: false, inP3: false });
    expect(got.platforms.map((r) => `${r.platform}.${r.format}`)).toEqual(["web.css", "apple.colorsets", "android.kotlin", "windows.xaml"]);
    // A copy whose blue.500 holds the colour, built by the CLI.
    const dir = copy(consumersDir);
    const tokens = join(dir, "design-system", "tokens", "primitive.tokens.json");
    writeFileSync(tokens, readFileSync(tokens, "utf8").replace('"components": [0.55, 0.2, 260]', '"components": [0.7, 0.35, 30]'));
    run(dir, "build");
    const byFormat = new Map(got.platforms.map((r) => [r.format, r]));
    expect(readFileSync(join(dir, "web/src/generated/tokens.css"), "utf8")).toContain(`--blue-500: ${byFormat.get("css")?.written};`);
    expect(readFileSync(join(dir, "android/generated/DesignTokens.kt"), "utf8")).toContain(`blue500 = ${byFormat.get("kotlin")?.written},`);
    expect(readFileSync(join(dir, "windows/Generated/DesignTokens.xaml"), "utf8")).toContain(`x:Key="DesignBlue500" Color="${byFormat.get("xaml")?.written}"`);
    const set = JSON.parse(readFileSync(join(dir, "apple/Generated/Assets.xcassets/Tokens/Blue500.colorset/Contents.json"), "utf8")) as {
      colors: { color: { components: Record<string, string> } }[];
    };
    const c = set.colors[0]?.color.components ?? {};
    expect(byFormat.get("colorsets")?.written).toBe(`red ${c["red"]} green ${c["green"]} blue ${c["blue"]} alpha ${c["alpha"]}`);
    for (const f of ["colorsets", "kotlin", "xaml"]) {
      expect(byFormat.get(f)?.clipped).toBe(true);
      expect(byFormat.get(f)?.deltaE).toBeGreaterThan(0);
    }
    // A CSS colour string is read too; one inside sRGB is clipped nowhere.
    const hex = await core.gamut(files, "#3366cc");
    expect(hex.inSRGB).toBe(true);
    expect(hex.platforms.find((r) => r.format === "xaml")?.written).toBe("#FF3366CC");
    expect(hex.platforms.every((r) => !r.clipped && r.deltaE === undefined)).toBe(true);
    await expect(core.gamut(files, "{blue.500}")).rejects.toThrow("gamut: color:");
  });

  it("an error is a rejected promise, and the worker carries on", async () => {
    const p = core.show(files, "nope");
    await expect(p).rejects.toBeInstanceOf(AirframeError);
    await expect(p).rejects.toThrow('show: unknown token or component "nope"; find finds tokens');
    await expect(core.show({}, "surface")).rejects.toThrow("show: no airframe.yaml");
    await expect(core.matrix({ "airframe.yaml": "version: 2\n" })).rejects.toThrow(
      "matrix: the project does not load; run lint for details",
    );
    expect((await core.lint(files)).version).toBe(1);
  });
});

describe("a crashed worker", () => {
  it("rejects what was in flight and is restarted for the next call", async () => {
    const workers: Worker[] = [];
    const core = createClient(nodeTransport((w) => workers.push(w)));
    try {
      const files = read(consumersDir);
      expect((await core.components(files)).components).toHaveLength(1);
      const inFlight = core.lint(files);
      await at(workers, 0).terminate();
      await expect(inFlight).rejects.toBeInstanceOf(AirframeCrashError);
      expect((await core.components(files)).components).toHaveLength(1);
      expect(workers).toHaveLength(2);
    } finally {
      core.close();
    }
  });
});

describe("size budget", () => {
  // Go 1.27's js/wasm output for Airframe's core is 9.96 MB raw and 1.89 MB
  // with brotli (2026-11-29), down from 11.38 MB and 2.14 MB once schema
  // validation stopped linking a JSON Schema library and golang.org/x/text,
  // and from 11.66 MB and 2.17 MB before that, when git and os/exec left
  // the bridge's dependencies (#32). The raw gate is 12 MB, not Starboard's
  // 8 MB: what is left is the Go runtime, YAML, JSON and the emitters, none
  // of which can go without dropping a feature, so the budget was raised to
  // leave room to grow (#32). The brotli gate is the one a heavy new
  // dependency will trip first. It was Starboard's 2 MB until 2026-12-10,
  // when the agent panel's MCP tool catalog and the contrast, tier and chroma
  // checks took it to 2.006 MB: it is now 2.1 MB, as Gantry's is for the same
  // catalog, and shrinking the catalog (mcp's schema literals) is tracked.
  // By 2026-12-10 it was 10.74 MB raw and 2.027 MB with brotli; building
  // with GOEXPERIMENT=nojsonv2 (the Makefile's WASM_ENV), so encoding/json is
  // Go's classic implementation and not the one over json/v2, took it to
  // 9.80 MB and 1.869 MB (#31). What is left is mostly the Go runtime, the
  // emitters, YAML, generic slices code, config, lint, tokens and mcp.
  // On 2026-12-16 the app's Rename Token… linked the rename planner and its
  // consumer codemod (internal/rename) and took it to 2.107 MB: the gate is
  // now 2.2 MB, leaving room for the rest of the CLI commands the app gains.
  // Import CSS… then linked the CSS importer and its equivalence check
  // (internal/importer) as well, taking it to 2.180 MB, and Extract
  // Patterns… (internal/lint extract) to 2.182 MB: close to the gate.
  // On 2026-12-17 the motion tokens (#183: transitions in every emitter, the
  // spring solver and spring-fallback-drift) took it to 2.2003 MB: the gate
  // is now 2.3 MB, leaving room for the motion lint rules still to come.
  it("airframe.wasm is at most 12 MB raw and 2.3 MB with brotli", () => {
    const bytes = readFileSync(wasm);
    expect(bytes.length).toBeLessThanOrEqual(12_000_000);
    expect(brotliCompressSync(bytes).length).toBeLessThanOrEqual(2_300_000);
  }, 180_000); // brotli at its default quality 11 takes about a minute on this size
});
