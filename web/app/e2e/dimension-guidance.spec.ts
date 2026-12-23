// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { test, expect } from "./test.ts";
import { openFolds, openFiles, hostFiles, expectNoAxeViolations } from "./helpers.ts";

const source = "design-system/tokens/size.tokens.json";
const hint = 'DTCG JSON: {"value":16,"unit":"px"} or an alias such as "{space.2}". Units: px or rem.';
const files = {
  "airframe.yaml": "version: 1\ncontent: design-system\nmodes:\n  platform: {values: [shared, macos, android], base: shared, binding: runtime}\n  text-scale: {values: [standard, large], base: standard, binding: runtime}\nplatforms:\n  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}\n  android: {emit: [kotlin], out: {kotlin: generated/Tokens.kt}, options: {package: example}}\n",
  [source]: JSON.stringify({ size: { $type: "dimension", $value: { value: 16, unit: "px" }, $extensions: { "com.c65llc.airframe": { tier: "primitive" } } } }),
};

test("dimension guidance supports shared and platform/environment edits without bypassing validation", async ({ page }, testInfo) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  page.on("console", (message) => { if (message.type() === "error") errors.push(message.text()); });
  await page.goto("./"); await openFiles(page, files);
  await page.evaluate(() => { location.hash = "#/tokens/size/edit"; });
  const form = page.getByRole("form", { name: "Edit token size", exact: true });
  await openFolds(form);
  await expect(form.getByText(hint, { exact: true }).first()).toBeVisible();
  const value = form.locator('[id="field-$value"]');
  await value.fill('"20px"');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText("a dimension must be {value, unit}");
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
  expect((await hostFiles(page))[source]).toBe(files[source]);
  await value.fill('{"value":20,"unit":"px"}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  await openFolds(form);
  await page.getByRole("combobox", { name: "Variation platform", exact: true }).selectOption("macos");
  await page.getByRole("combobox", { name: "Variation text-scale", exact: true }).selectOption("large");
  await page.getByRole("button", { name: "Edit this variation", exact: true }).click();
  const variation = form.locator('[id="field-modes.platform:macos+text-scale:large"]');
  // Its first control takes the focus; the value as written is folded beside it.
  await expect(form.locator('[id="field-modes.platform:macos+text-scale:large-group"] :focus')).toHaveCount(1);
  await openFolds(form);
  await variation.fill('{"value":32,"unit":"px"}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  const savedSource = saved[source];
  if (savedSource === undefined) throw new Error("Saved token source is missing; inspect the save result.");
  const token = JSON.parse(savedSource).size;
  expect(token.$value).toEqual({ value: 20, unit: "px" });
  expect(token.$extensions["com.c65llc.airframe"].modes["platform:macos+text-scale:large"]).toEqual({ value: 32, unit: "px" });
  expect(saved["generated/Tokens.swift"]).toContain("32.0");
  expect(saved["generated/Tokens.kt"]).toContain("32.dp");
  await openFiles(page, saved, "reopened dimensions");
  await page.evaluate(() => { location.hash = "#/tokens/size/edit"; });
  await openFolds(form);
  expect(JSON.parse(await variation.inputValue())).toEqual({ value: 32, unit: "px" });
  await expect(form.getByText(hint, { exact: true }).first()).toBeVisible();
  await expectNoAxeViolations(page);
  await page.setViewportSize({ width: 390, height: 844 });
  const close = page.getByRole("button", { name: "Close panel", exact: true });
  if (await close.isVisible()) await close.click();
  // Edge-aligned scrolling can leave a fractional CSS pixel clipped on Linux
  // Chromium. Center the real control before requiring complete visibility.
  await variation.evaluate((element) => element.scrollIntoView({ block: "center", inline: "nearest" }));
  await expect(variation).toBeInViewport({ ratio: 1 });
  await variation.click();
  await expect(variation).toBeFocused();
  expect(errors).toEqual([]);
  // Evidence capture follows the complete strict CSP/error assertions; WebKit's
  // screenshot utility injects a stylesheet independently of application code.
  await testInfo.attach("dimension-guidance-390", { body: await page.screenshot(), contentType: "image/png" });
  await page.setViewportSize({ width: 1280, height: 900 });
  await variation.scrollIntoViewIfNeeded();
  await testInfo.attach("dimension-guidance-1280", { body: await page.screenshot(), contentType: "image/png" });
});
