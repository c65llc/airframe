// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Starboard's state tests. Airframe's edits are core's
// tokenSet and componentSet, which a later view wires up; here an edit is
// the stand-in fakeEdit, through applyEdit, so the save queue, the
// changed-on-disk check and the failure paths are tested as Starboard's are.

import type { Files, LintReport } from "@c65llc/airframe-core";
import { describe, expect, it } from "vitest";

import type { Host } from "../../src/host/host.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
import { CHANGED_NOTICE, createState, needsRetry, RELOADED_NOTICE } from "../../src/state.ts";
import type { AppState, StateCore } from "../../src/state.ts";

const project: Files = {
  "airframe.yaml": "version: 1\n",
  "docs/flows/screens.yaml": "screens: {}\n",
  "docs/flows/flows/a.md": "# A\n",
};

// fakeCore stands in for the worker: lint reports one warning per file.
function fakeCore(log: string[] = []): StateCore {
  return {
    lint(files: Files): Promise<LintReport> {
      log.push("lint");
      const warn = (file: string) => ({ rule: "x", severity: "warn" as const, file, path: "", message: "m" });
      return Promise.resolve({ version: 1, errors: [], warnings: Object.keys(files).map(warn) });
    },
  };
}

/** An op of fakeEdit: set writes value to key; append appends it to what files holds at key (so a lost update shows). */
interface EditOp {
  op: "set" | "append";
  key: string;
  value: string;
}

/** edit saves the changes ops make, through applyEdit, as a core edit would; log records each edit. */
function edit(state: AppState, ops: EditOp[], log?: string[]) {
  return state.applyEdit((files) => {
    log?.push("edit");
    const changed: Record<string, string> = {};
    for (const op of ops) changed[op.key] = op.op === "append" ? (changed[op.key] ?? files[op.key] ?? "") + op.value : op.value;
    return Promise.resolve(changed);
  });
}

/** spy wraps a host and logs stat and write calls in order. */
function spy(host: Host, log: string[]): Host {
  return {
    kind: host.kind,
    name: host.name,
    canWrite: host.canWrite,
    readAll: () => {
      log.push("readAll");
      return host.readAll();
    },
    stat: (path) => {
      log.push(`stat ${path}`);
      return host.stat(path);
    },
    write: (changes) => {
      log.push(`write ${Object.keys(changes).join(",")}`);
      return host.write(changes);
    },
  };
}

const setOp = (path: string, value: string): EditOp => ({ op: "set", key: path, value });
const appendOp = (path: string, value: string): EditOp => ({ op: "append", key: path, value });

/** gated wraps a host so each write waits for release(); writes counts them. */
function gated(host: Host) {
  let open: () => void = () => undefined;
  let gate = Promise.resolve();
  const state = { writes: 0, afterWrite: (): void => undefined };
  const close = () => {
    gate = new Promise<void>((resolve) => (open = resolve));
  };
  const wrapped: Host = {
    kind: host.kind,
    name: host.name,
    canWrite: host.canWrite,
    readAll: () => host.readAll(),
    stat: (path) => host.stat(path),
    write: async (changes) => {
      state.writes++;
      await gate;
      await host.write(changes);
      state.afterWrite();
    },
  };
  return { host: wrapped, close, release: () => open(), state };
}

/** settle lets every queued microtask and timer-free promise run. */
const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

describe("open", () => {
  it("reads the host and lints what it read", async () => {
    const state = createState(fakeCore());
    await state.open(createMemoryHost(project, { name: "travel-app" }));
    expect(state.host.value?.name).toBe("travel-app");
    expect(state.files.value).toEqual(project);
    expect(state.lint.value?.warnings.length).toBe(3);
    expect(state.notice.value).toBeNull();
  });

  it("keeps the newer project when an older open finishes last", async () => {
    let release: () => void = () => undefined;
    const gate = new Promise<void>((resolve) => (release = resolve));
    const slow = createMemoryHost(project, { name: "slow" });
    const slowHost: Host = {
      kind: "memory",
      name: "slow",
      canWrite: true,
      readAll: async () => {
        await gate;
        return slow.readAll();
      },
      stat: (path) => slow.stat(path),
      write: (changes) => slow.write(changes),
    };
    const state = createState(fakeCore());
    const first = state.open(slowHost);
    await state.open(createMemoryHost({ "airframe.yaml": "version: 1\n" }, { name: "fast" }));
    release();
    await first;
    expect(state.host.value?.name).toBe("fast");
    expect(Object.keys(state.files.value)).toEqual(["airframe.yaml"]);
  });
});

