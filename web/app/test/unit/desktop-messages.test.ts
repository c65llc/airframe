// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The guards between the page and the desktop app's Rust side (ported from
// Gantry's tauri-messages test): every argument and answer is checked, and
// the commands are the ones build.rs and the capability list name.

import { readFileSync } from "node:fs";

import { describe, expect, it } from "vitest";

import { checkArgs, checkFilesChanged, checkRefusal, checkResult, AGENT_COMMANDS, checkMenuCommand, checkMenuOpen, CLI_COMMANDS, COMMANDS, GIT_ACCESS_COMMANDS, HISTORY_COMMANDS, inDesktop, MAX_SCOPE, MENU_COMMANDS, STUDIO_COMMANDS } from "../../src/host/desktop-messages.ts";
import type { Command } from "../../src/host/desktop-messages.ts";

describe("inDesktop", () => {
  it("is the desktop window's own global, never the user agent", () => {
    expect(inDesktop({})).toBe(false);
    expect(inDesktop({ __TAURI_INTERNALS__: {} })).toBe(true);
    expect(inDesktop({ navigator: { userAgent: "Tauri" } })).toBe(false);
  });
});

describe("checkArgs (page → Rust)", () => {
  it("passes each command's arguments", () => {
    const good: [Command, unknown][] = [
      ["open_dialog", {}],
      ["open_recent", { path: "/home/someone/proj" }],
      ["initialize_project", { files: { "airframe.yaml": "version: 1\n", "design-system/tokens/primitive.tokens.json": "{}\n" } }],
      ["recents", {}],
      ["walk", { rootId: 0, dir: "." }],
      ["walk", { rootId: 0, dir: "design-system" }],
      ["read_text", { rootId: 1, path: "airframe.yaml" }],
      ["stat", { rootId: 1, path: "a/b.json" }],
      ["write", { rootId: 0, changes: { "a.json": "{}", "made.json": null }, about: { label: "Rename Token", kept: ["a.json"] } }],
      ["refresh", { rootId: 0 }],
      ["set_scope", { rootId: 0, dirs: [".", "ds"], files: ["airframe.yaml"] }],
      ["git_refs", { rootId: 0 }],
      ["git_list", { rootId: 0, name: "refs/heads/main" }],
      ["git_list", { rootId: 0, name: "refs/tags/v1.2.0" }],
      ["git_list", { rootId: 0, name: "refs/heads/feat/x" }],
      ["git_read", { rootId: 0, commit: "0123456789abcdef0123456789abcdef01234567", paths: ["airframe.yaml"] }],
      ["cli_run", { rootId: 0, action: "extends-status" }],
      ["cli_run", { rootId: 0, action: "extends-update" }],
    ];
    for (const [cmd, args] of good) expect(checkArgs(cmd, args).ok, cmd).toBe(true);
  });

  it("refuses a write that does not say what it is called, or what History keeps of it", () => {
    const write = (about: unknown) => checkArgs("write", { rootId: 0, changes: { "a.json": "{}" }, about }).ok;
    for (const about of [undefined, null, {}, { label: 1, kept: [] }, { label: "Edit" }, { label: "Edit", kept: ["../a.json"] }, { label: "Edit", kept: [], more: 1 }]) {
      expect(write(about), JSON.stringify(about)).toBe(false);
    }
    expect(write({ label: "Edit", kept: [] })).toBe(true);
  });

  it("refuses an unknown command, missing or extra arguments, and a bad root id", () => {
    expect(checkArgs("rm" as Command, {}).ok).toBe(false);
    expect(checkArgs("walk", { rootId: 0 }).ok).toBe(false);
    expect(checkArgs("walk", { rootId: 0, dir: ".", extra: 1 }).ok).toBe(false);
    for (const rootId of [-1, 1.5, "0", 2 ** 32, null]) expect(checkArgs("refresh", { rootId }).ok, String(rootId)).toBe(false);
    expect(checkArgs("read_text", "x").ok).toBe(false);
    // A CLI run names one fixed action, never a program or an argument.
    for (const action of ["extends", "extends update --to x", "rm -rf /", "Extends-Status", 1]) expect(checkArgs("cli_run", { rootId: 0, action }).ok, String(action)).toBe(false);
  });

  it("refuses every path that is not project-relative, wherever it rides", () => {
    for (const bad of ["", "/etc/hosts", "../x", "a/../../x", "a//b", "a\\b", "./a", "C:\\x"]) {
      expect(checkArgs("read_text", { rootId: 0, path: bad }).ok, bad).toBe(false);
      expect(checkArgs("stat", { rootId: 0, path: bad }).ok, bad).toBe(false);
      expect(checkArgs("walk", { rootId: 0, dir: bad }).ok, bad).toBe(false);
      expect(checkArgs("write", { rootId: 0, changes: { [bad]: "x" } }).ok, bad).toBe(false);
      expect(checkArgs("set_scope", { rootId: 0, dirs: [bad], files: [] }).ok, bad).toBe(false);
      expect(checkArgs("set_scope", { rootId: 0, dirs: [], files: [bad] }).ok, bad).toBe(false);
    }
    expect(checkArgs("set_scope", { rootId: 0, dirs: [], files: ["."] }).ok).toBe(false);
  });

  it("refuses a ref that is not a branch's or tag's full name, and a commit that is not a SHA (Review Focus 2)", () => {
    for (const bad of [
      "--output=x",
      "-x",
      "",
      "HEAD",
      "main",
      "HEAD:ds",
      "refs/heads/main:ds",
      "refs/heads/a..b",
      "refs/heads/x^{tree}",
      "refs/heads/x~1",
      "refs/heads/x@{1}",
      "refs/heads/",
      "refs/remotes/origin/main",
      "refs/heads/a b",
      "refs/heads/a\0",
    ]) {
      expect(checkArgs("git_list", { rootId: 0, name: bad }).ok, bad).toBe(false);
    }
    for (const bad of ["HEAD", "0123", "--output=x", "0123456789ABCDEF0123456789abcdef01234567"]) {
      expect(checkArgs("git_read", { rootId: 0, commit: bad, paths: [] }).ok, bad).toBe(false);
    }
    expect(checkArgs("git_read", { rootId: 0, commit: "0123456789abcdef0123456789abcdef01234567", paths: ["../x"] }).ok).toBe(false);
  });

  it("refuses an empty write, a deletion, and an overlong scope", () => {
    expect(checkArgs("write", { rootId: 0, changes: {} }).ok).toBe(false);
    expect(checkArgs("write", { rootId: 0, changes: { "a.json": null } }).ok).toBe(false);
    const many = Array.from({ length: MAX_SCOPE + 1 }, (_, i) => `f${i}`);
    expect(checkArgs("set_scope", { rootId: 0, dirs: [], files: many }).ok).toBe(false);
    expect(checkArgs("initialize_project", { files: { "../x": "" } }).ok).toBe(false);
    expect(checkArgs("initialize_project", { files: { "airframe.yaml": 1 } }).ok).toBe(false);
    expect(checkArgs("initialize_project", { files: [] }).ok).toBe(false);
  });
});

