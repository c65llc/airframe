// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. Projects: one core session per
// airframe.yaml, and the nearest project above a file.

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { AirframeCore } from "@c65llc/airframe-core";

import { Projects } from "../../src/projects.ts";
import { Uri } from "vscode";
import { EventEmitter } from "node:events";
import { watch } from "node:fs";
import type { FSWatcher, WatchListener } from "node:fs";
vi.mock("node:fs",()=>({watch:vi.fn()}));

import { disk, findFilesCalls, findFilesDelays } from "./vscode-stub.ts";

const yaml = new TextEncoder().encode("version: 1\n");

/** fakeCore is a session that only records whether it was closed. */
function fakeCore(): AirframeCore & { closed: boolean } {
  const core = { closed: false, close: () => void (core.closed = true) };
  return core as unknown as AirframeCore & { closed: boolean };
}

let made: (AirframeCore & { closed: boolean })[];
let projects: Projects;
const configWatchers: {path:string;options:unknown;watcher:FSWatcher;dispose:ReturnType<typeof vi.fn>}[] = [];
afterEach(() => {projects.dispose(); vi.restoreAllMocks();});

beforeEach(async () => {
  configWatchers.length = 0;
  vi.mocked(watch).mockImplementation((...args: unknown[]) => {
    const [path,options,listener] = args;
    const emitter=new EventEmitter();
    const dispose=vi.fn(()=>{emitter.removeAllListeners();});
    const watcher=Object.assign(emitter,{close:dispose,ref:()=>watcher,unref:()=>watcher}) as FSWatcher;
    if (typeof listener !== "function") throw new Error("A config watcher needs its native callback");
    emitter.on("change",listener as WatchListener<string>);
    configWatchers.push({path:String(path),options,watcher,dispose});
    return watcher;
  });
  disk.clear();
  findFilesCalls.length = 0;
  findFilesDelays.length = 0;
  for (const p of ["/w/a/airframe.yaml", "/w/a/sub/inner/airframe.yaml", "/w/b/node_modules/pkg/airframe.yaml", "/x/airframe.yaml"]) {
    disk.set(p, yaml);
  }
  made = [];
  projects = new Projects(() => {
    const core = fakeCore();
    made.push(core);
    return core;
  });
  await projects.refresh();
});

const root = (uri: string) => projects.projectFor(Uri.file(uri))?.root.path;

describe("Projects", () => {
  it("finds each airframe.yaml outside node_modules, each with its own core", () => {
    expect(findFilesCalls).toEqual([["**/airframe.yaml", "**/node_modules/**"]]);
    expect(projects.all().map((p) => p.root.path)).toEqual(["/w/a", "/w/a/sub/inner", "/x"]);
    expect(new Set(projects.all().map((p) => p.core)).size).toBe(3);
    expect(made).toHaveLength(3);
  });

  it("gives a file the nearest project above it", () => {
    expect(root("/w/a/web/src/app.css")).toBe("/w/a");
    expect(root("/w/a/airframe.yaml")).toBe("/w/a");
    expect(root("/w/a/sub/inner/web/src/app.css")).toBe("/w/a/sub/inner");
    expect(root("/w/a/sub/other.md")).toBe("/w/a");
    expect(root("/x/y/z.ts")).toBe("/x");
  });

  it("gives a file under no project nothing, even one whose path starts like a project's", () => {
    expect(root("/w/ab/airframe.yaml")).toBeUndefined();
    expect(root("/w/b/notes.md")).toBeUndefined();
    expect(root("/w/b/node_modules/pkg/web/x.css")).toBeUndefined();
    expect(root("/w/a")).toBeUndefined(); // the folder itself is not inside it
  });

  it("matches a Windows drive letter in either case", async () => {
    // VS Code's workspace folders say /c:/…, while a Uri made from a path
    // a user or tool wrote (C:\…) keeps /C:/…; Windows paths are one file.
    disk.set("/c:/w/d/airframe.yaml", yaml);
    await projects.refresh();
    expect(root("/C:/w/d/web/src/app.css")).toBe("/c:/w/d");
    expect(root("/c:/w/d/web/src/app.css")).toBe("/c:/w/d");
    const uri = Uri.file("/C:/w/d/web/src/app.css");
    const p = projects.projectFor(uri);
    expect(p && projects.relativePath(p, uri)).toBe("web/src/app.css");
  });

  it("gives each file its path relative to its project", () => {
    const uri = Uri.file("/w/a/sub/inner/web/src/app.css");
    const p = projects.projectFor(uri);
    expect(p && projects.relativePath(p, uri)).toBe("web/src/app.css");
  });

  it("refresh keeps the sessions of projects still there and closes the rest", async () => {
    let fired = 0;
    projects.onDidChange(() => fired++);
    await projects.refresh();
    expect(fired).toBe(0);
    expect(made).toHaveLength(3);

    disk.delete("/w/a/sub/inner/airframe.yaml");
    disk.set("/w/c/airframe.yaml", yaml);
    await projects.refresh();
    expect(fired).toBe(1);
    expect(projects.all().map((p) => p.root.path)).toEqual(["/w/a", "/w/c", "/x"]);
    expect(made.map((c) => c.closed)).toEqual([false, true, false, false]);
    expect(root("/w/a/sub/inner/docs/x.md")).toBe("/w/a");

    projects.dispose();
    expect(made.every((c) => c.closed)).toBe(true);
  });

  it("lists every project above a file, nearest first", () => {
    const roots = (uri: string) => projects.projectsFor(Uri.file(uri)).map((p) => p.root.path);
    expect(roots("/w/a/sub/inner/docs/x.md")).toEqual(["/w/a/sub/inner", "/w/a"]);
    expect(roots("/w/a/docs/x.md")).toEqual(["/w/a"]);
    expect(roots("/w/b/x.md")).toEqual([]);
  });

  it("a refresh in flight at dispose starts no session", async () => {
    disk.set("/w/d/airframe.yaml", yaml);
    findFilesDelays.push(20);
    const pending = projects.refresh();
    projects.dispose();
    await pending;
    expect(made).toHaveLength(3);
    expect(projects.all()).toEqual([]);
  });

  it("refreshes run in turn, so a slow, older listing never lands after a newer one", async () => {
    disk.set("/w/d/airframe.yaml", yaml);
    findFilesDelays.push(30, 0);
    const older = projects.refresh(); // lists /w/d, but answers late
    disk.delete("/w/d/airframe.yaml");
    const newer = projects.refresh(); // would answer first, without /w/d
    await Promise.all([older, newer]);
    expect(projects.all().map((p) => p.root.path)).toEqual(["/w/a", "/w/a/sub/inner", "/x"]);
  });
});


