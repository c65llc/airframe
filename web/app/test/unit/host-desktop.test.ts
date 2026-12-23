// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The desktop host over a mocked invoke (ported from Gantry's host-tauri
// test): a fake of the Rust commands that keeps the project in memory. It
// reads through selectFiles and tells Rust the scope, sends only root ids
// and clean paths, never asks for a deletion, and files-changed drives the
// app's check of the files on disk, as focus does in the PWA (Review
// Focus 4: an outside edit in scope lints again; the app's own write does not).

import type { Files, LintReport } from "@c65llc/airframe-core";
import { describe, expect, it, vi } from "vitest";

import { createProject, DesktopError, DesktopHost, desktopNativeMenu, followChanges, MENU_CLOSE, onMenuClose, onMenuOpen, openDialog, openRecentCheckout, recentCheckouts } from "../../src/host/desktop.ts";
import { FILES_CHANGED, MENU_COMMAND, MENU_OPEN } from "../../src/host/desktop-messages.ts";
import { saves } from "../../src/host/history-port.ts";
import { DeletionRefusedError, InvalidPathError, NoProjectError } from "../../src/host/host.ts";
import { createState, RELOADED_NOTICE } from "../../src/state.ts";
import type { StateCore } from "../../src/state.ts";
import { FakeDesktop } from "./desktop-fake.ts";
import { fakeScope } from "./fake-scope.ts";

const TOKENS = "ds/a.tokens.json";

function project(): Record<string, string> {
  return {
    "airframe.yaml": "version: 1\ncontent: ds\n",
    [TOKENS]: "{}\n",
    "web/src/app.css": ".a {}\n",
    "notes/todo.txt": "unrelated\n",
  };
}

function lintCore(): StateCore & { lints: Files[] } {
  const lints: Files[] = [];
  return {
    lints,
    lint(files: Files): Promise<LintReport> {
      lints.push(files);
      return Promise.resolve({ version: 1, errors: [], warnings: [] });
    },
  };
}

function host(desk: FakeDesktop) {
  return new DesktopHost(desk.bridge(), { rootId: 0, name: "proj" }, { scope: fakeScope });
}

describe("DesktopHost reads", () => {
  it("is a writing host named for its folder", () => {
    const h = host(new FakeDesktop(project()));
    expect(h.kind).toBe("desktop");
    expect(h.name).toBe("proj");
    expect(h.canWrite).toBe(true);
  });

  it("reads what scope reaches through Rust, and tells Rust that scope", async () => {
    const desk = new FakeDesktop(project());
    const files = await host(desk).readAll();
    expect(Object.keys(files).sort()).toEqual(["airframe.yaml", TOKENS, "web/src/app.css"]);
    expect(desk.called("walk").map((a) => a["dir"])).toEqual(["ds", "web/src"]);
    expect(desk.called("read_text").map((a) => a["path"])).not.toContain("notes/todo.txt");
    expect(desk.called("set_scope")).toEqual([
      { rootId: 0, dirs: ["ds", "web/src"], files: ["airframe.yaml", TOKENS, "gantry.yaml", "out/big.css", "out/tokens.css", "web/src/app.css"] },
    ]);
  });

  it("refuses a folder with no airframe.yaml", async () => {
    await expect(host(new FakeDesktop({})).readAll()).rejects.toBeInstanceOf(NoProjectError);
  });

  it("reads one file and a stat", async () => {
    const h = host(new FakeDesktop(project()));
    expect(await h.read(TOKENS)).toBe("{}\n");
    expect(await h.read("ds/missing.json")).toBeNull();
    expect(await h.stat(TOKENS)).toMatchObject({ size: 3 });
    expect(await h.stat("ds/missing.json")).toBeNull();
  });

  it("never sends a path that is not project-relative", async () => {
    const desk = new FakeDesktop(project());
    const h = host(desk);
    for (const bad of ["../x", "/etc/hosts", "a//b", "C:\\x", ""]) {
      await expect(h.read(bad), bad).rejects.toBeInstanceOf(InvalidPathError);
      await expect(h.stat(bad), bad).rejects.toBeInstanceOf(InvalidPathError);
      await expect(h.write({ [bad]: "x" }), bad).rejects.toBeInstanceOf(InvalidPathError);
    }
    expect(desk.calls).toEqual([]);
  });

  it("refuses an answer that is not what was asked for", async () => {
    const desk = new FakeDesktop(project());
    desk.invoke = () => Promise.resolve(["../outside"]);
    await expect(host(desk).readAll()).rejects.toMatchObject({ name: "InvalidAnswer" });
  });
});

