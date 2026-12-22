// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { test, expect } from "./test.ts";
import { openFolds, openFiles, hostFiles, expectNoAxeViolations } from "./helpers.ts";

const component = "design-system/components/outline-row.yaml";
const fixture = {
  "airframe.yaml": `# Preserve this header
version: 1
content: design-system
modes:
  density: {values: [compact, standard], base: standard, binding: runtime}
platforms:
  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}
  android: {emit: [kotlin], out: {kotlin: generated/Tokens.kt}, options: {package: example}}
`,
  "design-system/tokens/a.tokens.json": JSON.stringify({ gap: { $type: "dimension", $value: { value: 8, unit: "px" }, $extensions: { "com.c65llc.airframe": { tier: "primitive", modes: { "density:compact": { value: 4, unit: "px" } } } } } }),
  [component]: `id: outline-row
noun: Outline row
ruling: "@ruling:outline-row"
shared: true
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
  states:
    disabled: {enabled: false}
  events:
    commit: [text]
`,
};

test("runtime properties and state presets validate, generate both targets, save and reopen", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  const properties = form.locator('[id="field-contract.properties"]');
  await expect(properties).toHaveValue(/\n {2}"text": \{/);
  expect(await properties.evaluate((field: HTMLTextAreaElement) => field.scrollHeight <= field.clientHeight + 1)).toBe(true);
  expect((await hostFiles(page))[component]).toBe(fixture[component]);
  await properties.fill('{"text":{"type":"string","default":"Café 🐟"},"enabled":{"type":"boolean","default":true}}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved["generated/Tokens.swift"]).toContain("public struct OutlineRow");
  expect(saved["generated/Tokens.kt"]).toContain("public data class OutlineRow");
  await openFiles(page, saved, "reopened contract");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(properties).toHaveValue(/Café 🐟/);
  await expect(properties).toHaveValue(/\n {2}"text": \{/);
  expect(await properties.evaluate((field: HTMLTextAreaElement) => field.scrollHeight <= field.clientHeight + 1)).toBe(true);
  expect(JSON.parse(await form.locator('[id="field-contract.events"]').inputValue())).toEqual({ commit: ["text"] });
  expect((await hostFiles(page))[component]).toBe(saved[component]);
  const states = form.locator('[id="field-contract.states"]');
  await states.fill('{"disabled":{"enabled":"wrong"}}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText("refused");
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
  expect((await hostFiles(page))[component]).toBe(saved[component]);
  await states.fill('{"disabled":{"enabled":false},"active":{"enabled":true}}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  expect((await hostFiles(page))[component]).toContain('active:');
  await properties.fill(""); await states.fill("");
  await form.locator('[id="field-contract.events"]').fill("");
  await form.getByRole("button", {name:"Preview",exact:true}).click();
  await form.getByRole("button", {name:"Save",exact:true}).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const removed = await hostFiles(page);
  expect(removed[component]).not.toContain('contract:');
  expect(removed["generated/Tokens.swift"]).not.toContain("public struct OutlineRow");
  await openFiles(page, removed, "reopened without contract");
  await page.evaluate(() => {location.hash = "#/components/outline-row/edit";});
  await openFolds(form);
  await expect(properties).toHaveValue("");

  await expectNoAxeViolations(page);
});

test("mode axes add edit and remove without losing config; referenced removals refuse saving", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.getByRole("link", { name: "Modes", exact: true }).click();
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  const form = page.getByRole("form", { name: "Edit axis density", exact: true });
  await openFolds(form);
  await form.locator('[id="field-values"]').fill('["compact","standard","relaxed"]');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved['airframe.yaml']).toContain('# Preserve this header');
  expect(saved['airframe.yaml']).toContain('platforms:');
  await form.getByLabel("Remove this axis", { exact: false }).check();
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText("refused");
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
  expect((await hostFiles(page))['airframe.yaml']).toBe(saved['airframe.yaml']);
  await page.getByLabel("New axis name", { exact: true }).fill('contrast');
  await page.getByRole("button", { name: "Prepare new axis", exact: true }).click();
  const fresh = page.getByRole("form", { name: "Edit axis contrast", exact: true });
  await openFolds(fresh);
  await fresh.locator('[id="field-values"]').fill('["standard","increased"]');
  await fresh.locator('[id="field-binding"]').selectOption('runtime');
  await fresh.locator('[id="field-base"]').fill('standard');
  await fresh.getByRole("button", { name: "Preview", exact: true }).click();
  await fresh.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const created = await hostFiles(page);
  await openFiles(page, created, 'reopened modes');
  await page.evaluate(() => { location.hash = '#/modes'; });
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption('contrast');
  await openFolds(fresh);
  await expect(fresh.locator('[id="field-values"]')).toHaveValue('["standard","increased"]');
  await fresh.getByLabel("Remove this axis", { exact: false }).check();
  await fresh.getByRole("button", { name: "Preview", exact: true }).click();
  await fresh.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  expect((await hostFiles(page))['airframe.yaml']).not.toContain('contrast:');
  await expectNoAxeViolations(page);
});

test("schema-valid axis names can be created, edited, reopened and removed", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.getByRole("link", { name: "Modes", exact: true }).click();
  for (const name of ["colorScheme", "font_scale"]) {
    await page.getByLabel("New axis name", { exact: true }).fill(name);
    const prepare = page.getByRole("button", { name: "Prepare new axis", exact: true });
    await expect(prepare).toBeEnabled();
    await prepare.click();
    const form = page.getByRole("form", { name: `Edit axis ${name}`, exact: true });
    await openFolds(form);
    await form.locator('[id="field-values"]').fill('["standard","increased"]');
    await form.locator('[id="field-base"]').fill("standard");
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await form.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
    const saved = await hostFiles(page);
    await openFiles(page, saved, `reopened ${name}`);
    await page.evaluate(() => { location.hash = "#/modes"; });
    await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption(name);
    await openFolds(form);
    await expect(form.locator('[id="field-values"]')).toHaveValue('["standard","increased"]');
    await form.locator('[id="field-values"]').fill('["standard","increased","maximum"]');
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await form.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
    await form.getByLabel("Remove this axis", { exact: false }).check();
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await form.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
    expect((await hostFiles(page))["airframe.yaml"]).not.toContain(`${name}:`);
  }
});

test("raw contract numbers refuse rounding without writes and valid fractions save and reopen", async ({ page, browserName }) => {
  await page.goto("./");
  await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  const properties = form.locator('[id="field-contract.properties"]');
  const preview = form.getByRole("button", { name: "Preview", exact: true });
  const save = form.getByRole("button", { name: "Save", exact: true });
  const before = await hostFiles(page);
  const draft = (minimum: string) => `{"text":{"type":"string","default":"Café 🐟"},"enabled":{"type":"boolean","default":true},"depth":{"type":"integer","default":2,"minimum":${minimum}}}`;

  await properties.fill(draft("1.5"));
  await preview.click();
  await expect(save).toBeEnabled();
  for (const literal of ["1.00000000000000000001", "9007199254740993", "1e-10000"]) {
    await properties.fill(draft(literal));
    await expect(save).toBeDisabled();
    await preview.click();
    await expect(form.getByRole("alert")).toContainText("loses numeric precision");
    await expect(form.getByRole("alert")).toContainText("preview again");
    await expect(properties).toHaveValue(draft(literal));
    await expect(save).toBeDisabled();
    expect(await hostFiles(page)).toEqual(before);
  }

  await properties.fill(draft("0.1"));
  await preview.click();
  await expect(save).toBeEnabled();
  await save.click();
  await expect(page.locator('main .edit__status')).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved[component]).toContain("minimum: 0.1");
  expect(saved["generated/Tokens.swift"]).toContain("guard Swift.Double(_value) >= 0.1");
  expect(saved["generated/Tokens.kt"]).toContain("if (_value.toDouble() < (0.1).toDouble())");
  expect(saved["design-system/tokens/a.tokens.json"]).toBe(before["design-system/tokens/a.tokens.json"]);
  await openFiles(page, saved, "reopened exact contract");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  expect(JSON.parse(await properties.inputValue()).depth.minimum).toBe(0.1);
  await expect(properties).toHaveValue(/Café 🐟/);
  expect(JSON.parse(await form.locator('[id="field-contract.states"]').inputValue())).toEqual({ disabled: { enabled: false } });
  expect(JSON.parse(await form.locator('[id="field-contract.events"]').inputValue())).toEqual({ commit: ["text"] });
  if (browserName === "chromium") {
    await test.info().attach("Authored contract files", { body: Buffer.from(JSON.stringify(saved)), contentType: "application/json" });
    await properties.scrollIntoViewIfNeeded();
    await expect(properties).toBeInViewport({ ratio: 1 });
    await test.info().attach("Contract precision desktop", { body: await page.screenshot(), contentType: "image/png" });
    await page.setViewportSize({ width: 390, height: 844 });
    // An edit page puts nothing in the Inspector, so no pane covers the narrow form.
    await expect(page.locator(".pane")).toBeHidden();
    await properties.scrollIntoViewIfNeeded();
    await expect(properties).toBeInViewport({ ratio: 1 });
    await test.info().attach("Contract precision narrow", { body: await page.screenshot(), contentType: "image/png" });
  }
  await expectNoAxeViolations(page);
});