it("owns one simple config watcher per session and reuses it across refreshes", async () => {
  expect(configWatchers).toHaveLength(3);
  expect(configWatchers.map(watcher=>watcher.path)).toEqual(["/w/a","/w/a/sub/inner","/x"]);
  expect(configWatchers.every(watcher=>JSON.stringify(watcher.options)===JSON.stringify({encoding:"utf8",persistent:false}))).toBe(true);
  await projects.refresh(); expect(configWatchers).toHaveLength(3);
});
it("drops a deleted config through its focused watcher while broad events are silent", async () => {
  const watcher=configWatchers[1]; expect(watcher).toBeDefined();
  disk.delete("/w/a/sub/inner/airframe.yaml");
  const removed=new Promise<void>(resolve=>{projects.onDidChange(()=>resolve());});
  watcher?.watcher.emit("change","rename","airframe.yaml");
  await removed;
  expect(root("/w/a/sub/inner/docs/x.md")).toBe("/w/a");
  expect(made[1]?.closed).toBe(true); expect(watcher?.dispose).toHaveBeenCalledOnce();
  projects.dispose();
  expect(configWatchers.every(item=>item.dispose.mock.calls.length===1)).toBe(true);
  const count=made.length; watcher?.watcher.emit("change","rename","airframe.yaml");
  await projects.refresh(); expect(made).toHaveLength(count);
});

it("isolates monitoring failure while retaining the original cause", async () => {
  const cause=new Error("SDK watcher unavailable"); const log=vi.spyOn(console,"error").mockImplementation(()=>undefined);
  vi.mocked(watch).mockImplementationOnce(()=>{throw cause;});
  disk.set("/w/new/airframe.yaml",yaml); await projects.refresh();
  expect(root("/w/new/file.ts")).toBe("/w/new");
  expect(log).toHaveBeenCalledWith("Airframe could not monitor a project config; reload the workspace to retry.",{operation:"watch-project-config",cause});
});

it("ignores unrelated changes and rescans when a rename has no filename", () => {
  const refresh=vi.spyOn(projects,"refresh").mockResolvedValue(undefined);
  const watcher=configWatchers[0]?.watcher;
  watcher?.emit("change","change","airframe.yaml"); watcher?.emit("change","rename","notes.txt");
  expect(refresh).not.toHaveBeenCalled();
  watcher?.emit("change","rename",null); expect(refresh).toHaveBeenCalledOnce();
});
it("reports a failed asynchronous refresh without throwing from a filesystem event", async () => {
  const cause=new Error("Project listing unavailable"); const log=vi.spyOn(console,"error").mockImplementation(()=>undefined);
  vi.spyOn(projects,"refresh").mockRejectedValueOnce(cause);
  configWatchers[0]?.watcher.emit("change","rename","airframe.yaml");
  await vi.waitFor(()=>expect(log).toHaveBeenCalledWith("Airframe could not refresh a deleted project; reload the workspace to retry.",{operation:"refresh-deleted-project",cause}));
});

it("a fresh panel read clears the old model and a later old failure cannot drop the fresh cache", async () => {
  const project = projects.all()[0];
  if (!project) throw new Error("Missing fixture project");
  let failOld: (reason: Error) => void = () => undefined;
  const old = new Promise<import("@c65llc/airframe-core").Files>((_resolve, reject) => { failOld = reject; });
  const current = { "airframe.yaml": "version: 1\n" };
  const read = vi.spyOn(project.host, "readAll").mockReturnValueOnce(old).mockResolvedValueOnce(current);
  const previous = projects.files(project);
  project.modelCache = Promise.resolve({ files: {}, grid: { main: null, extra: [], contexts: [], index: new Map() }, tokens: new Map(), components: new Map() });
  expect(await projects.files(project, true)).toEqual(current);
  expect(project.modelCache).toBeUndefined();
  const failure = new Error("Old workspace read failed");
  failOld(failure);
  await expect(previous).rejects.toBe(failure);
  expect(await projects.files(project)).toEqual(current);
  expect(read).toHaveBeenCalledTimes(2);
});