describe("applyEdit", () => {
  it("edits, sets files, stats each file, then writes", async () => {
    const log: string[] = [];
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore(log));
    await state.open(spy(host, log));
    log.length = 0;

    const result = await edit(state, [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n")], log);
    expect(result).toBe("saved");
    const firstWrite = log.findIndex((l) => l.startsWith("write"));
    expect(log.slice(0, firstWrite + 1)).toEqual(["edit", "stat docs/flows/screens.yaml", "write docs/flows/screens.yaml"]);
    expect(state.files.value["docs/flows/screens.yaml"]).toBe("screens: {a: 1}\n");
    expect((await host.readAll())["docs/flows/screens.yaml"]).toBe("screens: {a: 1}\n");
    expect(state.dirty.value.size).toBe(0);
  });

  it("reloads instead of writing when a file changed on disk since it was read", async () => {
    const log: string[] = [];
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore(log));
    await state.open(spy(host, log));
    host.put("docs/flows/screens.yaml", "screens: {fromAgent: 1}\n"); // an agent or editor wrote it
    log.length = 0;

    const result = await edit(state, [setOp("docs/flows/screens.yaml", "screens: {mine: 1}\n")]);
    expect(result).toBe("reloaded");
    expect(log.some((l) => l.startsWith("write"))).toBe(false);
    expect(state.files.value["docs/flows/screens.yaml"]).toBe("screens: {fromAgent: 1}\n");
    expect(state.notice.value).toBe(RELOADED_NOTICE);
    expect(RELOADED_NOTICE).toBe("Reloaded: changed on disk");
    expect((await host.readAll())["docs/flows/screens.yaml"]).toBe("screens: {fromAgent: 1}\n");

    // After the reload, the next edit is based on the new contents and saves.
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "screens: {both: 1}\n")])).toBe("saved");
    expect((await host.readAll())["docs/flows/screens.yaml"]).toBe("screens: {both: 1}\n");
  });

  it("treats a file deleted on disk as changed", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    host.remove("docs/flows/flows/a.md");
    expect(await edit(state, [setOp("docs/flows/flows/a.md", "# A2\n")])).toBe("reloaded");
    expect(state.files.value).not.toHaveProperty("docs/flows/flows/a.md");
  });

  it("writes a new file that is still absent on disk", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    expect(await edit(state, [setOp("docs/flows/flows/b.md", "# B\n")])).toBe("saved");
    expect((await host.readAll())["docs/flows/flows/b.md"]).toBe("# B\n");
  });

  it("on a view-only host, keeps the change pending and dirty", async () => {
    const host = createMemoryHost(project, { name: "p", canWrite: false });
    const state = createState(fakeCore());
    await state.open(host);
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "x\n")])).toBe("pending");
    expect([...state.dirty.value]).toEqual(["docs/flows/screens.yaml"]);
    expect(state.files.value["docs/flows/screens.yaml"]).toBe("x\n");
  });

  it("checkDisk reloads when anything read has changed, and says so", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    expect(await state.checkDisk()).toBe(false);
    host.put("docs/flows/flows/a.md", "# Changed\n");
    expect(await state.checkDisk()).toBe(true);
    expect(state.files.value["docs/flows/flows/a.md"]).toBe("# Changed\n");
    expect(state.notice.value).toBe(RELOADED_NOTICE);
  });

  it("a reload on a host with its own reloadedNotice shows that notice", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const host: Host = Object.assign(mem, { reloadedNotice: "Reloaded: the editor's files changed" });
    const state = createState(fakeCore());
    await state.open(host);
    mem.put("docs/flows/flows/a.md", "# Changed\n");
    expect(await state.checkDisk()).toBe(true);
    expect(state.notice.value).toBe("Reloaded: the editor's files changed");
  });

  it("reads counts each fresh read of the host (open, reload), not saves", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    expect(state.reads.value).toBe(0);
    await state.open(host);
    expect(state.reads.value).toBe(1);
    expect(await edit(state, [setOp("docs/flows/flows/a.md", "# B\n")])).toBe("saved");
    expect(state.reads.value).toBe(1);
    host.put("docs/flows/flows/a.md", "# C\n");
    await state.checkDisk();
    expect(state.reads.value).toBe(2);
  });
});

