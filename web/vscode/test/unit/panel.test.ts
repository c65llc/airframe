// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { mkdirSync, mkdtempSync, rmSync, symlinkSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { describe, expect, it } from "vitest";

import type { EditResult } from "@c65llc/airframe-core";

import { confinedPath, csp, EDITED_NOTICE, statPath, HeldEdit, inScope, pageHtml, PanelRefusal, resolvedUnder, resolvesUnder } from "../../src/panel.ts";
import type { Project } from "../../src/projects.ts";

const project = (name: string): Project => ({ name }) as unknown as Project;

const result = (): EditResult =>
  ({
    files: { "tokens/color.yaml": "a: 1\n" },
    generated: { "out/tokens.css": ":root{}\n" },
    diffs: {},
    lint: { findings: [] },
    lintDelta: { added: [], removed: [] },
  }) as unknown as EditResult;

describe("csp", () => {
  it("is strict", () => {
    expect(csp("vscode-webview://x", "n0nce")).toBe(
      "default-src 'none'; script-src 'nonce-n0nce'; style-src vscode-webview://x; font-src vscode-webview://x; img-src vscode-webview://x blob: data:",
    );
    expect(csp("vscode-webview://x", "n0nce")).not.toContain("wasm");
  });
});

describe("pageHtml", () => {
  it("carries its config inertly", () => {
    const config = { project: "</script><b>", route: "tokens" };
    const html = pageHtml({ cspSource: "s", nonce: "n", script: "embed.js", style: "embed.css", config });
    const m = /<script type="application\/json" id="airframe-embed">([\s\S]*?)<\/script>/.exec(html);
    const text = m?.[1] ?? "";
    expect(text).not.toBe("");
    expect(text).not.toContain("</script");
    expect(JSON.parse(text)).toEqual(config);
    // Only the config script and the bundle's tag may close a script.
    expect(html.match(/<\/script/g)).toHaveLength(2);
  });
});

const tokenOperation = () => ({ method: "tokenSet" as const, args: { name: "accent", set: { $value: "{blue.300}" } } });

describe("HeldEdit", () => {
  it("only the held result can be taken", () => {
    const held = new HeldEdit();
    const p = project("a");
    const r = result();
    const base = { "tokens/color.yaml": "a: 0\n", "out/tokens.css": null };
    const changes = { ...r.files, ...r.generated };
    held.hold(p, base, r, tokenOperation());
    expect(held.take(p, changes)).toEqual({ base, result: r, operation: tokenOperation() });
    expect(() => held.take(p, { ...changes, "tokens/color.yaml": "a: 2\n" })).toThrow(PanelRefusal);
    expect(() => held.take(p, { ...changes, "extra.yaml": "x" })).toThrow(PanelRefusal);
    expect(() => held.take(p, { "tokens/color.yaml": "a: 1\n" })).toThrow(PanelRefusal);
    expect(() => held.take(project("b"), changes)).toThrow(PanelRefusal);
    // A second hold replaces the first: its changes are then refused.
    const r2: EditResult = { ...r, files: { "tokens/color.yaml": "a: 3\n" } };
    held.hold(p, base, r2, tokenOperation());
    expect(() => held.take(p, changes)).toThrow(PanelRefusal);
    expect(held.take(p, { ...r2.files, ...r2.generated }).result).toBe(r2);
  });

  it("clear drops the held edit", () => {
    const held = new HeldEdit();
    const p = project("a");
    const r = result();
    held.hold(p, {}, r, tokenOperation());
    held.clear();
    expect(() => held.take(p, { ...r.files, ...r.generated })).toThrow(PanelRefusal);
  });
});

describe("inScope", () => {
  it("refuses a path outside scope", () => {
    const scoped = new Set(["tokens/color.yaml"]);
    expect(() => inScope(["tokens/color.yaml"], scoped)).not.toThrow();
    expect(() => inScope(["tokens/color.yaml", ".vscode/settings.json"], scoped)).toThrow(/\.vscode\/settings\.json/);
    expect(() => inScope(["airframe.yaml"], scoped)).toThrow(PanelRefusal);
  });
});

describe("HeldEdit's args", () => {
  it("come back with the edit they made", () => {
    const held = new HeldEdit();
    const p = project("a");
    const r = result();
    const args = { name: "accent", set: { $value: "{blue.300}" } };
    held.hold(p, {}, r, { method: "tokenSet", args });
    expect(held.take(p, { ...r.files, ...r.generated }).operation).toEqual({ method: "tokenSet", args });
  });
});

describe("resolvesUnder", () => {
  it("follows symbolic links, and a file not yet made by its nearest folder", async () => {
    const root = mkdtempSync(join(tmpdir(), "airframe-panel-"));
    const outside = mkdtempSync(join(tmpdir(), "airframe-outside-"));
    try {
      mkdirSync(join(root, "out"));
      symlinkSync(outside, join(root, "linked"));
      expect(await resolvesUnder(root, join(root, "out", "tokens.css"))).toBe(true);
      expect(await resolvesUnder(root, join(root, "new", "dir", "tokens.css"))).toBe(true);
      expect(await resolvesUnder(root, join(root, "linked", "tokens.css"))).toBe(false);
      expect(await resolvesUnder(root, join(outside, "tokens.css"))).toBe(false);
      expect(await resolvesUnder(join(root, "missing"), join(root, "missing", "a"))).toBe(false);
    } finally {
      rmSync(root, { recursive: true, force: true });
      rmSync(outside, { recursive: true, force: true });
    }
  });
});

