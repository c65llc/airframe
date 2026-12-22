// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// @vitest-environment jsdom

import { h, render } from "preact";
import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("../../src/core.ts", () => ({ getCore: () => ({}) }));

import { AxesOverview } from "../../src/views/Modes.tsx";

afterEach(() => render(null, document.body));

describe("AxesOverview", () => {
  it("should list each axis with its values, the base marked, and where it is defined", () => {
    const onEdit = vi.fn();
    render(h(AxesOverview, {
      axes: [
        { name: "appearance", values: ["light", "dark"], base: "light", binding: "runtime", inheritedFrom: "app-design" },
        { name: "density", values: ["compact", "standard"], base: "standard", binding: "build" },
      ],
      selected: "density",
      onEdit,
    }), document.body);
    const rows = [...document.querySelectorAll("tbody tr")].map((row) => [...row.children].slice(0, 4).map((cell) => cell.textContent));
    expect(rows).toEqual([
      ["appearance", "light (base), dark", "While the app runs", "app-design"],
      ["density", "compact, standard (base)", "When the app is built", "This project"],
    ]);
    expect(document.querySelector('tr[aria-current="true"] th')?.textContent).toBe("density");
    document.querySelector<HTMLButtonElement>('button[aria-label="Edit appearance"]')?.click();
    expect(onEdit).toHaveBeenCalledWith("appearance");
  });

  it("should say how to add an axis when the project has none", () => {
    render(h(AxesOverview, { axes: [], selected: "", onEdit: () => {} }), document.body);
    expect(document.body.textContent).toContain("This project has no mode axes yet.");
  });
});
