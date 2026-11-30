// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token providers over the stub, answered by the real airframe.wasm
// on testdata/consumers: hover, definition, colours, completion and the
// quick fix each place what the core says, and the small pure helpers that
// place it.

import { afterAll, beforeAll, describe, expect, it } from "vitest";

import type { Completion, Diagnostic as Finding } from "@c65llc/airframe-core";

import { Projects } from "../../src/projects.ts";
import { toDiagnostic } from "../../src/diagnostics.ts";
import { colorOf, completionAt, OPENS, refAt, TokenProviders } from "../../src/tokens.ts";
import { CodeActionKind, Diagnostic, Position, Range, Uri } from "vscode";

import { core, loadProject } from "./wasm.ts";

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
  projects = new Projects(() => core);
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

  it("asks the core only where a reference could open", () => {
    for (const yes of ["x: var(--", "x: var(--su", "DesignTokens.", "DesignTokens.in", '"{ThemeResource ', '"{StaticResource Des', 'Resources["', "theme.space.sm"]) {
      expect(OPENS.test(yes), yes).toBe(true);
    }
    for (const no of ["color: red ", "x = 1", ""]) expect(OPENS.test(no), no).toBe(false);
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

  it("offers a fix on a fallback-literal finding from its structured literal", async () => {
    const text = ".x { outline-width: var(--hairline, 1px); }";
    const d = toDiagnostic(fallbackFinding(37, "1px"), Uri.file("/p/web/src/app.css"));
    const actions = (await providers.provideCodeActions(doc("/p/web/src/app.css", text), new Range(0, 36, 0, 36) as never, {
      diagnostics: [d],
    } as never)) as unknown as { title: string; diagnostics: unknown[]; edit: { replaced: { range: Range; text: string }[] } }[];
    expect(actions.map((a) => a.title)).toEqual(["Replace with token hairline (var(--hairline))"]);
    expect(actions[0]?.diagnostics).toEqual([d]);
    const [edit] = actions[0]?.edit.replaced ?? [];
    expect(text.slice(edit?.range.start.character, edit?.range.end.character)).toBe("1px");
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