describe("DesktopHost writes", () => {
  it("writes text, and refuses a deletion before Rust", async () => {
    const desk = new FakeDesktop(project());
    const h = host(desk);
    await h.write({ [TOKENS]: '{"a": 1}\n', "web/src/generated.css": ":root {}\n" });
    expect(desk.files.get(TOKENS)?.text).toBe('{"a": 1}\n');
    expect(desk.called("write")).toEqual([{ rootId: 0, changes: { [TOKENS]: '{"a": 1}\n', "web/src/generated.css": ":root {}\n" }, about: { label: "Edit", kept: [] } }]);
    await expect(h.write({ "airframe.yaml": null })).rejects.toBeInstanceOf(DeletionRefusedError);
    await h.write({});
    expect(desk.called("write")).toHaveLength(1);
  });

  it("asks Rust to delete a file the page wrote, and says what the change is called", async () => {
    const desk = new FakeDesktop(project());
    const h = host(desk);
    const before = saves.value;
    await h.write({ "ds/new.json": "{}" }, { label: "Import CSS", kept: ["ds/new.json"] });
    await h.write({ "ds/new.json": null }, { label: "Undo Import CSS", kept: ["ds/new.json"] });
    expect(desk.called("write").at(-1)).toEqual({ rootId: 0, changes: { "ds/new.json": null }, about: { label: "Undo Import CSS", kept: ["ds/new.json"] } });
    expect(saves.value).toBe(before + 2);
  });

  it("takes back a new file whose creation never got as far as its write", async () => {
    const desk = new FakeDesktop(project());
    await host(desk).write({ "ds/new.json": null });
    expect(desk.called("write").at(-1)).toMatchObject({ changes: { "ds/new.json": null } });
  });

  it("passes Rust's refusal on by name", async () => {
    const desk = new FakeDesktop(project());
    desk.refuseWrite = { name: "OutsideRootError", message: "x leads outside the project" };
    const err = await host(desk).write({ "x.json": "{}" }).catch((e: unknown) => e);
    expect(err).toBeInstanceOf(DesktopError);
    expect(err).toMatchObject({ name: "OutsideRootError", message: "x leads outside the project" });
  });
});

describe("reading a git ref, for Compare git refs", () => {
  it("lists the branches and tags, and reads a ref as scope reaches it, one git_read per round", async () => {
    const desk = new FakeDesktop(project());
    desk.refs = {
      "refs/heads/main": project(),
      "refs/tags/v1": { "airframe.yaml": "version: 1\ncontent: ds\n", [TOKENS]: '{"old": 1}\n', "notes/todo.txt": "x\n" },
    };
    const h = host(desk);
    const refs = await h.gitRefs();
    expect(refs.branches.map((r) => r.short)).toEqual(["main"]);
    expect(refs.tags).toEqual([{ name: "refs/tags/v1", short: "v1" }]);
    expect(refs.current).toBe("refs/heads/main");
    const files = await h.readRef("refs/tags/v1");
    expect(files).toEqual({ "airframe.yaml": "version: 1\ncontent: ds\n", [TOKENS]: '{"old": 1}\n' });
    // airframe.yaml, then each round's reads together.
    expect(desk.called("git_read").length).toBeLessThanOrEqual(3);
    expect(desk.called("git_read").flatMap((a) => a["paths"] as string[])).not.toContain("notes/todo.txt");
    // Nothing of the working tree was read for it.
    expect(desk.called("read_text")).toEqual([]);
  });

  it("gives no files for a ref from before the project had airframe.yaml", async () => {
    const desk = new FakeDesktop(project());
    desk.refs = { "refs/tags/v0": { "README.md": "x\n" } };
    expect(await host(desk).readRef("refs/tags/v0")).toEqual({});
    expect(desk.called("git_read")).toEqual([]);
  });

  it("never sends a ref that is not a branch's or tag's full name, and passes Rust's refusal on", async () => {
    const desk = new FakeDesktop(project());
    const h = host(desk);
    for (const bad of ["--output=x", "HEAD", "main", "HEAD:ds", "refs/heads/a..b", "refs/heads/x^{tree}", "refs/remotes/origin/main"]) {
      await expect(h.readRef(bad), bad).rejects.toMatchObject({ name: "InvalidArgument" });
    }
    expect(desk.called("git_list")).toEqual([]);
    await expect(h.readRef("refs/heads/nope")).rejects.toMatchObject({ name: "RefError" });
  });
});

