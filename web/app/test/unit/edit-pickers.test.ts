// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// The token form's pickers: suggestions for a text field and an alias
// picker that writes the "{path}" syntax so nobody has to type it.

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import type { EditResult } from "@c65llc/airframe-core";
import type { Field } from "../../src/edit/form.ts";

vi.mock("../../src/core.ts", () => ({ getCore: () => ({}) }));
import { EditPage } from "../../src/edit/EditPage.tsx";
import { forgetDrafts } from "../../src/drafts.ts";
import { app } from "../../src/store.ts";

const originalFiles = app.files.value;
let container: HTMLDivElement;

afterEach(async () => { forgetDrafts();
  await act(async () => render(null, container));
  container.remove();
  app.files.value = originalFiles;
});

async function draw(fields: Field[]) {
  app.files.value = {};
  container = document.body.appendChild(document.createElement("div"));
  await act(async () => render(h(EditPage, { what: "token surface", fields, source: null, run: () => new Promise<EditResult>(() => {}) }), container));
}

it("should suggest a text field's choices without refusing other text", async () => {
  await draw([{ key: "tier", label: "Tier", kind: "text", initial: "semantic", group: "fields", removable: true, choices: ["primitive", "semantic"] }]);
  const input = container.querySelector<HTMLInputElement>("#field-tier");
  expect(input?.getAttribute("list")).toBe("field-tier-choices");
  expect([...container.querySelectorAll("#field-tier-choices option")].map((o) => o.getAttribute("value"))).toEqual(["primitive", "semantic"]);
});

it("should write an alias picked by name into the value field, and show the current one", async () => {
  await draw([{ key: "$value", label: "Value", kind: "json", initial: '"{gray.50}"', group: "fields", removable: false, valueType: "color", aliases: { paths: () => ["gray.50", "gray.900"], css: () => undefined } }]);
  const picker = container.querySelector<HTMLSelectElement>("#field-\\$value-alias");
  expect(picker?.value).toBe("gray.50");
  await act(async () => {
    if (!picker) return;
    picker.value = "gray.900";
    picker.dispatchEvent(new Event("change", { bubbles: true }));
  });
  expect(container.querySelector<HTMLTextAreaElement>("textarea")?.value).toBe('"{gray.900}"');
});

it("should name an alias to a token outside the list instead of hiding it", async () => {
  await draw([{ key: "$value", label: "Value", kind: "json", initial: '"{brand.ink}"', group: "fields", removable: false, valueType: "color", aliases: { paths: () => ["gray.50"], css: () => undefined } }]);
  const picker = container.querySelector<HTMLSelectElement>("#field-\\$value-alias");
  expect(picker?.value).toBe("brand.ink");
  expect(picker?.selectedOptions[0]?.textContent).toBe("{brand.ink}");
});

it("should show an empty dark value as the base colour, following a base being changed", async () => {
  const aliases = { paths: () => ["leaf"], css: (path: string) => path === "leaf" ? "oklch(0.5 0.1 140)" : undefined, inherited: () => "oklch(0.9 0 0)" };
  await draw([
    { key: "$value", label: "Value", kind: "json", initial: '{"colorSpace":"oklch","components":[0.9,0,0]}', group: "value", removable: false, valueType: "color", color: true, aliases },
    { key: "modes.appearance:dark", label: "Dark value", kind: "json", initial: "", group: "value", removable: true, valueType: "color", color: true, aliases },
  ]);
  const dark = () => container.querySelectorAll(".edit__swatch")[1];
  expect(dark()?.textContent).toBe("Same as the base oklch(0.9 0 0)");
  expect(dark()?.querySelector(".picker__swatch")).not.toBeNull();
  await act(async () => {
    const picker = container.querySelector<HTMLSelectElement>("#field-\\$value-alias");
    if (!picker) throw new Error("the base value has an alias menu");
    picker.value = "leaf";
    picker.dispatchEvent(new Event("change", { bubbles: true }));
  });
  expect(dark()?.textContent).toBe("Same as the base oklch(0.5 0.1 140)");
});