describe("checkResult (Rust → page)", () => {
  it("passes each command's answer", () => {
    const good: [Command, unknown][] = [
      ["open_dialog", null],
      ["open_dialog", { rootId: 0, name: "proj" }],
      ["open_recent", { rootId: 2, name: "proj" }],
      ["initialize_project", null],
      ["initialize_project", { rootId: 4, name: "fresh" }],
      ["recents", [{ path: "/p", name: "p", openedAt: 1 }]],
      ["walk", ["a.json", "b/c.json"]],
      ["read_text", null],
      ["read_text", "text"],
      ["stat", null],
      ["stat", { mtime: 1.5, size: 3 }],
      ["write", ["a.json"]],
      ["refresh", null],
      ["set_scope", null],
      ["git_refs", { branches: [{ name: "refs/heads/main", short: "main" }], tags: [], current: null }],
      ["git_list", { commit: "0123456789abcdef0123456789abcdef01234567", files: [{ path: "airframe.yaml", size: 3 }] }],
      ["git_read", { files: { "airframe.yaml": "x" }, missing: ["a.json"] }],
      ["cli_run", null],
      ["cli_run", { command: "airframe extends status", code: 0, stdout: "ok", stderr: "", truncated: false, timedOut: false }],
      ["cli_run", { command: "airframe extends update", code: null, stdout: "", stderr: "", truncated: true, timedOut: true }],
    ];
    for (const [cmd, value] of good) expect(checkResult(cmd, value).ok, `${cmd} ${JSON.stringify(value)}`).toBe(true);
  });

  it("refuses an answer that is not what was asked for", () => {
    const bad: [Command, unknown][] = [
      ["open_dialog", { rootId: -1, name: "x" }],
      ["initialize_project", { name: "fresh" }],
      ["recents", [{ path: "", name: "p", openedAt: 1 }]],
      ["walk", ["../outside"]],
      ["walk", "a.json"],
      ["read_text", 3],
      ["stat", { mtime: 1, size: -1 }],
      ["stat", { mtime: Infinity, size: 1 }],
      ["write", ["/etc/hosts"]],
      ["refresh", 1],
      ["git_refs", { branches: [{ name: "HEAD", short: "HEAD" }], tags: [], current: null }],
      ["git_list", { commit: "HEAD", files: [] }],
      ["git_list", { commit: "0123456789abcdef0123456789abcdef01234567", files: [{ path: "../x", size: 1 }] }],
      ["git_read", { files: { "/etc/hosts": "x" }, missing: [] }],
      ["cli_run", { command: "x", code: 1.5, stdout: "", stderr: "", truncated: false, timedOut: false }],
      ["cli_run", { command: "x", code: 0, stdout: "", stderr: "", truncated: false }],
      ["cli_run", "ok"],
    ];
    for (const [cmd, value] of bad) expect(checkResult(cmd, value).ok, `${cmd} ${JSON.stringify(value)}`).toBe(false);
  });

  it("knows every command Rust registers", () => {
    const all = [...COMMANDS, ...AGENT_COMMANDS, ...CLI_COMMANDS, ...MENU_COMMANDS, ...STUDIO_COMMANDS, ...GIT_ACCESS_COMMANDS, ...HISTORY_COMMANDS].sort();
    // build.rs lists the commands, each needing a permission; capabilities/default.json grants them.
    const crate = new URL("../../../desktop/src-tauri/", import.meta.url);
    const build = readFileSync(new URL("build.rs", crate), "utf8");
    const listed = [...(build.match(/commands\(&\[([^\]]*)\]/)?.[1] ?? "").matchAll(/"(\w+)"/g)].map((m) => m[1]);
    expect(listed.sort()).toEqual(all);
    const caps = JSON.parse(readFileSync(new URL("capabilities/default.json", crate), "utf8")) as { permissions: string[] };
    const allowed = caps.permissions.filter((p) => p.startsWith("allow-")).map((p) => p.slice(6).replaceAll("-", "_"));
    expect(allowed.sort()).toEqual(all);
    // main.rs hands Tauri the same list.
    const main = readFileSync(new URL("src/main.rs", crate), "utf8");
    const handled = (main.match(/generate_handler!\[([^\]]*)\]/)?.[1] ?? "").split(",").map((s) => s.trim().split("::").pop() ?? "").filter(Boolean);
    expect(handled.sort()).toEqual(all);
  });
});