describe("opening a folder and the recent checkouts", () => {
  it("opens through the dialog, or gives null when it is cancelled", async () => {
    const desk = new FakeDesktop(project());
    expect((await openDialog(desk.bridge(), { scope: fakeScope }))?.name).toBe("proj");
    desk.picked = false;
    expect(await openDialog(desk.bridge(), { scope: fakeScope })).toBeNull();
  });

  it("has Rust write a new project into the folder its dialog picks, or gives null when it is cancelled", async () => {
    const desk = new FakeDesktop({});
    const files = { "airframe.yaml": "version: 1\n", "design-system/tokens/primitive.tokens.json": "{}\n" };
    const host = await createProject(desk.bridge(), files, { scope: fakeScope });
    expect(host).toBeInstanceOf(DesktopHost);
    expect(desk.calls.find(([cmd]) => cmd === "initialize_project")?.[1]).toEqual({ files });
    desk.picked = false;
    expect(await createProject(desk.bridge(), files, { scope: fakeScope })).toBeNull();
    await expect(createProject(desk.bridge(), { "../x": "" }, { scope: fakeScope })).rejects.toThrow(/files maps paths inside the project/);
  });

  it("reopens a recent checkout by Rust's own path, and lists them", async () => {
    const desk = new FakeDesktop(project());
    expect(await recentCheckouts(desk.bridge())).toEqual(desk.recents);
    const h = await openRecentCheckout(desk.bridge(), "/home/someone/proj", { scope: fakeScope });
    expect(h.name).toBe("proj");
    await expect(openRecentCheckout(desk.bridge(), "/etc", { scope: fakeScope })).rejects.toMatchObject({ name: "NotRecentError" });
  });
});

