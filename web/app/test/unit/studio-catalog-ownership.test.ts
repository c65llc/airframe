// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { expect, it, vi } from "vitest";

const { values } = vi.hoisted(() => ({ values: vi.fn() }));
vi.mock("../../src/core.ts", () => ({
  getCore: () => ({ values, components: async () => ({ components: [] }) }),
}));

import { createMemoryHost } from "../../src/host/memory.ts";
import { enableStudio } from "../../src/shell-adapter.ts";
import { app } from "../../src/store.ts";

it("does not publish another checkout's entries when their files share an object identity", async () => {
  const first = createMemoryHost({}, { name: "first" });
  const second = createMemoryHost({}, { name: "second" });
  type Values = { tokens: { name: string; type: string }[] };
  let release: (answer: Values) => void = () => undefined;
  const pending = new Promise<Values>(resolve => { release = resolve; });
  values.mockResolvedValueOnce({ tokens: [{ name: "first.token", type: "color" }] }).mockReturnValueOnce(pending);
  const invoke = vi.fn<(command: string, args: Record<string, unknown>) => Promise<unknown>>(
    async command => command === "studio_read" ? [] : undefined,
  );
  const publishes = (rootId: number) => invoke.mock.calls.filter(([command, args]) => command === "studio_publish" && args["rootId"] === rootId);
  enableStudio({ invoke }, host => host === first ? 1 : host === second ? 2 : undefined);
  try {
    app.host.value = first;
    await vi.waitFor(() => expect(publishes(1)).toHaveLength(1));
    app.host.value = second;
    await Promise.resolve();
    expect(publishes(2)).toEqual([]);
    release({ tokens: [{ name: "second.token", type: "color" }] });
    await vi.waitFor(() => expect(publishes(2)).toHaveLength(1));
    expect(publishes(2)[0]?.[1]["entries"]).toEqual([
      expect.objectContaining({ record: { kind: "token", id: "second.token" } }),
    ]);
  } finally {
    app.close();
  }
});
