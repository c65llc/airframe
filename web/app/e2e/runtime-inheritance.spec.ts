// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { createHash } from "node:crypto";
import { test, expect } from "./test.ts";
import { openFiles, hostFiles } from "./helpers.ts";

const component = "design-system/components/outline-row.yaml";
const base = {
  "airframe.yaml": "version: 1\ncontent: design-system\nmodes:\n  density: {values: [standard, compact], base: standard, binding: runtime, group: input, web: {attr: data-density}}\n",
  "design-system/tokens/base.tokens.json": '{"foundation-size":{"$type":"number","$value":6}}',
  [component]: `id: outline-row
shared: true
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
  states: {disabled: {enabled: false}}
  events: {commit: [text]}
`,
};
// The public BaseDigest format: sorted sha256sum lines, then their SHA-256.
const lines = Object.entries(base).sort(([a], [b]) => a.localeCompare(b)).map(([name, text]) => `${createHash("sha256").update(text).digest("hex")}  ${name}\n`).join("");
const pin = { name: "foundation", repo: "https://github.com/c65llc/airframe", commit: "a".repeat(40), path: "", digest: `sha256:${createHash("sha256").update(lines).digest("hex")}` };
const fixture = {
  "airframe.yaml": `version: 1
content: design-system
extends: {name: foundation, repo: https://github.com/c65llc/airframe, commit: ${pin.commit}}
platforms:
  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}
  android: {emit: [kotlin], out: {kotlin: generated/Colors.kt}, options: {package: example, sharedOut: generated/Tokens.kt}}
`,
  "airframe.lock.json": JSON.stringify({ version: 1, extends: pin }),
  "design-system/tokens/app.tokens.json": '{"gap":{"$type":"number","$value":8}}',
  [component]: "# Preserve local metadata\nid: outline-row\nnoun: Local row\nshared: true\n",
  ...Object.fromEntries(Object.entries(base).map(([name, text]) => [`.airframe/base/foundation/${name}`, text])),
};

for (const [key, value] of [
  ["properties", '{"text":{"type":"string","default":"Café 🐟"},"enabled":{"type":"boolean","default":true}}'],
  ["states", '{"disabled":{"enabled":false},"active":{"enabled":true}}'],
  ["events", '{"commit":["text"],"cancel":["text"]}'],
] as const) {
  test(`first inherited contract ${key} edit preserves the other definitions and native APIs`, async ({ page }) => {
    await page.goto("./"); await openFiles(page, fixture);
    await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
    const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
    await form.locator(`[id="field-contract.${key}"]`).fill(value);
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
    await form.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
    const saved = await hostFiles(page);
    for (const name of ["properties:", "states:", "events:", "# Preserve local metadata"]) expect(saved[component]).toContain(name);
    expect(saved["generated/Tokens.swift"]).toContain("case commit");
    expect(saved["generated/Tokens.swift"]).toContain("case disabled");
    expect(saved["generated/Tokens.kt"]).toContain("Commit");
    expect(saved["generated/Tokens.kt"]).toContain("Disabled");
    for (const name of Object.keys(base)) expect(saved[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
    await openFiles(page, saved, "reopened inherited contract");
    await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
    await expect(form.locator('[id="field-contract.properties"]')).toHaveValue(/text/);
    await expect(form.locator('[id="field-contract.states"]')).toHaveValue(/disabled/);
    await expect(form.locator('[id="field-contract.events"]')).toHaveValue(/commit/);
  });
}

test("an inherited axis opens with its full effective definition and supports a selector-only override", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.getByRole("link", { name: "Modes", exact: true }).click();
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  const form = page.getByRole("form", { name: "Edit axis density", exact: true });
  await expect(form.locator('[id="field-values"]')).toHaveValue('["standard","compact"]');
  await expect(form.locator('[id="field-base"]')).toHaveValue("standard");
  await expect(form.locator('[id="field-binding"]')).toHaveValue("runtime");
  await expect(form.locator('[id="field-group"]')).toHaveValue("input");
  await form.locator('[id="field-web"]').fill('{"attr":"data-spacing"}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved["airframe.yaml"]).toContain("data-spacing");
  for (const name of Object.keys(base)) expect(saved[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
  await openFiles(page, saved, "reopened inherited mode override");
  await page.evaluate(() => { location.hash = "#/modes"; });
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  await expect(form.locator('[id="field-values"]')).toHaveValue('["standard","compact"]');
  await expect(form.locator('[id="field-web"]')).toHaveValue(/data-spacing/);
});
