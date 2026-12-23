// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { test, expect } from "./test.ts";
import { openFolds, openFiles, hostFiles, expectNoAxeViolations } from "./helpers.ts";

const path = "design-system/tokens/row.tokens.json";
const dimension = (value: number, tier: string) => ({ $type: "dimension", $value: { value, unit: "px" }, $extensions: { "com.c65llc.airframe": { tier } } });
const fixture = {
  "airframe.yaml": `version: 1
content: design-system
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
  density: {values: [compact, standard], base: standard, binding: runtime}
  platform: {values: [shared, macos, android], base: shared, binding: runtime}
platforms:
  macos: {emit: [swift], out: {swift: generated/DesignTokens.swift}}
  android: {emit: [kotlin], out: {kotlin: generated/DesignColors.kt}, options: {package: example, sharedOut: generated/DesignTokens.kt}}
`,
  [path]: JSON.stringify({ eight: dimension(8, "primitive"), twelve: dimension(12, "primitive"), sixteen: dimension(16, "primitive"), gap: { $type: "dimension", $value: "{eight}", $extensions: { "com.c65llc.airframe": { tier: "component", component: "row" } } } }),
  "design-system/components/row.yaml": `id: row\nnoun: Outline row\nruling: "@ruling:row"\ntokens: [gap]\nshared: true\n`,
};

test("component properties edit shared values, constrain explicit base environments, reopen and reset", async ({ page }) => {
  await page.goto("./");
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await openFiles(page, fixture, "component properties");
  await page.evaluate(() => { location.hash = "#/components/row/edit"; });
  await page.getByRole("list", { name: "Owned tokens" }).getByRole("button", { name: "gap", exact: true }).click();
  const form = page.getByRole("form", { name: "Edit token gap", exact: true });
  await openFolds(form);
  await form.locator('[id="field-$value"]').fill('"{twelve}"');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save with 1 new error", exact: true }).click();
  await expect(page.getByRole('region', { name: 'Component token properties', exact: true }).locator('.edit__status')).toHaveText(/^Saved:/);
  await openFolds(form);
  await page.getByRole("combobox", { name: "Variation appearance", exact: true }).selectOption("light");
  await page.getByRole("combobox", { name: "Variation density", exact: true }).selectOption("compact");
  await page.getByRole("combobox", { name: "Variation platform", exact: true }).selectOption("macos");
  await page.getByRole("button", { name: "Edit this variation", exact: true }).click();
  await openFolds(form);
  const mode = form.locator('[id="field-modes.appearance:light+density:compact+platform:macos"]');
  await mode.fill('"{sixteen}"');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save with 1 new error", exact: true }).click();
  await expect(page.getByRole('region', { name: 'Component token properties', exact: true }).locator('.edit__status')).toHaveText(/^Saved:/);
  await openFolds(form);
  // A blank selector previews that axis at its configured base, just like a host.
  await page.getByRole("combobox", { name: "Variation appearance", exact: true }).selectOption("");
  await expect(page.getByText("Its value there: 16px.", { exact: false })).toBeVisible();
  const saved = await hostFiles(page);
  expect(saved[path]).toContain('"appearance:light+density:compact+platform:macos"');
  expect(saved["generated/DesignTokens.kt"]).toContain("16.dp");
  expect(saved["generated/DesignTokens.swift"]).toContain("16.0");
  await openFiles(page, saved, "reopened component");
  await page.evaluate(() => { location.hash = "#/components/row/edit"; });
  await page.getByRole("list", { name: "Owned tokens" }).getByRole("button", { name: "gap", exact: true }).click();
  await openFolds(form);
  await expect(mode).toHaveValue('"{sixteen}"');
  await expect(form.locator('[id="field-$value"]')).toHaveValue('"{twelve}"');
  await form.getByRole("button", { name: "Use inherited value for Light, compact, macos value", exact: true }).click();
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByRole('region', { name: 'Component token properties', exact: true }).locator('.edit__status')).toHaveText(/^Saved:/);
  const reset = await hostFiles(page);
  expect(reset[path]).not.toContain('"appearance:light+density:compact+platform:macos"');
  expect(reset[path]).toContain('"$value": "{twelve}"');
  expect(reset['design-system/components/row.yaml']).toBe(saved['design-system/components/row.yaml']);
  await expectNoAxeViolations(page);
  expect(errors).toEqual([]);
});
