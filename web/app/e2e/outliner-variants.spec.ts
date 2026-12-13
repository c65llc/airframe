// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { test, expect } from "./test.ts";
import { openFiles, hostFiles, expectNoAxeViolations } from "./helpers.ts";

const tokens = "design-system/tokens/outline.tokens.json";
const fixture = {
  "airframe.yaml": `version: 1
content: design-system
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
  density: {values: [compact, standard], base: standard, binding: runtime}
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
  await page.getByRole("combobox", { name: "Variation appearance", exact: true }).selectOption("dark");
  await page.getByRole("combobox", { name: "Variation density", exact: true }).selectOption("compact");
  await page.getByRole("button", { name: "Edit this variation" }).click();
  const form = page.getByRole("form", { name: "Edit token outline-gap" });
  const mode = form.locator('[id="field-modes.appearance:dark+density:compact"]');
  await expect(mode).toHaveValue("");
  await mode.fill('{"value":16,"unit":"px"}');
  await form.getByLabel("Kotlin name", { exact: false }).fill("outlineGapAndroid");
  await expect(mode).toHaveValue('{"value":16,"unit":"px"}');
  await expect(form.getByLabel("Kotlin name", { exact: false })).toHaveValue("outlineGapAndroid");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved[tokens]).toContain('"appearance:dark+density:compact"');
  expect(saved["generated/DesignTokens.kt"]).toContain("outlineGapAndroid");
  expect(saved["generated/DesignTokens.swift"]).toContain("outlineGap");
  await openFiles(page, saved, "outliner reopened");
  await page.evaluate(() => { location.hash = "#/tokens/outline-gap/edit"; });
  await expect(mode).toHaveValue('{"value":16,"unit":"px"}');
  await expect(form.getByLabel("Kotlin name", { exact: false })).toHaveValue("outlineGapAndroid");
  await form.getByRole("button", { name: "Use inherited value for appearance:dark+density:compact", exact: true }).click();
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const reset = await hostFiles(page);
  expect(reset[tokens]).not.toContain('"appearance:dark+density:compact"');
  expect(reset[tokens]).toContain('"$value": "{step}"');
  expect(reset[tokens]).toContain('"kotlin": "outlineGapAndroid"');
  await expectNoAxeViolations(page);
});
