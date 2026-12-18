// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The request/response/restart logic every transport shares, driven by a
// fake transport whose replies the test sends by hand.

import { afterEach, describe, expect, it, vi } from "vitest";

import { createClient, DEFAULT_TIMEOUT_MS, AirframeCrashError, AirframeError } from "../src/client.ts";
import type { TransportEvents } from "../src/client.ts";
import type { CallMessage, ToWorker } from "../src/protocol.ts";

interface Fake {
  events: TransportEvents;
  sent: ToWorker[];
  terminated: boolean;
}

function fakes() {
  const spawned: Fake[] = [];
  const factory = (events: TransportEvents) => {
    const fake: Fake = { events, sent: [], terminated: false };
    spawned.push(fake);
    return {
      post: (msg: ToWorker) => void fake.sent.push(msg),
      terminate: () => void (fake.terminated = true),
    };
  };
  return { spawned, factory };
}

/** at is xs[i], failing the test when there is none. */
function at<T>(xs: T[], i: number): T {
  const x = xs[i];
  if (x === undefined) throw new Error(`no element ${i} of ${xs.length}`);
  return x;
}

const files = { "airframe.yaml": "version: 1\n" };

/** calls are the calls fake was sent, each arg decoded from its JSON. */
function calls(fake: Fake): (Omit<CallMessage, "arg"> & { arg: unknown })[] {
  return fake.sent
    .filter((m): m is CallMessage => m.type === "call")
    .map((m) => {
      expect(typeof m.arg).toBe("string"); // encoded on the main thread
      return { ...m, arg: JSON.parse(m.arg) as unknown };
    });
}

