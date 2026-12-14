// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { test, expect } from "./test.ts";
import { openFiles, hostFiles, expectNoAxeViolations, cspViolations } from "./helpers.ts";

const component = "design-system/components/outline-row.yaml";
const fixture = {
  "airframe.yaml": `version: 1
content: design-system
modes:
  density: {values: [compact, standard], base: standard, binding: runtime}
platforms:
  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}
  android: {emit: [kotlin], out: {kotlin: generated/Tokens.kt}, options: {package: example}}
`,
  "design-system/tokens/gap.tokens.json": '{"gap":{"$type":"number","$value":8,"$extensions":{"com.c65llc.airframe":{"modes":{"density:compact":4}}}}}',
  [component]: `# Preserve row metadata
id: outline-row
noun: Outline row
shared: true
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
    depth: {type: integer, default: 0, minimum: 0}
    appearance: {type: enum, default: plain, values: [plain, accent]}
  states:
    disabled: {enabled: false}
  events:
    commit: [text]
`,
};

test("native default controls round-trip all kinds and emit both platform defaults", async ({ page }) => {
  const errors: string[] = [];
  const csp = cspViolations(page);
  page.on("pageerror", error => errors.push(error.message));
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  const properties = form.locator('[id="field-contract.properties"]');
  const before = JSON.parse(await properties.inputValue());
  const states = await form.locator('[id="field-contract.states"]').inputValue();
  const events = await form.locator('[id="field-contract.events"]').inputValue();
  const text = 'Café 🐟\n"العربية"';
  await form.getByLabel("Default for text", { exact: true }).fill(text);
  expect(await form.getByLabel("Default for text", { exact: true }).evaluate((field: HTMLTextAreaElement) => field.scrollHeight <= field.clientHeight + 1)).toBe(true);
  const checkbox = await form.getByLabel("Default for enabled", { exact: true }).boundingBox();
  expect(checkbox).not.toBeNull();
  expect(checkbox?.width).toBeLessThanOrEqual(24);
  expect(checkbox?.height).toBeLessThanOrEqual(24);
  await form.getByLabel("Default for enabled", { exact: true }).uncheck();
  await form.getByLabel("Default for depth", { exact: true }).fill("7");
  await form.getByLabel("Default for appearance", { exact: true }).selectOption({ label: "accent" });
  expect(JSON.parse(await properties.inputValue())).toEqual({
    ...before,
    text: { ...before.text, default: text }, enabled: { ...before.enabled, default: false },
    depth: { ...before.depth, default: 7 }, appearance: { ...before.appearance, default: "accent" },
  });
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  for (const [path, value] of Object.entries(fixture)) if (path !== component) expect(saved[path]).toBe(value);
  expect(saved[component]).toContain("# Preserve row metadata");
  expect(saved["generated/Tokens.swift"]).toContain("depth: Int = 7");
  expect(saved["generated/Tokens.kt"]).toContain("depth: Long = 7L");
  expect(saved["generated/Tokens.swift"]).toContain("enabled: Bool = false");
  expect(saved["generated/Tokens.kt"]).toContain("enabled: Boolean = false");
  await openFiles(page, saved, "reopened typed defaults");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await expect(form.getByLabel("Default for text", { exact: true })).toHaveValue(text);
  await expect(form.getByLabel("Default for enabled", { exact: true })).not.toBeChecked();
  await expect(form.getByLabel("Default for depth", { exact: true })).toHaveValue("7");
  await expect(form.getByLabel("Default for appearance", { exact: true })).toHaveValue("1");
  await expect(form.locator('[id="field-contract.states"]')).toHaveValue(states);
  await expect(form.locator('[id="field-contract.events"]')).toHaveValue(events);
  await expectNoAxeViolations(page);
  expect(errors).toEqual([]); expect(csp).toEqual([]);
});

test("unfinished, unsafe and below-minimum integers refuse Preview without writes", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  const initial = await hostFiles(page);
  for (const value of ["-", "9007199254740993", "-1"]) {
    await form.getByLabel("Default for depth", { exact: true }).fill(value);
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText("refused");
    await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
    await expect(form.getByLabel("Default for depth", { exact: true })).toHaveValue(value);
    expect(await hostFiles(page)).toEqual(initial);
  }
  await form.getByLabel("Default for depth", { exact: true }).fill("2");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByLabel("Default for depth", { exact: true }).fill("3");
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
  expect(await hostFiles(page)).toEqual(initial);
});