describe("confinedPath", () => {
  it("takes a plain project path", () => {
    for (const ok of ["design-system/tokens/a.tokens.json", "web/src/generated/tokens.css", ".gitattributes", "a/.hidden", "a/.vscodex/b", "dot.in.name"]) {
      expect(() => confinedPath(ok), ok).not.toThrow();
    }
  });

  it("refuses .git and .vscode in any case, a NUL and a drive, naming the path", () => {
    for (const bad of [
      ".git/hooks/pre-commit",
      "a/.GIT/x",
      ".git./x",
      "a/.git. ./x",
      ".git",
      ".vscode/tasks.json",
      "a/.VSCode/settings.json",
      ".vscode./tasks.json",
      "a\u0000b",
      "C:/x",
      "c:x",
    ]) {
      expect(() => confinedPath(bad), JSON.stringify(bad)).toThrow(PanelRefusal);
      expect(() => confinedPath(bad), JSON.stringify(bad)).toThrow(bad);
    }
  });
});

describe("confinedPath and the vendored base copy", () => {
  it("refuses a file of .airframe/base/, however it is spelt, and takes the rest of .airframe", () => {
    for (const bad of [".airframe/base/app-design/airframe.yaml", ".Airframe/BASE/x/a.json", ".airframe./base /x", "AIRFRAME~1/base/x"]) {
      expect(() => confinedPath(bad), bad).toThrow(PanelRefusal);
      expect(() => confinedPath(bad), bad).toThrow("vendored copy of the base");
    }
    for (const ok of [".airframe/skills.lock.json", ".airframe/pending/x", "web/.airframe/base/x", ".airframe/base"]) {
      expect(() => confinedPath(ok), ok).not.toThrow();
    }
  });
});

describe("confinedPath, however a path spells .git or .vscode", () => {
  it("refuses Windows short names and invisible code points", () => {
    for (const bad of [
      "GIT~1/hooks/x",
      "a/git~2/x",
      "vscode~2/x",
      "VSCODE~1/tasks.json",
      ".g\u200cit/x",
      ".vscode\ufeff/x",
      "\u200d.git/hooks/x",
      ".gi\u202et/x",
      ".git\u206a/x",
    ]) {
      expect(() => confinedPath(bad), JSON.stringify(bad)).toThrow(PanelRefusal);
    }
  });

  it("still takes a legitimate name, in NFC or NFD", () => {
    for (const ok of ["caf\u00e9/tokens.css", "cafe\u0301/tokens.css", "git~x/a", "my-git~1/a", "vscode/a", "a~1/b"]) {
      expect(() => confinedPath(ok), JSON.stringify(ok)).not.toThrow();
    }
  });
});

describe("resolvedUnder", () => {
  it("is the path a symbolic link resolves to, under the root, so it is checked too", async () => {
    const root = mkdtempSync(join(tmpdir(), "airframe-resolved-"));
    try {
      mkdirSync(join(root, ".git", "hooks"), { recursive: true });
      mkdirSync(join(root, ".vscode"));
      mkdirSync(join(root, "web"));
      symlinkSync(join(root, ".git", "hooks"), join(root, "out"));
      symlinkSync(join(root, ".vscode"), join(root, "web", "tokens"));
      expect(await resolvedUnder(root, join(root, "web", "a.css"))).toBe("web/a.css");
      expect(await resolvedUnder(root, join(root, "new", "dir", "a.css"))).toBe("new/dir/a.css");
      expect(await resolvedUnder(root, join(root, "out", "pre-commit"))).toBe(".git/hooks/pre-commit");
      expect(await resolvedUnder(root, join(root, "web", "tokens", "tasks.json"))).toBe(".vscode/tasks.json");
      expect(() => confinedPath(".git/hooks/pre-commit")).toThrow(PanelRefusal);
      expect(await resolvedUnder(root, join(tmpdir(), "elsewhere.css"))).toBeUndefined();
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });
});

describe("resolvedUnder and a link whose target is missing", () => {
  it("refuses to write through a dangling link, as the file or a folder on its path, and still takes a missing folder", async () => {
    const root = mkdtempSync(join(tmpdir(), "airframe-dangling-"));
    try {
      mkdirSync(join(root, ".git", "hooks"), { recursive: true });
      symlinkSync(join("..", ".git", "hooks", "pre-commit"), join(root, "out.css"));
      symlinkSync(join("..", ".git", "hooks", "missing"), join(root, "out"));
      await expect(resolvedUnder(root, join(root, "out.css"))).rejects.toThrow(PanelRefusal);
      await expect(resolvedUnder(root, join(root, "out.css"))).rejects.toThrow(/out\.css is a link to something that does not exist/);
      await expect(resolvedUnder(root, join(root, "out", "a.css"))).rejects.toThrow(/out is a link to something that does not exist/);
      expect(await resolvedUnder(root, join(root, "new", "dir", "a.css"))).toBe("new/dir/a.css");
      expect(await resolvesUnder(root, join(root, "out.css"))).toBe(false);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });
});

describe("statPath", () => {
  it("takes any name the project reads, even one the panel would never write", () => {
    for (const ok of ["web/src/\u0645\u06cc\u200c\u0634\u0648\u062f.css", "web/src/git~1/x.css", "a/so\u00adft.css", ".gitattributes", "web/a.css"]) {
      expect(() => statPath(ok), JSON.stringify(ok)).not.toThrow();
      // The write check is unchanged.
    }
    expect(() => confinedPath("web/src/git~1/x.css")).toThrow(PanelRefusal);
  });

  it("refuses a NUL or a drive", () => {
    for (const bad of ["a\u0000b", "C:/x", "c:x"]) expect(() => statPath(bad), JSON.stringify(bad)).toThrow(PanelRefusal);
  });
});

describe("EDITED_NOTICE", () => {
  it("speaks of the editor, not the disk", () => {
    expect(EDITED_NOTICE).toBe("Not applied: the token file changed in the editor since the preview; preview again.");
  });
});
