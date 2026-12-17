// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token providers over the stub, answered by the real airframe.wasm
// on testdata/consumers: hover, definition, colours, completion and the
// quick fix each place what the core says, and the small pure helpers that
// place it.

import { afterAll, beforeAll, describe, expect, it } from "vitest";

import type { AirframeCore, Completion, Diagnostic as Finding, TriggersResult } from "@c65llc/airframe-core";

import { Projects } from "../../src/projects.ts";
import { toDiagnostic } from "../../src/diagnostics.ts";
import { colorOf, completionAt, openersOf, refAt, registerCompletion, TokenProviders } from "../../src/tokens.ts";
import { CodeActionKind, Diagnostic, Position, Range, Uri } from "vscode";

import { core, loadProject } from "./wasm.ts";
import { memoryConfigWatch } from "./vscode-stub.ts";

/** A stand-in TextDocument over text. */
function doc(path: string, text: string) {
  const lines = text.split("\n");
  const offset = (p: { line: number; character: number }) => lines.slice(0, p.line).reduce((n, l) => n + l.length + 1, 0) + p.character;
  return {
    uri: Uri.file(path),
    version: 1,
    isDirty: false,
    lineCount: lines.length,
    getText: (r?: Range) => (r ? text.slice(offset(r.start), offset(r.end)) : text),
    lineAt: (n: number) => ({ text: lines[n] ?? "" }),
  } as never;
}

let files: Record<string, string>;
let projects: Projects;
let providers: TokenProviders;

beforeAll(async () => {
  files = loadProject("/p");
  projects = new Projects(() => core, memoryConfigWatch);
  await projects.refresh();
  providers = new TokenProviders(projects);
});

afterAll(() => projects.dispose());

const app = () => doc("/p/web/src/app.css", files["web/src/app.css"] ?? "");
const at = (text: string, needle: string, delta = 2) => {
  const lines = text.split("\n");
  const line = lines.findIndex((l) => l.includes(needle));
  return new Position(line, (lines[line] ?? "").indexOf(needle) + delta);
};

describe("hover and definition", () => {
  it("hovers a reference with the token's card, and goes to its declaration", async () => {
    const pos = at(files["web/src/app.css"] ?? "", "--surface");
    const hover = (await providers.provideHover(app(), pos as never)) as unknown as { contents: { value: string }[] };
    expect(hover.contents[0]?.value).toContain("Airframe token **surface**");
    expect(hover.contents[1]?.value).toContain("command:airframe.usages");

    const loc = (await providers.provideDefinition(app(), pos as never)) as unknown as { uri: Uri; range: Position };
    expect(loc.uri.path).toBe("/p/design-system/tokens/semantic.tokens.json");
    const declared = (files["design-system/tokens/semantic.tokens.json"] ?? "").split("\n")[loc.range.line];
    expect(declared).toContain('"surface"');
  });

  it("does not hover an undeclared reference, or text that is none", async () => {
    const text = files["web/src/app.css"] ?? "";
    expect(await providers.provideHover(app(), at(text, "--accnet") as never)).toBeUndefined();
    expect(await providers.provideHover(app(), at(text, "border-color", 0) as never)).toBeUndefined();
    expect(await providers.provideHover(doc("/elsewhere/x.css", "a { color: var(--ink); }"), new Position(0, 18) as never)).toBeUndefined();
  });
});

