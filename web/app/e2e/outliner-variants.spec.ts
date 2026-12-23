// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { test, expect } from "./test.ts";
import { openFolds, openFiles, hostFiles, expectNoAxeViolations } from "./helpers.ts";

const tokens = "design-system/tokens/outline.tokens.json";
const fixture = {
  "airframe.yaml": `version: 1
content: design-system
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-appearance}}
  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  macos: {emit: [swift], out: {swift: generated/DesignTokens.swift}}
  android:
    emit: [kotlin]
    out: {kotlin: generated/DesignColorValues.kt}
    options: {package: com.example.outline, sharedOut: generated/DesignTokens.kt}
`,
  [tokens]: JSON.stringify({
    step: { $type: "dimension", $value: { value: 8, unit: "px" }, $extensions: { "com.c65llc.airframe": { tier: "primitive" } } },
    "outline-gap": { $type: "dimension", $value: "{step}", $extensions: { "com.c65llc.airframe": { tier: "semantic" } } },
  }),
};

test("outliner native names and combined environment overrides save, reopen and reset without losing the shared value", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, fixture, "outliner");
  await page.evaluate(() => { location.hash = "#/tokens/outline-gap/edit"; });
  const form = page.getByRole("form", { name: "Edit token outline-gap" });
  await openFolds(form);
  await page.getByRole("combobox", { name: "Variation appearance", exact: true }).selectOption("dark");
  await page.getByRole("combobox", { name: "Variation density", exact: true }).selectOption("compact");
  await page.getByRole("button", { name: "Edit this variation" }).click();
  await openFolds(form);
  const mode = form.locator('[id="field-modes.appearance:dark+density:compact"]');
  await expect(mode).toHaveValue("");
  await mode.fill('{"value":16,"unit":"px"}');
  await form.getByLabel("Kotlin name", { exact: false }).fill("outlineGapAndroid");
  await expect(mode).toHaveValue('{"value":16,"unit":"px"}');
  await expect(form.getByLabel("Kotlin name", { exact: false })).toHaveValue("outlineGapAndroid");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await page.getByRole("button", { name: "Save with 1 new error", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved[tokens]).toContain('"appearance:dark+density:compact"');
  expect(saved["generated/DesignTokens.kt"]).toContain("outlineGapAndroid");
  expect(saved["generated/DesignTokens.swift"]).toContain("outlineGap");
  await openFiles(page, saved, "outliner reopened");
  await page.evaluate(() => { location.hash = "#/tokens/outline-gap/edit"; });
  await openFolds(form);
  await expect(mode).toHaveValue('{"value":16,"unit":"px"}');
  await expect(form.getByLabel("Kotlin name", { exact: false })).toHaveValue("outlineGapAndroid");
  await form.getByRole("button", { name: "Use inherited value for Dark, compact value", exact: true }).click();
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const reset = await hostFiles(page);
  expect(reset[tokens]).not.toContain('"appearance:dark+density:compact"');
  expect(reset[tokens]).toContain('"$value": "{step}"');
  expect(reset[tokens]).toContain('"kotlin": "outlineGapAndroid"');
  await expectNoAxeViolations(page);
});

test("all writable name and Figma scope metadata survive the shared editor and context resets", async ({ page }) => {
  const projectFiles = {
    ...fixture,
    "airframe.yaml": fixture["airframe.yaml"] +
      "  web: {emit: [css], out: {css: generated/tokens.css}}\n" +
      "  design: {emit: [figma], out: {figma: generated/figma}}\n",
  };
  await page.goto("./");
  await openFiles(page, projectFiles, "all token fields");
  await page.evaluate(() => { location.hash = "#/tokens/outline-gap/edit"; });
  const form = page.getByRole("form", { name: "Edit token outline-gap" });
  await openFolds(form);
  const scopes = form.locator('[id="field-figma.scopes"]');
  const cssName = form.locator('[id="field-names.css"]');
  const variation = form.locator('[id="field-modes.appearance:dark+density:compact"]');
  const chooseVariation = async () => {
    await openFolds(form);
    await page.getByRole("combobox", { name: "Variation appearance", exact: true }).selectOption("dark");
    await page.getByRole("combobox", { name: "Variation density", exact: true }).selectOption("compact");
    await page.getByRole("button", { name: "Edit this variation", exact: true }).click();
    await openFolds(form);
  };
  const preview = () => form.getByRole("button", { name: "Preview", exact: true }).click();
  // The label says what lint would add once the check is done, so waiting for it is waiting for the check.
  const save = async (label = "Save") => {
    await form.getByRole("button", { name: label, exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  };
  const authored = (files: Record<string, string>) => JSON.parse(files[tokens] ?? "{}")["outline-gap"];

  await chooseVariation();
  await expect(page.getByText(/Inherited value from the shared value in .*outline\.tokens\.json:/)).toBeVisible();
  await expect(scopes).toHaveValue("");
  await scopes.fill('["TEXT_FILL"]');
  await preview();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
  expect((await hostFiles(page))[tokens]).toBe(projectFiles[tokens]);

  await scopes.fill('["GAP"]');
  await cssName.fill("--outline-gap-web");
  await preview();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
  expect((await hostFiles(page))[tokens]).toBe(projectFiles[tokens]);
  await cssName.fill("--outline-gap");
  await variation.fill('{"value":16,"unit":"px"}');
  await preview();
  await save("Save with 1 new error");
  const revised = await hostFiles(page);
  expect(authored(revised).$extensions["com.c65llc.airframe"].figma.scopes).toEqual(["GAP"]);
  expect(authored(revised).$extensions["com.c65llc.airframe"].names.css).toBe("--outline-gap");
  expect(revised["generated/tokens.css"]).toContain("--outline-gap:");
  expect(revised["generated/DesignTokens.swift"]).toContain("16.0");
  expect(Object.keys(revised).some((path) => path.startsWith("generated/figma/") && path.endsWith(".json"))).toBe(true);

  await openFiles(page, revised, "token fields reopened");
  await page.evaluate(() => { location.hash = "#/tokens/outline-gap/edit"; });
  await openFolds(form);
  await expect(scopes).toHaveValue('["GAP"]');
  await expect(cssName).toHaveValue("--outline-gap");
  await chooseVariation();
  await expect(variation).toHaveValue('{"value":16,"unit":"px"}');
  await expect(page.getByText(/Own override from appearance:dark\+density:compact in .*outline\.tokens\.json:/)).toBeVisible();

  await scopes.fill("[]");
  await preview();
  await save();
  expect(authored(await hostFiles(page)).$extensions["com.c65llc.airframe"].figma.scopes).toEqual([]);
  await expect(scopes).toHaveValue("[]");

  await openFolds(form);
  await scopes.fill("");
  await cssName.fill("");
  await form.getByRole("button", { name: "Use inherited value for Dark, compact value", exact: true }).click();
  await preview();
  await save();
  const reset = await hostFiles(page);
  expect(authored(reset).$value).toBe("{step}");
  expect(authored(reset).$extensions["com.c65llc.airframe"].figma).toBeUndefined();
  expect(authored(reset).$extensions["com.c65llc.airframe"].names?.css).toBeUndefined();
  expect(authored(reset).$extensions["com.c65llc.airframe"].modes?.["appearance:dark+density:compact"]).toBeUndefined();
  await expect(page.getByText(/Inherited value from the shared value in .*outline\.tokens\.json:/)).toBeVisible();
  await expectNoAxeViolations(page);
});