describe("checkRefusal and checkFilesChanged", () => {
  it("keeps a refusal's name and sentence, and describes anything else", () => {
    expect(checkRefusal({ name: "OutsideRootError", message: "no" })).toEqual({ name: "OutsideRootError", message: "no" });
    expect(checkRefusal("boom")).toEqual({ name: "DesktopError", message: "boom" });
    expect(checkRefusal({ name: "<script>", message: "x" }).name).toBe("DesktopError");
  });

  it("reads files-changed's root and paths, and nothing else", () => {
    expect(checkFilesChanged({ rootId: 2, paths: ["a.json"], truncated: false })).toEqual({
      ok: true,
      value: { rootId: 2, paths: ["a.json"], truncated: false },
    });
    for (const bad of [{ rootId: 2 }, { rootId: 2, paths: ["/etc/hosts"], truncated: false }, { rootId: -1, paths: [], truncated: false }, null]) {
      expect(checkFilesChanged(bad).ok, JSON.stringify(bad)).toBe(false);
    }
  });
});

describe("checkMenuOpen and checkMenuCommand", () => {
  it("reads the folder dialog, a recent checkout, and a command's id", () => {
    expect(checkMenuOpen({ kind: "folder" })).toEqual({ ok: true, value: { kind: "folder" } });
    expect(checkMenuOpen({ kind: "recent", path: "/p/a" })).toEqual({ ok: true, value: { kind: "recent", path: "/p/a" } });
    expect(checkMenuCommand({ id: "format" })).toEqual({ ok: true, value: { id: "format" } });
  });

  it("refuses anything else", () => {
    for (const bad of [null, "folder", { kind: "recent" }, { kind: "recent", path: "" }, { kind: "folder", path: "/x" }, { kind: "other" }]) {
      expect(checkMenuOpen(bad).ok, JSON.stringify(bad)).toBe(false);
    }
    for (const bad of [null, {}, { id: "" }, { id: 1 }, { id: "a", x: 1 }]) expect(checkMenuCommand(bad).ok, JSON.stringify(bad)).toBe(false);
  });
});