describe("colours", () => {
  it("puts the core's base hex on each colour reference, and edits nothing", async () => {
    const colours = (await providers.provideDocumentColors(app())) as unknown as { range: Range; color: { red: number } }[];
    const model = await projects.model(projects.all()[0] as never);
    const surface = model.tokens.get("surface")?.values[0]?.hex;
    expect(surface).toMatch(/^#[0-9a-f]{6}$/);
    const lines = (files["web/src/app.css"] ?? "").split("\n");
    const onSurface = colours.find((c) => lines[c.range.start.line]?.includes("--surface"));
    expect(onSurface?.color.red).toBeCloseTo(parseInt(surface?.slice(1, 3) ?? "", 16) / 255);
    // hairline is a dimension: no swatch on its line.
    expect(colours.some((c) => lines[c.range.start.line]?.includes("var(--hairline"))).toBe(false);
    expect(providers.provideColorPresentations()).toEqual([]);
  });
});

describe("completion", () => {
  const labels = async (path: string, line: string) => {
    const items = (await providers.provideCompletionItems(doc(path, line), new Position(0, line.length) as never)) as unknown as {
      label: { label: string };
      insertText: string;
      range: Range;
    }[];
    return items;
  };

  it("offers what the file may read after var(--, spelt whole, replacing what was typed", async () => {
    const items = await labels("/p/web/src/app.css", ".x { color: var(--su");
    const names = items.map((i) => i.label.label);
    expect(names).toContain("surface");
    expect(names).not.toContain("button-bg");
    expect(names).not.toContain("gray-50");
    const surface = items.find((i) => i.label.label === "surface");
    expect(surface?.insertText).toBe("var(--surface)");
    expect(surface?.range.start.character).toBe(".x { color: ".length);
    expect((await labels("/p/web/src/app.css", ".x { color: re")) ?? []).toEqual([]);
  });

  it("offers a component's tokens to its owners only", async () => {
    const owner = (await labels("/p/web/src/button/Button.tsx", "const c = 'var(--")).map((i) => i.label.label);
    expect(owner).toContain("button-bg");
  });

  it("asks the core only where a reference could open, as the core's triggers say", async () => {
    const { opens } = openersOf(await core.triggers());
    for (const yes of ["x: var(--", "x: var(--su", "DesignTokens.", "DesignTokens.in", '"{ThemeResource ', '"{StaticResource Des', 'Resources["', "theme.space.sm"]) {
      expect(opens.test(yes), yes).toBe(true);
    }
    for (const no of ["color: red ", "x = 1", "", "var(", "var(-", "x = a b"]) expect(opens.test(no), no).toBe(false);
  });

  // The hard-coded list this replaced triggered on ( - . space [ and ";
  // ( and [ never ended a stem, so completion there found nothing.
  it("triggers on the last character of every stem the core completes after, as before", async () => {
    const { triggers, opens } = openersOf(await core.triggers());
    expect(new Set(triggers)).toEqual(new Set(["-", ".", " ", '"']));
    const consumers = [
      "web/src/app.css",
      "web/src/button/Button.tsx",
      "apple/Sources/ContentView.swift",
      "android/src/main/Screen.kt",
      "windows/App/MainPage.xaml",
      "windows/App/MainPage.xaml.cs",
    ];
    for (const file of consumers) {
      const list = await core.complete(files, file);
      expect(list.length, file).toBeGreaterThan(0);
      for (const stem of new Set(list.flatMap((c) => c.stems))) {
        expect(triggers, `${file}: ${stem}`).toContain(stem.at(-1));
        expect(opens.test(stem), `${file}: ${stem}`).toBe(true);
      }
    }
  });

  it("completes an adapter it has never heard of, from the core's triggers alone", () => {
    const t: TriggersResult = {
      adapters: [{ adapter: "future", extensions: [".fut"], opens: ["@{tok:"], triggers: [":"] }],
      wrapper: { opens: ["."], triggers: ["."] },
    };
    const { triggers, opens } = openersOf(t);
    expect(triggers).toEqual([":", "."]);
    expect(opens.test("x = @{tok:acc")).toBe(true);
    expect(opens.test("x = @{tok")).toBe(false);
    expect(openersOf({ adapters: [], wrapper: { opens: [], triggers: [] } }).opens.test("anything")).toBe(false);
  });

  it("offers each existing format's tokens after its stem, spelt as it reads them", async () => {
    const cases: [string, string, string][] = [
      ["/p/apple/Sources/ContentView.swift", "  .padding(DesignTokens.", "DesignTokens."],
      ["/p/android/src/main/Screen.kt", "val x = DesignTokens.", "DesignTokens."],
      ["/p/windows/App/MainPage.xaml", '<Border Background="{ThemeResource Des', "{ThemeResource "],
      ["/p/windows/App/MainPage.xaml.cs", 'var a = Resources["Des', 'Resources["'],
      ["/p/web/src/page.tsx", "const g = theme.space.", "theme.space."],
    ];
    for (const [path, line, stem] of cases) {
      const items = await labels(path, line);
      expect(items.length, path).toBeGreaterThan(0);
      for (const i of items) expect(i.range.start.character, `${path}: ${i.insertText}`).toBe(line.lastIndexOf(stem));
    }
  });

  it("registers completion at once, and again with the core's triggers once it has them", async () => {
    const registered: string[][] = [];
    const disposed: string[][] = [];
    const fresh = new Projects(() => core, memoryConfigWatch);
    const p = new TokenProviders(fresh);
    const reg = registerCompletion(p, fresh, (triggers) => {
      registered.push(triggers);
      return { dispose: () => disposed.push(triggers) };
    });
    expect(registered).toEqual([[]]);
    await fresh.refresh(); // a project appears
    await p.openers();
    await new Promise((r) => setTimeout(r, 0));
    expect(registered).toHaveLength(2);
    expect(new Set(registered[1])).toEqual(new Set(["-", ".", " ", '"']));
    expect(disposed).toEqual([[]]);
    reg.dispose();
    expect(disposed).toHaveLength(2);
    fresh.dispose();
  });

  it("does not complete while the core cannot say where references open", async () => {
    const broken = { ...core, triggers: () => Promise.reject(new Error("no core")) } as AirframeCore;
    const fresh = new Projects(() => broken, memoryConfigWatch);
    await fresh.refresh();
    const p = new TokenProviders(fresh);
    const line = ".x { color: var(--su";
    expect(await p.provideCompletionItems(doc("/p/web/src/app.css", line), new Position(0, line.length) as never)).toBeUndefined();
    fresh.dispose();
  });

  it("finds the stem of a completion in the text before the cursor", () => {
    const c = { stems: ["{ThemeResource ", "{StaticResource "], spelling: "{ThemeResource DesignSurface}" } as Completion;
    expect(completionAt(c, 'Background="{StaticResource Des')).toEqual({ from: 12, stem: "{StaticResource " });
    expect(completionAt(c, 'Background="{StaticResource Des x')).toBeUndefined();
    expect(completionAt(c, "nothing")).toBeUndefined();
  });
});

describe("the literal quick fix", () => {
  it("offers to replace a selected literal with the readable token it equals", async () => {
    const text = ".x { outline-width: 1px; }";
    const sel = new Range(0, 20, 0, 23);
    const actions = (await providers.provideCodeActions(doc("/p/web/src/app.css", text), sel as never, { diagnostics: [] } as never)) as unknown as {
      title: string;
      kind: unknown;
      edit: unknown;
    }[];
    expect(actions.map((a) => a.title)).toEqual(["Replace with token hairline (var(--hairline))"]);
    expect(actions[0]?.kind).toBe(CodeActionKind.QuickFix);
  });

  it("prefers a fix only when exactly one readable token matches (M2)", async () => {
    const one = ".x { outline-width: 1px; }";
    const [only] = (await providers.provideCodeActions(doc("/p/web/src/app.css", one), new Range(0, 20, 0, 23) as never, {
      diagnostics: [],
    } as never)) as unknown as { isPreferred?: boolean }[];
    expect(only?.isPreferred).toBe(true);

    // In the button's own file, surface and button-ink (which aliases it) are both readable.
    const two = "const c = 'oklch(0.98 0.004 250)';";
    const actions = (await providers.provideCodeActions(doc("/p/web/src/button/Button.tsx", two), new Range(0, 11, 0, 32) as never, {
      diagnostics: [],
    } as never)) as unknown as { title: string; isPreferred?: boolean }[];
    expect(actions.map((a) => a.title).sort()).toEqual([
      "Replace with token button-ink (var(--button-ink))",
      "Replace with token surface (var(--surface))",
    ]);
    expect(actions.some((a) => a.isPreferred)).toBe(false);
  });

  it("carries each fallback-literal finding's literal, at its column, as lint emits it", async () => {
    const report = await core.lint(files);
    const found = report.errors.concat(report.warnings).filter((d) => d.rule === "fallback-literal");
    expect(found.length).toBeGreaterThan(0);
    for (const f of found) {
      const line = (files[f.file] ?? "").split("\n")[(f.line ?? 1) - 1] ?? "";
      expect(f.literal).toBeTruthy();
      expect(line.slice((f.col ?? 1) - 1).startsWith(f.literal ?? "\u0000")).toBe(true);
    }
  });

  /** A fallback-literal finding on text's first line, as lint reports it, with literal at col (1-based). */
  const fallbackFinding = (col: number, literal: string | undefined): Finding => ({
    rule: "fallback-literal",
    severity: "warn",
    file: "web/src/app.css",
    path: "",
    line: 1,
    col,
    // A message the quick fix must not read: only literal says what to replace.
    message: "the wording of this message is not a contract",
    docs: "https://airframe.uijig.com/rules/fallback-literal/",
    ...(literal === undefined ? {} : { literal }),
  });

  type Fix = { title: string; isPreferred?: boolean; diagnostics: unknown[]; edit: { replaced: { range: Range; text: string }[] } };
  /** applied is text with fix's edits made (one line). */
  const applied = (text: string, fix: Fix | undefined): string =>
    [...(fix?.edit.replaced ?? [])]
      .sort((a, b) => b.range.start.character - a.range.start.character)
      .reduce((t, e) => t.slice(0, e.range.start.character) + e.text + t.slice(e.range.end.character), text);

  it("never offers the token the var() already reads: a fallback equal to it can only be dropped", async () => {
    const text = ".x { outline-width: var(--hairline, 1px); }";
    const d = toDiagnostic(fallbackFinding(37, "1px"), Uri.file("/p/web/src/app.css"));
    const actions = (await providers.provideCodeActions(doc("/p/web/src/app.css", text), new Range(0, 36, 0, 36) as never, {
      diagnostics: [d],
    } as never)) as unknown as Fix[];
    expect(actions.map((a) => a.title)).toEqual(["Drop the fallback"]);
    expect(actions[0]?.isPreferred).toBe(true);
    expect(actions[0]?.diagnostics).toEqual([d]);
    expect(applied(text, actions[0])).toBe(".x { outline-width: var(--hairline); }");
  });

  it("offers another token the fallback equals, and dropping the fallback, from the finding's structured literal", async () => {
    // surface's base value, the fallback of a var() that reads ink.
    const text = ".x { color: var(--ink, oklch(0.98 0.004 250)); }";
    const d = toDiagnostic(fallbackFinding(24, "oklch(0.98 0.004 250)"), Uri.file("/p/web/src/app.css"));
    const actions = (await providers.provideCodeActions(doc("/p/web/src/app.css", text), new Range(0, 23, 0, 23) as never, {
      diagnostics: [d],
    } as never)) as unknown as Fix[];
    expect(actions.map((a) => a.title)).toEqual(["Replace with token surface (var(--surface))", "Drop the fallback"]);
    expect(actions.map((a) => a.isPreferred === true)).toEqual([true, false]);
    for (const a of actions) expect(a.diagnostics).toEqual([d]);
    expect(applied(text, actions[0])).toBe(".x { color: var(--ink, var(--surface)); }");
    expect(applied(text, actions[1])).toBe(".x { color: var(--ink); }");
  });

  it("offers nothing on a fallback-literal finding without a literal, or whose literal is no longer there", async () => {
    const text = ".x { outline-width: var(--hairline, 1px); }";
    const uri = Uri.file("/p/web/src/app.css");
    // No structured literal: an older core, or a diagnostic this extension did not publish.
    const bare = new Diagnostic(new Range(0, 36, 0, 44), "var(--hairline) has the literal fallback 1px; a fallback hides a missing token", 0);
    bare.source = "airframe";
    bare.code = "fallback-literal";
    // A literal the text no longer holds at that column (the line was edited since lint ran).
    const stale = toDiagnostic(fallbackFinding(37, "2px"), uri);
    const missing = toDiagnostic(fallbackFinding(37, undefined), uri);
    for (const d of [bare, stale, missing]) {
      const actions = await providers.provideCodeActions(doc("/p/web/src/app.css", text), new Range(0, 36, 0, 36) as never, {
        diagnostics: [d],
      } as never);
      expect(actions).toEqual([]);
    }
  });
});

describe("helpers", () => {
  it("colorOf reads a hex as the editor's colour", () => {
    expect(colorOf("#ff000080")).toEqual({ red: 1, green: 0, blue: 0, alpha: 128 / 255 });
    expect(colorOf("#00ff00")).toEqual({ red: 0, green: 1, blue: 0, alpha: 1 });
    expect(colorOf("red")).toBeUndefined();
    expect(colorOf(undefined)).toBeUndefined();
  });

  it("refAt finds the reference whose span holds a position, ends included", () => {
    const refs = [{ line: 2, col: 5, endCol: 10, raw: "--ink", token: "ink", via: "direct", platform: "web" }];
    expect(refAt(refs, new Position(1, 4) as never)).toBe(refs[0]);
    expect(refAt(refs, new Position(1, 9) as never)).toBe(refs[0]);
    expect(refAt(refs, new Position(1, 10) as never)).toBeUndefined();
    expect(refAt(refs, new Position(0, 5) as never)).toBeUndefined();
  });
});