describe("serialised saves", () => {
  it("two edits on one path and a focus check right after a write: no reload, both saved", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const g = gated(mem);
    const state = createState(fakeCore());
    await state.open(g.host);
    // Window focus arrives the moment the first write lands, before the
    // app has re-stamped the file.
    let focus: Promise<boolean> | undefined;
    g.state.afterWrite = () => {
      focus ??= state.checkDisk();
    };
    g.close();
    const first = edit(state, [appendOp("docs/flows/flows/a.md", "one\n")]);
    const second = edit(state, [appendOp("docs/flows/flows/a.md", "two\n")]);
    await settle();
    g.release();
    expect(await first).toBe("saved");
    expect(await second).toBe("saved");
    expect(await focus).toBe(false);
    expect(state.notice.value).toBeNull();
    expect((await mem.readAll())["docs/flows/flows/a.md"]).toBe("# A\none\ntwo\n");
    expect(state.files.value["docs/flows/flows/a.md"]).toBe("# A\none\ntwo\n");
    expect(state.dirty.value.size).toBe(0);
  });

  it("an edit that finishes after another project opened leaves the new project alone", async () => {
    const one = gated(createMemoryHost(project, { name: "one" }));
    const two = createMemoryHost({ "airframe.yaml": "version: 1\n", "docs/flows/flows/a.md": "# Two\n" }, { name: "two" });
    const state = createState(fakeCore());
    await state.open(one.host);
    one.close();
    const late = edit(state, [setOp("docs/flows/flows/a.md", "# One edited\n")]);
    await settle();
    await state.open(two);
    one.release();
    expect(await late).toBe("discarded");
    expect(state.host.value?.name).toBe("two");
    expect(state.files.value["docs/flows/flows/a.md"]).toBe("# Two\n");
    expect(state.dirty.value.size).toBe(0);
    // two's stamps are its own: an edit there saves rather than reloading.
    expect(await edit(state, [setOp("docs/flows/flows/a.md", "# Two edited\n")])).toBe("saved");
    expect((await two.readAll())["docs/flows/flows/a.md"]).toBe("# Two edited\n");
  });
});

describe("a write that fails", () => {
  it("keeps the edit unsaved and dirty, says so, and saves it on retry", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    let failing = true;
    const host: Host = {
      kind: "memory",
      name: "p",
      canWrite: true,
      readAll: () => mem.readAll(),
      stat: (path) => mem.stat(path),
      write: (changes) => (failing ? Promise.reject(new Error("The folder is no longer allowed.")) : mem.write(changes)),
    };
    const state = createState(fakeCore());
    await state.open(host);
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n")])).toBe("failed");
    expect(state.notice.value).toMatch(/^Not saved: The folder is no longer allowed\./);
    expect(state.files.value["docs/flows/screens.yaml"]).toBe("screens: {a: 1}\n");
    expect([...state.dirty.value]).toEqual(["docs/flows/screens.yaml"]);
    expect((await mem.readAll())["docs/flows/screens.yaml"]).toBe("screens: {}\n");

    failing = false;
    expect(await state.retrySave()).toBe("saved");
    expect((await mem.readAll())["docs/flows/screens.yaml"]).toBe("screens: {a: 1}\n");
    expect(state.dirty.value.size).toBe(0);
    expect(state.notice.value).toBeNull();
  });

  it("the next edit carries the unsaved change with it", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    let failing = true;
    const host: Host = {
      kind: "memory",
      name: "p",
      canWrite: true,
      readAll: () => mem.readAll(),
      stat: (path) => mem.stat(path),
      write: (changes) => (failing ? Promise.reject(new Error("denied")) : mem.write(changes)),
    };
    const state = createState(fakeCore());
    await state.open(host);
    await edit(state, [setOp("docs/flows/screens.yaml", "s1\n")]);
    failing = false;
    expect(await edit(state, [setOp("docs/flows/flows/a.md", "# A2\n")])).toBe("saved");
    const disk = await mem.readAll();
    expect(disk["docs/flows/screens.yaml"]).toBe("s1\n");
    expect(disk["docs/flows/flows/a.md"]).toBe("# A2\n");
    expect(state.dirty.value.size).toBe(0);
  });
});

