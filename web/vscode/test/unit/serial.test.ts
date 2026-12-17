// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. A project's core runs one call at a
// time, whoever asks, and the files and model are read only when something
// asks for them, once until the project changes.

import { beforeEach, describe, expect, it } from "vitest";

import type { AirframeCore } from "@c65llc/airframe-core";

import { Projects, serial } from "../../src/projects.ts";
import { Uri } from "vscode";

import { disk, memoryConfigWatch } from "./vscode-stub.ts";

/** slowCore answers each call after a delay, and records the most calls ever in flight and the calls made. */
function slowCore(): { core: AirframeCore; maxInFlight: () => number; calls: string[] } {
  let active = 0;
  let max = 0;
  const calls: string[] = [];
  const slow = (name: string, value: unknown) => async () => {
    calls.push(name);
    active++;
    max = Math.max(max, active);
    await new Promise((r) => setTimeout(r, 15));
    active--;
    return value;
  };
  const core = {
    scope: slow("scope", { walk: [], named: [], read: ["airframe.yaml"], present: [], outputs: [] }),
    lint: slow("lint", { version: 1, errors: [], warnings: [] }),
    values: slow("values", { axes: [{ name: "appearance", values: ["light", "dark"], binding: "runtime" }], sheets: [""], tokens: [] }),
    components: slow("components", { platforms: [], components: [] }),
    refs: slow("refs", []),
    close: () => undefined,
  } as unknown as AirframeCore;
  return { core, maxInFlight: () => max, calls };
}

beforeEach(() => disk.clear());

describe("serial", () => {
  it("never overlaps two calls on one core, even when asked at once", async () => {
    const { core, maxInFlight } = slowCore();
    const s = serial(core);
    await Promise.all([s.lint({}), s.values({}), s.refs({}, "a.css"), s.lint({})]);
    expect(maxInFlight()).toBe(1);
  });

  it("goes on after a call fails, and lets close through", async () => {
    const s = serial({ lint: () => Promise.reject(new Error("boom")), values: async () => 7, close: () => "closed" } as never) as never as {
      lint(): Promise<unknown>;
      values(): Promise<unknown>;
      close(): unknown;
    };
    await expect(s.lint()).rejects.toThrow("boom");
    expect(await s.values()).toBe(7);
    expect(s.close()).toBe("closed");
  });
});

describe("Projects.files and Projects.model", () => {
  it("are read when asked, once, until the project changes; and never overlap a lint", async () => {
    disk.set("/w/a/airframe.yaml", new TextEncoder().encode("version: 1\n"));
    const { core, maxInFlight, calls } = slowCore();
    const projects = new Projects(() => core, memoryConfigWatch);
    await projects.refresh();
    const p = projects.projectFor(Uri.file("/w/a/x.css"));
    if (!p) throw new Error("no project");
    expect(calls).toEqual([]);

    const lint = p.core.lint({});
    const [a, b] = await Promise.all([projects.model(p), projects.model(p), lint]);
    expect(a).toBe(b);
    expect(a.grid.contexts).toEqual([{ appearance: "light" }, { appearance: "dark" }]);
    expect(calls.filter((c) => c === "values")).toHaveLength(2); // the axes, then the grid
    expect(calls.filter((c) => c === "components")).toHaveLength(1);
    expect(calls.filter((c) => c === "scope")).toHaveLength(1);
    expect(maxInFlight()).toBe(1);

    // Lint and the model share one reading of the files.
    expect(await projects.files(p)).toBe(a.files);
    await projects.model(p);
    expect(calls.filter((c) => c === "components")).toHaveLength(1);
    expect(calls.filter((c) => c === "scope")).toHaveLength(1);
    projects.invalidate(p);
    await projects.model(p);
    expect(calls.filter((c) => c === "components")).toHaveLength(2);
    expect(calls.filter((c) => c === "scope")).toHaveLength(2);
    projects.dispose();
  });
});
