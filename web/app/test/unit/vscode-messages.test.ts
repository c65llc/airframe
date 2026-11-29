// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The guards between the VS Code extension and the panel's webview: every
// message is checked for shape, id, path and size before anything acts on it.

import { describe, expect, it } from "vitest";

import { checkFromExtension, checkToExtension, MAX_WRITE_BYTES } from "../../src/host/vscode-messages.ts";

describe("checkToExtension (webview → extension)", () => {
  it("accepts every message shape", () => {
    const good = [
      { type: "readAll", id: 0 },
      { type: "stat", id: 1, path: "design-system/tokens.yaml" },
      { type: "core", id: 2, fn: "values", args: [{}] },
      { type: "core", id: 2, fn: "values", args: [] },
      { type: "core", id: 2, fn: "values", args: [{ contexts: [], file: "a.ts" }] },
      { type: "core", id: 2, fn: "matrix", args: [] },
      { type: "core", id: 2, fn: "lint", args: [] },
      { type: "core", id: 2, fn: "lint", args: [true] },
      { type: "core", id: 2, fn: "gamut", args: [{ space: "srgb", value: [0, 0, 0] }] },
      { type: "core", id: 3, fn: "tokenSet", args: [{ name: "x", set: {} }] },
      { type: "core", id: 3, fn: "show", args: ["color.brand"] },
      { type: "core", id: 3, fn: "find", args: ["brand"] },
      { type: "core", id: 3, fn: "find", args: ["brand", { limit: 5, retired: true }] },
      { type: "core", id: 3, fn: "find", args: ["", { type: "color", file: "src/a.css" }] },
      { type: "write", id: 4, changes: { "a/b.yaml": "text" } },
      { type: "usages", token: "color.brand" },
      { type: "ready" },
    ];
    for (const m of good) expect(checkToExtension(m)).toEqual({ ok: true, value: m });
  });

  it("refuses bad messages", () => {
    const bad: [string, unknown, RegExp?][] = [
      ["not an object", "readAll"],
      ["null", null],
      ["an array", []],
      ["unknown type", { type: "nope", id: 1 }],
      ["missing id", { type: "readAll" }],
      ["negative id", { type: "readAll", id: -1 }],
      ["fractional id", { type: "readAll", id: 1.5 }],
      ["core scope", { type: "core", id: 1, fn: "scope", args: [] }],
      ["core args not a list", { type: "core", id: 1, fn: "values", args: {} }],
      ["stat parent path", { type: "stat", id: 1, path: "../x" }],
      ["stat absolute path", { type: "stat", id: 1, path: "/abs" }],
      ["stat backslash path", { type: "stat", id: 1, path: "a\\b" }],
      ["stat empty path", { type: "stat", id: 1, path: "" }],
      ["write null value", { type: "write", id: 1, changes: { "a.yaml": null } }, /never deletes/],
      ["write over the cap", { type: "write", id: 1, changes: { "a.yaml": "x".repeat(MAX_WRITE_BYTES + 1) } }],
      ["write over the cap across files", { type: "write", id: 1, changes: { "a.yaml": "x".repeat(MAX_WRITE_BYTES), "b.yaml": "y" } }],
      ["write non-string", { type: "write", id: 1, changes: { "a.yaml": 3 } }],
      ["write bad path", { type: "write", id: 1, changes: { "../a.yaml": "x" } }],
      ["write empty", { type: "write", id: 1, changes: {} }],
      ["write non-string is text", { type: "write", id: 1, changes: { "a.yaml": 3 } }, /a change is text/],
      ["tokenSet with files", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "x", set: {}, files: {} }] }, /files/],
      ["values with files", { type: "core", id: 1, fn: "values", args: [{ files: {} }] }, /files/],
      ["gamut with base", { type: "core", id: 1, fn: "gamut", args: [{ base: {} }] }, /base/],
      ["values with head", { type: "core", id: 1, fn: "values", args: [{ head: {} }] }, /head/],
      ["values unknown option", { type: "core", id: 1, fn: "values", args: [{ nope: 1 }] }, /nope/],
      ["tokenSet no name", { type: "core", id: 1, fn: "tokenSet", args: [{ set: {} }] }, /name/],
      ["tokenSet empty name", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "", set: {} }] }, /name/],
      ["tokenSet two args", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "x", set: {} }, {}] }, /one object/],
      ["tokenSet set not object", { type: "core", id: 1, fn: "tokenSet", args: [{ name: "x", set: [] }] }, /set/],
      ["matrix with an arg", { type: "core", id: 1, fn: "matrix", args: [{}] }, /no arguments/],
      ["lint with a string", { type: "core", id: 1, fn: "lint", args: ["strict"] }, /lint/],
      ["gamut no arg", { type: "core", id: 1, fn: "gamut", args: [] }, /gamut/],
      ["show no arg", { type: "core", id: 1, fn: "show", args: [] }, /show/],
      ["show empty name", { type: "core", id: 1, fn: "show", args: [""] }, /show/],
      ["show with options", { type: "core", id: 1, fn: "show", args: ["x", { component: true }] }, /show/],
      ["show with files", { type: "core", id: 1, fn: "show", args: [{ files: {} }] }, /files/],
      ["find no query", { type: "core", id: 1, fn: "find", args: [] }, /find/],
      ["find query not text", { type: "core", id: 1, fn: "find", args: [3] }, /find/],
      ["find with files", { type: "core", id: 1, fn: "find", args: ["x", { files: {} }] }, /files/],
      ["find unknown option", { type: "core", id: 1, fn: "find", args: ["x", { nope: 1 }] }, /nope/],
      ["find limit not a count", { type: "core", id: 1, fn: "find", args: ["x", { limit: 1.5 }] }, /limit/],
      ["find retired not boolean", { type: "core", id: 1, fn: "find", args: ["x", { retired: "yes" }] }, /retired/],
      ["find file outside the project", { type: "core", id: 1, fn: "find", args: ["x", { file: "../a" }] }, /file/],
      ["find three args", { type: "core", id: 1, fn: "find", args: ["x", {}, {}] }, /find/],
      ["usages empty token", { type: "usages", token: "" }],
    ];
    for (const [what, msg, re] of bad) {
      const got = checkToExtension(msg);
      expect(got.ok, what).toBe(false);
      if (!got.ok) {
        expect(got.error, what).not.toBe("");
        if (re) expect(got.error, what).toMatch(re);
      }
    }
  });
});

describe("checkFromExtension (extension → webview)", () => {
  it("accepts both reply forms, reload and project", () => {
    const good = [
      { type: "reply", id: 1, ok: true, value: { a: 1 } },
      { type: "reply", id: 2, ok: false, error: "boom", name: "Error" },
      { type: "reload" },
      { type: "project", name: "design" },
    ];
    for (const m of good) expect(checkFromExtension(m)).toEqual({ ok: true, value: m });
  });

  it("refuses a malformed message", () => {
    const bad = [
      { type: "reply", id: 1 },
      { type: "reply", ok: true, value: 1 },
      { type: "reply", id: 1, ok: false },
      { type: "project" },
      { type: "nope" },
      null,
    ];
    for (const m of bad) {
      const got = checkFromExtension(m);
      expect(got.ok).toBe(false);
      if (!got.ok) expect(got.error).not.toBe("");
    }
  });
});