describe("the external-change path, driven by files-changed (Review Focus 4)", () => {
  async function running() {
    const desk = new FakeDesktop(project());
    const core = lintCore();
    const h = host(desk);
    const state = createState(core);
    await state.open(h);
    const warn = vi.fn();
    const stop = await followChanges(h, state, warn);
    return { desk, host: h, state, core, stop, warn };
  }

  /** settled waits until the event's stats and the state's queue (checkDisk, reload) have run. */
  async function settled(state: ReturnType<typeof createState>) {
    await new Promise((resolve) => setTimeout(resolve, 0));
    await state.checkDisk();
  }

  const changed = (paths: string[], truncated = false) => ({ rootId: 0, paths, truncated });

  it("a file in scope changed on disk reloads it, lints again and says Reloaded", async () => {
    const { desk, state, core } = await running();
    const lints = core.lints.length;
    desk.put(TOKENS, '{"theirs": 1}\n');
    desk.emit(FILES_CHANGED, changed([TOKENS]));
    await settled(state);
    expect(state.notice.value).toBe(RELOADED_NOTICE);
    expect(state.files.value[TOKENS]).toBe('{"theirs": 1}\n');
    expect(core.lints.length).toBeGreaterThan(lints);
  });

  it("a new file in scope reloads the project, so it is read and linted", async () => {
    const { desk, state } = await running();
    desk.put("ds/b.tokens.json", "{}\n");
    desk.emit(FILES_CHANGED, changed(["ds/b.tokens.json"]));
    await settled(state);
    expect(state.files.value).toHaveProperty("ds/b.tokens.json");
    expect(state.notice.value).toBe(RELOADED_NOTICE);
  });

  it("a path that is gone again, or a folder, reloads nothing", async () => {
    const { desk, state } = await running();
    const reload = vi.spyOn(state, "reload");
    desk.emit(FILES_CHANGED, changed(["ds/.a.tokens.json.swp", "ds"]));
    await settled(state);
    expect(reload).not.toHaveBeenCalled();
    expect(state.notice.value).toBeNull();
  });

  it("the app's own write reloads nothing", async () => {
    const { desk, state } = await running();
    const outcome = await state.applyChanges({ [TOKENS]: '{"mine": 1}\n' });
    expect(outcome).toBe("saved");
    // Rust passes over the app's own write; a check now finds nothing new.
    desk.emit(FILES_CHANGED, changed([]));
    await settled(state);
    expect(state.notice.value).toBeNull();
    expect(state.files.value[TOKENS]).toBe('{"mine": 1}\n');
  });

  it("an explicit refresh runs the same check", async () => {
    const { desk, host: h, state } = await running();
    desk.put(TOKENS, '{"refreshed": 1}\n');
    await h.refresh();
    await settled(state);
    expect(state.notice.value).toBe(RELOADED_NOTICE);
    expect(desk.called("refresh")).toEqual([{ rootId: 0 }]);
  });

  it("more changes than the event could name reload the project", async () => {
    const { desk, state } = await running();
    const reload = vi.spyOn(state, "reload");
    desk.emit(FILES_CHANGED, changed([TOKENS], true));
    await settled(state);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it("ignores another root's event and a malformed one, and stops when told", async () => {
    const { desk, state, stop, warn } = await running();
    const check = vi.spyOn(state, "checkDisk");
    desk.emit(FILES_CHANGED, { rootId: 4, paths: [], truncated: false });
    desk.emit(FILES_CHANGED, { rootId: 0, paths: ["/etc/hosts"], truncated: false });
    desk.emit(FILES_CHANGED, { rootId: 0 });
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(check).not.toHaveBeenCalled();
    expect(warn).toHaveBeenCalledTimes(2);
    desk.emit(FILES_CHANGED, changed([]));
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(check).toHaveBeenCalledTimes(1);
    stop();
    expect(desk.listeners.get(FILES_CHANGED)).toEqual([]);
  });

  it("does nothing once another project is open", async () => {
    const { desk, state } = await running();
    await state.open(host(new FakeDesktop(project())));
    const check = vi.spyOn(state, "checkDisk");
    desk.emit(FILES_CHANGED, changed([TOKENS]));
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(check).not.toHaveBeenCalled();
  });
});

describe("the desktop app's File menu", () => {
  it("File → Close Project (menu-close) closes the project, as the project menu's Close Project does, until stopped", async () => {
    const desk = new FakeDesktop(project());
    let closed = 0;
    const stop = await onMenuClose(desk.bridge(), () => (closed += 1));
    expect(MENU_CLOSE).toBe("menu-close");
    desk.emit(MENU_CLOSE, null);
    expect(closed).toBe(1);
    stop();
    desk.emit(MENU_CLOSE, null);
    expect(closed).toBe(1);
  });
});

describe("the menu bar's File → Open entries and the page's own commands", () => {
  it("opens the dialog or a recent checkout for each menu-open, and warns of anything else", async () => {
    const desk = new FakeDesktop(project());
    const opened: string[] = [];
    const warn = vi.fn();
    await onMenuOpen(desk.bridge(), { folder: () => opened.push("dialog"), recent: (path) => opened.push(path) }, warn);
    desk.emit(MENU_OPEN, { kind: "folder" });
    desk.emit(MENU_OPEN, { kind: "recent", path: "/home/someone/proj" });
    desk.emit(MENU_OPEN, { kind: "recent" });
    expect(opened).toEqual(["dialog", "/home/someone/proj"]);
    expect(warn).toHaveBeenCalledOnce();
  });

  it("sends the commands with menu_commands, and runs the id each menu-command names", async () => {
    const desk = new FakeDesktop(project());
    const sent: unknown[] = [];
    const bridge = { ...desk.bridge(), invoke: (cmd: string, args?: Record<string, unknown>) => Promise.resolve(sent.push([cmd, args])) };
    const warn = vi.fn();
    const menu = desktopNativeMenu(bridge, warn);
    await menu.setCommands([{ id: "format", label: "Format Files", menu: "project" }]);
    expect(sent).toEqual([["menu_commands", { commands: [{ id: "format", label: "Format Files", menu: "project" }] }]]);
    const chosen: string[] = [];
    await menu.onCommand((id) => chosen.push(id));
    desk.emit(MENU_COMMAND, { id: "format" });
    desk.emit(MENU_COMMAND, { id: 7 });
    expect(chosen).toEqual(["format"]);
    expect(warn).toHaveBeenCalledOnce();
  });
});
