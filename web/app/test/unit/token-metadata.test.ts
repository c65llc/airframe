// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { expect, it, vi } from "vitest";

const values = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>().mockResolvedValue({ axes: [], tokens: [], sheets: [] }));

vi.mock("../../src/core.ts", () => ({ getCore: () => ({ values }) }));

import { app } from "../../src/store.ts";
import { Tokens } from "../../src/views/Tokens.tsx";

it("omits desktop flags in the initial metadata call used by the editor panel", async () => {
  const el = document.body.appendChild(document.createElement("div"));
  try {
    await act(() => render(h(Tokens, { route: { name: "tokens" } }), el));
    expect(values.mock.calls[0]).toEqual([app.files.value]);
  } finally {
    act(() => render(null, el));
    el.remove();
  }
});