describe("createClient", () => {
  it("forwards contrast rule ownership and stale-version arguments while keeping the caller's files", () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const set = { fg: "ink", bg: ["surface", "selection"], min: 4.5, forEach: ["appearance", "platform"] };
    void core.contrastRules(files);
    const create = { id: "body", set, create: true, files: { "wrong.yaml": "wrong" } };
    void core.contrastRuleSet(files, create);
    void core.contrastRuleSet(files, { id: "body", remove: true, baseVersion: "sha256:previous" });
    expect(calls(at(spawned, 0))).toEqual([
      { type: "call", id: 1, fn: "contrastRules", arg: { files } },
      { type: "call", id: 2, fn: "contrastRuleSet", arg: { id: "body", set, create: true, files } },
      { type: "call", id: 3, fn: "contrastRuleSet", arg: { id: "body", remove: true, baseVersion: "sha256:previous", files } },
    ]);
  });


  it("forwards transitive usage options without allowing them to replace files", () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    void core.usages(files, "accent", "web", { transitive: true, context: "appearance:dark" });
    expect(calls(at(spawned, 0))).toEqual([
      { type: "call", id: 1, fn: "usages", arg: { files, token: "accent", platform: "web", transitive: true, context: "appearance:dark" } },
    ]);
  });
  it("spawns lazily, once, and sends each call with an incrementing id", () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    expect(spawned).toHaveLength(0);

    void core.lint(files, true);
    void core.specimen(files, "colors");
    expect(spawned).toHaveLength(1);
    expect(calls(at(spawned, 0))).toEqual([
      { type: "call", id: 1, fn: "lint", arg: { files, strict: true } },
      { type: "call", id: 2, fn: "specimen", arg: { files, sheet: "colors" } },
    ]);
  });

  it("sends every function's named arguments", () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const head = { ...files, "x.tokens.json": "{}" };
    void core.lint(files);
    void core.format(files);
    void core.build(files);
    void core.show(files, "surface");
    void core.show(files, "button", { component: true });
    void core.find(files, "muted text");
    void core.find(files, "muted text", { file: "web/a.css", type: "color", limit: 3, retired: true });
    void core.usages(files, "surface");
    void core.usages(files, "surface", "web");
    void core.canRead(files, "web/a.css", "surface");
    void core.matrix(files);
    void core.components(files);
    void core.diff(files, head);
    void core.specimen(files, "colors");
    void core.specimen(files, "colors", "slides");
    void core.tokenSet(files, { name: "surface", set: { $description: "x" } });
    void core.tokenSet(files, { name: "new", set: { $value: "1px" }, create: true, path: "new", file: "ds/a.tokens.json" });
    void core.componentSet(files, { id: "button", set: { noun: "Button" } });
    void core.componentSet(files, { id: "chip", set: { noun: "Chip" }, create: true });
    void core.scope(files);
    void core.values(files);
    void core.values(files, { contexts: [{ appearance: "dark" }], file: "web/a.css" });
    void core.refs(files, "web/a.css");
    void core.complete(files, "web/a.css");
    void core.literals(files, "web/a.css", "#fff");
    expect(calls(at(spawned, 0)).map(({ fn, arg }) => ({ fn, arg }))).toEqual([
      { fn: "lint", arg: { files, strict: false } },
      { fn: "format", arg: { files } },
      { fn: "build", arg: { files } },
      { fn: "show", arg: { files, name: "surface" } },
      { fn: "show", arg: { files, name: "button", component: true } },
      { fn: "find", arg: { files, query: "muted text" } },
      { fn: "find", arg: { files, query: "muted text", file: "web/a.css", type: "color", limit: 3, retired: true } },
      { fn: "usages", arg: { files, token: "surface" } },
      { fn: "usages", arg: { files, token: "surface", platform: "web" } },
      { fn: "canRead", arg: { files, file: "web/a.css", token: "surface" } },
      { fn: "matrix", arg: { files } },
      { fn: "components", arg: { files } },
      { fn: "diff", arg: { base: files, head } },
      { fn: "specimen", arg: { files, sheet: "colors" } },
      { fn: "specimen", arg: { files, sheet: "colors", variant: "slides" } },
      { fn: "tokenSet", arg: { files, name: "surface", set: { $description: "x" } } },
      { fn: "tokenSet", arg: { files, name: "new", set: { $value: "1px" }, create: true, path: "new", file: "ds/a.tokens.json" } },
      { fn: "componentSet", arg: { files, id: "button", set: { noun: "Button" } } },
      { fn: "componentSet", arg: { files, id: "chip", set: { noun: "Chip" }, create: true } },
      { fn: "scope", arg: { files } },
      { fn: "values", arg: { files } },
      { fn: "values", arg: { files, contexts: [{ appearance: "dark" }], file: "web/a.css" } },
      { fn: "refs", arg: { files, file: "web/a.css" } },
      { fn: "complete", arg: { files, file: "web/a.css" } },
      { fn: "literals", arg: { files, file: "web/a.css", text: "#fff" } },
    ]);
  });

  it("never lets an argument object replace the files", () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const forged = { files: { "forged.yaml": "x" } };
    // Cast: the types refuse files here, and a caller over postMessage is not typed.
    const opts = forged as unknown as Record<string, never>;
    void core.show(files, "surface", opts);
    void core.find(files, "q", opts);
    void core.tokenSet(files, { name: "surface", set: {}, ...opts });
    void core.componentSet(files, { id: "button", set: {}, ...opts });
    void core.values(files, opts);
    for (const { fn, arg } of calls(at(spawned, 0))) expect((arg as { files: unknown }).files, fn).toEqual(files);
  });

  it("matches replies to calls by id, in any order", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const a = core.specimen(files, "colors", "a");
    const b = core.specimen(files, "colors", "b");
    const { events } = at(spawned, 0);
    events.message({ type: "reply", id: 2, ok: true, value: "<svg b/>" });
    events.message({ type: "reply", id: 1, ok: true, value: "<svg a/>" });
    await expect(a).resolves.toBe("<svg a/>");
    await expect(b).resolves.toBe("<svg b/>");
  });

  it("rejects with AirframeError when core returns an error", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const p = core.matrix(files);
    at(spawned, 0).events.message({ type: "reply", id: 1, ok: false, error: "matrix: the project does not load" });
    await expect(p).rejects.toBeInstanceOf(AirframeError);
    await expect(p).rejects.toThrow("matrix: the project does not load");
  });

  it("ignores a reply to no pending call", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const p = core.matrix(files);
    at(spawned, 0).events.message({ type: "reply", id: 99, ok: true, value: "stray" });
    at(spawned, 0).events.message({ type: "reply", id: 1, ok: true, value: [] });
    at(spawned, 0).events.message({ type: "reply", id: 1, ok: true, value: "again" });
    await expect(p).resolves.toEqual([]);
  });

  it("on a crash rejects every in-flight call, terminates, and restarts on the next call", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const a = core.matrix(files);
    const b = core.lint(files);
    at(spawned, 0).events.crash(new Error("RuntimeError: unreachable"));
    await expect(a).rejects.toBeInstanceOf(AirframeCrashError);
    await expect(b).rejects.toThrow("airframe core crashed: RuntimeError: unreachable");
    expect(at(spawned, 0).terminated).toBe(true);

    const c = core.format(files);
    expect(spawned).toHaveLength(2);
    expect(calls(at(spawned, 1))).toEqual([{ type: "call", id: 3, fn: "format", arg: { files } }]);
    at(spawned, 1).events.message({ type: "reply", id: 3, ok: true, value: {} });
    await expect(c).resolves.toEqual({});
  });

  it("treats a crash message from the worker as a crash", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const p = core.matrix(files);
    at(spawned, 0).events.message({ type: "crash", error: "airframe.wasm exited" });
    await expect(p).rejects.toThrow("airframe core crashed: airframe.wasm exited");
    expect(at(spawned, 0).terminated).toBe(true);
  });

  it("ignores events from a worker it has replaced", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const a = core.matrix(files);
    at(spawned, 0).events.crash(new Error("first"));
    await expect(a).rejects.toThrow("first");

    const b = core.matrix(files);
    at(spawned, 0).events.crash(new Error("late exit of the old worker"));
    at(spawned, 0).events.message({ type: "reply", id: 2, ok: true, value: "from the dead" });
    at(spawned, 1).events.message({ type: "reply", id: 2, ok: true, value: "live" });
    await expect(b).resolves.toBe("live");
    expect(spawned).toHaveLength(2);
  });

  it("rejects only the call whose arguments JSON cannot encode, without touching the worker", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const ok = core.matrix(files);
    const cyclic: Record<string, unknown> = {};
    cyclic["self"] = cyclic;
    const bad = [
      core.tokenSet(files, { name: "surface", set: { $value: cyclic } }),
      core.tokenSet(files, { name: "surface", set: { $value: 1n } }),
    ];
    for (const p of bad) await expect(p).rejects.toBeInstanceOf(AirframeError);
    await expect(bad[0]).rejects.toThrow("tokenSet: the arguments cannot be encoded as JSON");
    expect(calls(at(spawned, 0)).map((c) => c.id)).toEqual([1]); // nothing posted for the bad calls
    expect(at(spawned, 0).terminated).toBe(false);
    at(spawned, 0).events.message({ type: "reply", id: 1, ok: true, value: [] });
    await expect(ok).resolves.toEqual([]);
  });

  it("rejects a call whose message cannot be posted", async () => {
    const core = createClient(() => ({
      post: () => {
        throw new Error("DataCloneError");
      },
      terminate: () => undefined,
    }));
    await expect(core.matrix(files)).rejects.toThrow("DataCloneError");
  });

  it("rejects the call when the worker crashes while starting, and retries next time", async () => {
    let terminated = 0;
    let attempt = 0;
    const core = createClient((events) => {
      attempt++;
      if (attempt === 1) events.crash(new Error("no Worker support"));
      return {
        post: (msg: ToWorker) => {
          if (msg.type === "call") events.message({ type: "reply", id: msg.id, ok: true, value: "ok" });
        },
        terminate: () => void terminated++,
      };
    });
    await expect(core.matrix(files)).rejects.toThrow("airframe core crashed: no Worker support");
    expect(terminated).toBe(1);
    await expect(core.specimen(files, "colors", "a")).resolves.toBe("ok");
  });

  it("rejects the call when the factory throws, and retries next time", async () => {
    const { spawned, factory } = fakes();
    let first = true;
    const core = createClient((events) => {
      if (first) {
        first = false;
        throw new Error("blocked by CSP");
      }
      return factory(events);
    });
    await expect(core.matrix(files)).rejects.toThrow("blocked by CSP");
    void core.matrix(files);
    expect(spawned).toHaveLength(1);
  });

  it("close terminates the worker and rejects what is in flight", async () => {
    const { spawned, factory } = fakes();
    const core = createClient(factory);
    const p = core.matrix(files);
    core.close();
    await expect(p).rejects.toThrow("airframe core closed");
    expect(at(spawned, 0).terminated).toBe(true);
    core.close(); // closing twice is harmless
  });

  describe("watchdog", () => {
    afterEach(() => void vi.useRealTimers());

    it("treats a worker silent for timeoutMs with calls in flight as crashed", async () => {
      vi.useFakeTimers();
      const { spawned, factory } = fakes();
      const core = createClient(factory, { timeoutMs: 1000 });
      const first = core.matrix(files);
      at(spawned, 0).events.message({ type: "reply", id: 1, ok: true, value: "loaded" }); // the module is up
      await expect(first).resolves.toBe("loaded");
      const p = core.matrix(files);
      const rejected = expect(p).rejects.toThrow("airframe core crashed: no reply in 1000 ms");
      vi.advanceTimersByTime(1000);
      await rejected;
      expect(at(spawned, 0).terminated).toBe(true);
      void core.matrix(files);
      expect(spawned).toHaveLength(2);
    });

    it("restarts the wait on every reply, and stops it when nothing is in flight", async () => {
      vi.useFakeTimers();
      const { spawned, factory } = fakes();
      const core = createClient(factory, { timeoutMs: 1000 });
      const a = core.matrix(files);
      const b = core.matrix(files);
      vi.advanceTimersByTime(900);
      at(spawned, 0).events.message({ type: "reply", id: 1, ok: true, value: "a" });
      await expect(a).resolves.toBe("a");
      vi.advanceTimersByTime(900); // 1800 ms since b was sent, 900 since the last reply
      at(spawned, 0).events.message({ type: "reply", id: 2, ok: true, value: "b" });
      await expect(b).resolves.toBe("b");
      vi.advanceTimersByTime(5000); // idle: no call to time out
      expect(at(spawned, 0).terminated).toBe(false);
    });

    it("never fires before the worker's first reply: loading the module may take as long as it takes", async () => {
      vi.useFakeTimers();
      const { spawned, factory } = fakes();
      const core = createClient(factory, { timeoutMs: 1000 });
      const p = core.matrix(files);
      vi.advanceTimersByTime(60_000); // a cold compile on a slow link
      expect(at(spawned, 0).terminated).toBe(false);
      at(spawned, 0).events.message({ type: "reply", id: 1, ok: true, value: "late but fine" });
      await expect(p).resolves.toBe("late but fine");
    });

    it("waits ten minutes by default", () => {
      expect(DEFAULT_TIMEOUT_MS).toBe(600_000);
    });

    it("never fires with timeoutMs 0", () => {
      vi.useFakeTimers();
      const { spawned, factory } = fakes();
      const core = createClient(factory, { timeoutMs: 0 });
      void core.matrix(files);
      vi.advanceTimersByTime(10 * 60_000);
      expect(at(spawned, 0).terminated).toBe(false);
    });
  });
});