/** slowRead wraps a host so its readAll waits for release(). */
function slowRead(host: Host) {
  let release: () => void = () => undefined;
  const gate = new Promise<void>((resolve) => (release = resolve));
  const wrapped: Host = { ...host, kind: host.kind, name: host.name, canWrite: host.canWrite,
    readAll: async () => {
      await gate;
      return host.readAll();
    },
    stat: (path) => host.stat(path),
    write: (changes) => host.write(changes),
  };
  return { host: wrapped, release };
}

describe("open while a check or reload is queued", () => {
  it("a focus check queued behind a save does not reload the old project over a new open", async () => {
    const one = createMemoryHost(project, { name: "one" });
    const two = slowRead(createMemoryHost({ ...project, "docs/flows/flows/a.md": "# Two\n" }, { name: "two" }));
    const g = gated(one);
    const state = createState(fakeCore());
    await state.open(g.host);
    g.close();
    const saving = edit(state, [setOp("docs/flows/flows/a.md", "# A1\n")]);
    await settle();
    one.put("docs/flows/screens.yaml", "screens: {outside: 1}\n"); // the check would reload one
    const check = state.checkDisk();
    const opening = state.open(two.host);
    g.release();
    await settle(); // the save and the check run while two is still being read
    two.release();
    await Promise.all([saving, check, opening]);
    await settle();
    expect(state.host.value?.name).toBe("two");
    expect(state.files.value["docs/flows/flows/a.md"]).toBe("# Two\n");
    expect(state.notice.value).toBeNull();
  });

  it("a reload queued behind a save does not replace a newer open", async () => {
    const one = createMemoryHost(project, { name: "one" });
    const two = createMemoryHost({ ...project, "docs/flows/flows/a.md": "# Two\n" }, { name: "two" });
    const g = gated(one);
    const state = createState(fakeCore());
    await state.open(g.host);
    g.close();
    const saving = edit(state, [setOp("docs/flows/flows/a.md", "# A1\n")]);
    await settle();
    const reloading = state.reload();
    const opening = state.open(two);
    g.release();
    await Promise.all([saving, reloading, opening]);
    await settle();
    expect(state.host.value?.name).toBe("two");
    expect(state.files.value["docs/flows/flows/a.md"]).toBe("# Two\n");
    expect(state.notice.value).toBeNull();
  });
});

describe("close", () => {
  it("forgets the project", async () => {
    const state = createState(fakeCore());
    await state.open(createMemoryHost(project, { name: "p" }));
    state.close();
    expect(state.host.value).toBeNull();
    expect(state.files.value).toEqual({});
    expect(state.lint.value).toBeNull();
  });
});

describe("applyChanges", () => {
  it("writes the texts given, and relints", async () => {
    const log: string[] = [];
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore(log));
    await state.open(host);
    log.length = 0;
    const result = await state.applyChanges({ "docs/flows/screens.yaml": "screens: [\n" });
    expect(result).toBe("saved");
    expect(log).toContain("lint");
    expect((await host.readAll())["docs/flows/screens.yaml"]).toBe("screens: [\n");
    expect(state.files.value["docs/flows/screens.yaml"]).toBe("screens: [\n");
    expect(state.dirty.value.size).toBe(0);
  });

  it("reloads instead of writing when the file changed on disk", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    host.put("docs/flows/screens.yaml", "screens: {outside: 1}\n");
    expect(await state.applyChanges({ "docs/flows/screens.yaml": "mine\n" })).toBe("reloaded");
    expect((await host.readAll())["docs/flows/screens.yaml"]).toBe("screens: {outside: 1}\n");
  });
});

/** flaky wraps a memory host whose stat and write fail while the flags say so. */
function flaky(mem: ReturnType<typeof createMemoryHost>) {
  const flags = { statFails: false, writeFailsAfter: -1 };
  const host: Host = {
    kind: "memory",
    name: mem.name,
    canWrite: true,
    readAll: () => mem.readAll(),
    stat: (path) =>
      flags.statFails ? Promise.reject(new DOMException("The request is not allowed.", "NotAllowedError")) : mem.stat(path),
    write: async (changes) => {
      if (flags.writeFailsAfter < 0) return mem.write(changes);
      // Writes file by file, as the fsaccess host does, failing part way.
      let n = 0;
      for (const [path, text] of Object.entries(changes)) {
        if (n++ === flags.writeFailsAfter) throw new Error("The disk is full.");
        await mem.write({ [path]: text });
      }
    },
  };
  return { host, flags };
}

describe("a save that fails before or after the write", () => {
  it("a stat that throws before the write keeps the edit unsaved, says so, and saves it on retry", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const state = createState(fakeCore());
    await state.open(host);
    flags.statFails = true;
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n")])).toBe("failed");
    expect(state.notice.value).toMatch(/^Not saved: The request is not allowed\./);
    expect([...state.dirty.value]).toEqual(["docs/flows/screens.yaml"]);

    flags.statFails = false;
    // A later edit to another file carries the kept one with it.
    expect(await edit(state, [setOp("docs/flows/flows/a.md", "# A2\n")])).toBe("saved");
    const disk = await mem.readAll();
    expect(disk["docs/flows/screens.yaml"]).toBe("screens: {a: 1}\n");
    expect(disk["docs/flows/flows/a.md"]).toBe("# A2\n");
    expect(state.dirty.value.size).toBe(0);
    expect(state.notice.value).toBeNull();
  });

  it("a stat that throws after the write lands in the failed path, and retry saves without a reload", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const state = createState(fakeCore());
    await state.open(host);
    const write = host.write;
    host.write = async (changes) => {
      await write(changes);
      flags.statFails = true; // access is revoked right after the write
    };
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n")])).toBe("failed");
    // The write landed: the notice says so, not "Not saved", and still offers Save again.
    expect(state.notice.value).toMatch(/^Saved, not confirmed: The request is not allowed\./);
    expect(needsRetry(state.notice.value)).toBe(true);
    host.write = write;
    flags.statFails = false;
    expect(await state.retrySave()).toBe("saved");
    expect(state.notice.value).toBeNull();
    expect((await mem.readAll())["docs/flows/screens.yaml"]).toBe("screens: {a: 1}\n");
  });

  it("after a failed post-write stat, an outside edit before the retry is reloaded, not overwritten", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const state = createState(fakeCore());
    await state.open(host);
    const write = host.write;
    host.write = async (changes) => {
      await write(changes);
      flags.statFails = true;
    };
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n")])).toBe("failed");
    host.write = write;
    flags.statFails = false;
    mem.put("docs/flows/screens.yaml", "screens: {outside: 1}\n"); // minutes later, before the reconnect
    expect(await state.retrySave()).toBe("reloaded");
    expect(state.notice.value).toBe(RELOADED_NOTICE);
    expect((await mem.readAll())["docs/flows/screens.yaml"]).toBe("screens: {outside: 1}\n");
    expect(state.files.value["docs/flows/screens.yaml"]).toBe("screens: {outside: 1}\n");
  });

  it("after a failed post-write stat, the focus check also sees an outside edit", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const state = createState(fakeCore());
    await state.open(host);
    const write = host.write;
    host.write = async (changes) => {
      await write(changes);
      flags.statFails = true;
    };
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n")])).toBe("failed");
    host.write = write;
    flags.statFails = false;
    expect(await state.checkDisk()).toBe(false); // the app's own write, read back: not a change
    mem.put("docs/flows/screens.yaml", "screens: {outside: 1}\n");
    expect(await state.checkDisk()).toBe(true);
    expect(state.files.value["docs/flows/screens.yaml"]).toBe("screens: {outside: 1}\n");
  });

  it("a write that fails part way leaves what landed unverified, so retry reads it back and writes the rest", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const state = createState(fakeCore());
    await state.open(host);
    flags.writeFailsAfter = 1; // screens.yaml lands, a.md does not
    const two = [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n"), setOp("docs/flows/flows/a.md", "# A2\n")];
    expect(await edit(state, two)).toBe("failed");
    expect((await mem.readAll())["docs/flows/screens.yaml"]).toBe("screens: {a: 1}\n");
    expect((await mem.readAll())["docs/flows/flows/a.md"]).toBe("# A\n");

    flags.writeFailsAfter = -1;
    expect(await state.retrySave()).toBe("saved");
    expect(state.notice.value).toBeNull();
    expect((await mem.readAll())["docs/flows/flows/a.md"]).toBe("# A2\n");
  });

  it("a write that fails part way, then an outside edit to a file that landed: retry reloads", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const state = createState(fakeCore());
    await state.open(host);
    flags.writeFailsAfter = 1; // screens.yaml lands, a.md does not
    const two = [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n"), setOp("docs/flows/flows/a.md", "# A2\n")];
    expect(await edit(state, two)).toBe("failed");
    expect(state.notice.value).toMatch(/^Not saved: The disk is full\./);
    flags.writeFailsAfter = -1;
    mem.put("docs/flows/screens.yaml", "screens: {outside: 1}\n");
    expect(await state.retrySave()).toBe("reloaded");
    expect((await mem.readAll())["docs/flows/screens.yaml"]).toBe("screens: {outside: 1}\n");
    expect((await mem.readAll())["docs/flows/flows/a.md"]).toBe("# A\n");
  });

  it("reads back only the unverified file, when the host can read one file", async () => {
    const log: string[] = [];
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const watched = spy(host, log);
    watched.read = (path) => {
      log.push(`read ${path}`);
      return mem.read(path);
    };
    const state = createState(fakeCore());
    await state.open(watched);
    const write = host.write;
    host.write = async (changes) => {
      await write(changes);
      flags.statFails = true;
    };
    expect(await edit(state, [setOp("docs/flows/screens.yaml", "screens: {a: 1}\n")])).toBe("failed");
    host.write = write;
    flags.statFails = false;
    log.length = 0;
    expect(await state.retrySave()).toBe("saved");
    expect(log).toContain("read docs/flows/screens.yaml");
    expect(log).not.toContain("readAll");
  });

  it("checkDisk never rejects: a stat that throws becomes a notice", async () => {
    const mem = createMemoryHost(project, { name: "p" });
    const { host, flags } = flaky(mem);
    const state = createState(fakeCore());
    await state.open(host);
    flags.statFails = true;
    expect(await state.checkDisk()).toBe(false);
    expect(state.notice.value).toMatch(/^Could not check the files on disk: The request is not allowed\./);
  });
});

describe("empty files", () => {
  it("an empty file filled on disk by someone else is reloaded, not overwritten", async () => {
    const mem = createMemoryHost({ ...project, "docs/flows/flows/empty.md": "" }, { name: "p" });
    const state = createState(fakeCore());
    await state.open(mem);
    mem.put("docs/flows/flows/empty.md", "# Someone else's\n");
    expect(await edit(state, [setOp("docs/flows/flows/empty.md", "# Mine\n")])).toBe("reloaded");
    expect((await mem.readAll())["docs/flows/flows/empty.md"]).toBe("# Someone else's\n");
  });

  it("files a host lists by name only are not stamped", async () => {
    const log: string[] = [];
    const mem = createMemoryHost({ ...project, "app/HomeView.swift": "" }, { name: "p" });
    const host = spy(mem, log);
    host.listedOnly = () => new Set(["app/HomeView.swift"]);
    const state = createState(fakeCore());
    await state.open(host);
    expect(log).not.toContain("stat app/HomeView.swift");
    expect(log).toContain("stat docs/flows/screens.yaml");
  });
});

// Review Focus 4: a save that races an outside edit of the record it edits
// is refused, not written over it, and not silently reloaded either: the
// form the user filled is of the old record, so they reload and edit again.
describe("applyRecordEdit", () => {
  const source = "docs/flows/screens.yaml";

  it("applies a held record after a queued same-project reload of unchanged source", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    const base = { [source]: state.files.value[source] ?? null };
    const reload = state.reload();
    const applied = state.applyRecordEdit(base, () => Promise.resolve({ [source]: "screens: {mine: 1}\n" }));
    await reload;
    expect(await applied).toBe("saved");
    expect((await host.readAll())[source]).toBe("screens: {mine: 1}\n");
  });

  it("refuses a held record after a queued reload of changed source", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    const base = { [source]: state.files.value[source] ?? null };
    host.put(source, "screens: {new: 1}\n");
    const reload = state.reload();
    const applied = state.applyRecordEdit(base, () => Promise.resolve({ [source]: "screens: {mine: 1}\n" }));
    await reload;
    expect(await applied).toBe("refused");
    expect((await host.readAll())[source]).toBe("screens: {new: 1}\n");
    expect(state.notice.value).toBe(CHANGED_NOTICE);
  });

  it("discards a held record when the same host was reopened before its queued Apply", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    const base = { [source]: state.files.value[source] ?? null };
    const reload = state.reload();
    const applied = state.applyRecordEdit(base, () => Promise.resolve({ [source]: "screens: {mine: 1}\n" }));
    await state.open(host);
    await reload;
    expect(await applied).toBe("discarded");
    expect((await host.readAll())[source]).toBe(project[source]);
  });

  it("TestSaveRefusesChangedSource: refuses when the record's source changed on disk since the edit read it", async () => {
    const log: string[] = [];
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore(log));
    await state.open(spy(host, log));
    const base = { [source]: state.files.value[source] ?? null };
    host.put(source, "screens: {fromAgent: 1}\n"); // an agent or editor wrote it
    log.length = 0;

    const result = await state.applyRecordEdit(base, () => Promise.resolve({ [source]: "screens: {mine: 1}\n" }));
    expect(result).toBe("refused");
    expect(log.some((l) => l.startsWith("write"))).toBe(false);
    expect((await host.readAll())[source]).toBe("screens: {fromAgent: 1}\n");
    // Nothing applied: the files are still as read, and the user is told to reload.
    expect(state.files.value[source]).toBe(project[source]);
    expect(state.dirty.value.size).toBe(0);
    expect(state.notice.value).toBe(CHANGED_NOTICE);
    expect(CHANGED_NOTICE).toMatch(/changed on disk; reload/);
    expect(needsRetry(state.notice.value)).toBe(false);
  });

  it("refuses when the app read the source again since the edit was made from it", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    const base = { [source]: "screens: {stale: 1}\n" };
    expect(await state.applyRecordEdit(base, () => Promise.resolve({ [source]: "x\n" }))).toBe("refused");
    expect((await host.readAll())[source]).toBe(project[source]);
  });

  it("saves when the source is as the edit read it, and a new file that is still absent", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    const base = { [source]: state.files.value[source] ?? null, "docs/new.yaml": null };
    const result = await state.applyRecordEdit(base, () =>
      Promise.resolve({ [source]: "screens: {mine: 1}\n", "docs/new.yaml": "a: 1\n" }),
    );
    expect(result).toBe("saved");
    expect((await host.readAll())[source]).toBe("screens: {mine: 1}\n");
    expect((await host.readAll())["docs/new.yaml"]).toBe("a: 1\n");
  });

  it("checks against the whole project when the host cannot read one file", async () => {
    const inner = createMemoryHost(project, { name: "p" });
    const host: Host = { kind: "memory", name: "p", canWrite: true, readAll: () => inner.readAll(), stat: (p) => inner.stat(p), write: (c) => inner.write(c) };
    const state = createState(fakeCore());
    await state.open(host);
    const base = { [source]: state.files.value[source] ?? null };
    inner.put(source, "screens: {fromAgent: 1}\n");
    expect(await state.applyRecordEdit(base, () => Promise.resolve({ [source]: "x\n" }))).toBe("refused");
  });
});

describe("applyTidy (the Project menu's Format Files and Build Outputs)", () => {
  it("writes only the files make changes, as one save, and says how many", async () => {
    const log: string[] = [];
    const host = spy(createMemoryHost(project, { name: "p" }), log);
    const state = createState(fakeCore());
    await state.open(host);
    log.length = 0;
    const make = () => Promise.resolve({ "airframe.yaml": "version: 1\n", "docs/flows/flows/a.md": "# A\n\nformatted\n" });
    expect(await state.applyTidy("formatted", make)).toBe("saved");
    expect(log.filter((l) => l.startsWith("write"))).toEqual(["write docs/flows/flows/a.md"]);
    expect(state.notice.value).toBe("Formatted 1 file.");
  });

  it("says when there is nothing to change", async () => {
    const state = createState(fakeCore());
    await state.open(createMemoryHost(project, { name: "p" }));
    expect(await state.applyTidy("built", () => Promise.resolve({ ...project }))).toBe("saved");
    expect(state.notice.value).toBe("Nothing to change: already built.");
  });

  it("writes nothing when make refuses, and says why", async () => {
    const host = createMemoryHost(project, { name: "p" });
    const state = createState(fakeCore());
    await state.open(host);
    expect(await state.applyTidy("formatted", () => Promise.reject(new Error("a.yaml did not parse.")))).toBe("failed");
    expect(state.notice.value).toBe("Not formatted: a.yaml did not parse.");
    expect(await host.readAll()).toEqual(project);
  });

  it("drops its notice when the project closes while the save relints", async () => {
    let holdLint = false;
    let lintStarted: () => void = () => {};
    let finishLint: () => void = () => {};
    const linting = new Promise<void>((resolve) => (lintStarted = resolve));
    const core: StateCore = {
      lint(files: Files): Promise<LintReport> {
        if (!holdLint) return fakeCore().lint(files);
        lintStarted();
        return new Promise((resolve) => (finishLint = () => resolve({ version: 1, errors: [], warnings: [] })));
      },
    };
    const state = createState(core);
    await state.open(createMemoryHost(project, { name: "p" }));
    holdLint = true;
    const running = state.applyTidy("formatted", () => Promise.resolve({ "docs/flows/flows/a.md": "# A\n\nformatted\n" }));
    await linting;
    state.close();
    finishLint();
    expect(await running).toBe("discarded");
    expect(state.notice.value).toBeNull();
  });

  it("drops a refusal that arrives after another project opened", async () => {
    const state = createState(fakeCore());
    await state.open(createMemoryHost(project, { name: "p" }));
    let refuse: (err: Error) => void = () => {};
    let started: () => void = () => {};
    const making = new Promise<void>((resolve) => (started = resolve));
    const running = state.applyTidy("built", () => {
      started();
      return new Promise((_, reject) => (refuse = reject));
    });
    await making;
    await state.open(createMemoryHost(project, { name: "q" }));
    const noticeNow = state.notice.value;
    refuse(new Error("the old project's build broke."));
    expect(await running).toBe("discarded");
    expect(state.notice.value).toBe(noticeNow);
  });
});

describe("Studio output receipts", () => {

  it("preserves the complete held edit when the VS Code host requires a single write", async () => {
    const lock = "airframe.lock.json";
    const output = "ts/tokens.json";
    const oldReceipt = JSON.stringify({ version: 1, tokensStudio: { studio: { files: { [output]: "old" } } } });
    const newReceipt = JSON.stringify({ version: 1, tokensStudio: { studio: { files: { [output]: "new" } } } });
    const mem = createMemoryHost({ ...project, [lock]: oldReceipt, [output]: "old output" }, { name: "studio" });
    const complete = { [lock]: newReceipt, [output]: "new output" };
    const host = spy(mem, []);
    host.kind = "vscode";
    const writes: Record<string, string | null>[] = [];
    host.write = async (changes) => {
      writes.push(changes);
      // The extension's HeldEdit.take requires every source and generated
      // output, including the receipt, in the same write request.
      if (Object.keys(changes).length !== Object.keys(complete).length ||
          Object.entries(complete).some(([path, value]) => changes[path] !== value)) {
        throw new Error("The write is not the edit the panel holds.");
      }
      await mem.write(changes);
    };
    const state = createState(fakeCore());
    await state.open(host);
    expect(await edit(state, [setOp(lock, newReceipt), setOp(output, "new output")])).toBe("saved");
    expect(writes).toEqual([complete]);
    expect(await mem.read(lock)).toBe(newReceipt);
    expect(await mem.read(output)).toBe("new output");
  });

  it("does not advance a receipt when an output write fails, and writes it last on retry", async () => {
    const lock = "airframe.lock.json";
    const output = "ts/tokens.json";
    const oldReceipt = JSON.stringify({ version: 1, tokensStudio: { studio: { files: { [output]: "old" } } } });
    const newReceipt = JSON.stringify({ version: 1, tokensStudio: { studio: { files: { [output]: "new" } } } });
    const mem = createMemoryHost({ ...project, [lock]: oldReceipt, [output]: "old output" }, { name: "studio" });
    const batches: string[][] = [];
    let failing = true;
    const host = spy(mem, []);
    host.write = async (changes) => {
      batches.push(Object.keys(changes));
      // The native host orders path writes, so a receipt in the output batch
      // can be installed before a later failed output write.
      if (failing && Object.hasOwn(changes, output)) {
        if (Object.hasOwn(changes, lock)) await mem.write({ [lock]: changes[lock] ?? null });
        throw new Error("output storage unavailable");
      }
      await mem.write(changes);
    };
    const state = createState(fakeCore());
    await state.open(host);
    expect(await edit(state, [setOp(lock, newReceipt), setOp(output, "new output")])).toBe("failed");
    expect(await mem.read(lock)).toBe(oldReceipt);
    expect(batches).toEqual([[output]]);
    failing = false;
    expect(await state.retrySave()).toBe("saved");
    expect(batches).toEqual([[output], [output], [lock]]);
    expect(await mem.read(output)).toBe("new output");
    expect(await mem.read(lock)).toBe(newReceipt);
  });
});
