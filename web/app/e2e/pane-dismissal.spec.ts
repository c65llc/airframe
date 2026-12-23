// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { test, expect } from "./test.ts";
import { openFiles, hostFiles, expectNoAxeViolations } from "./helpers.ts";

const component = "design-system/components/outline-row.yaml";
const fixture = {
  "airframe.yaml": "version: 1\ncontent: design-system\nplatforms:\n  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}\n  android: {emit: [kotlin], out: {kotlin: generated/Tokens.kt}, options: {package: example}}\n",
  "design-system/tokens/gap.tokens.json": '{"gap":{"$type":"number","$value":8}}',
  [component]: 'id: outline-row\nnoun: Outline row\nshared: true\ncontract:\n  properties:\n    text: {type: string, default: ""}\n',
};

test("narrow inspector can be dismissed without losing access to edit and save", async ({ page }, testInfo) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const close = page.getByRole("button", { name: "Close panel", exact: true });
  await expect(close).toBeHidden();
  await testInfo.attach("wide-pane", { body: await page.screenshot(), contentType: "image/png" });
  await page.setViewportSize({ width: 390, height: 844 });
  // The edit page puts nothing in the Inspector, so the pane opens only when asked for.
  await expect(close).toBeHidden();
  await page.getByRole("button", { name: "Inspector", exact: true }).click();
  await expect(close).toBeVisible();
  await testInfo.attach("narrow-close", { body: await page.screenshot(), contentType: "image/png" });
  await close.click();
  await expect(page.locator(".pane")).toBeHidden();
  await expect(page.locator(".window-main")).toBeFocused();
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  const text = form.getByLabel("Default for text", { exact: true });
  await text.click(); await text.fill("Edited in a narrow window");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  expect((await hostFiles(page))[component]).toContain("Edited in a narrow window");
  await testInfo.attach("narrow-saved", { body: await page.screenshot(), contentType: "image/png" });
  await expectNoAxeViolations(page);
});


test("the inspector sits beside the view until the window is too narrow for both", async ({ page }) => {
  for (const width of [1000, 900]) {
    await page.setViewportSize({ width, height: 844 });
    await page.goto("./"); await openFiles(page, fixture);
    await page.evaluate(() => { location.hash = "#/tokens/gap"; });
    const pane = page.locator(".pane");
    // A chosen token opens it.
    await expect(pane).toBeVisible();
    const [main, side] = [await page.locator(".window-main").boundingBox(), await pane.boundingBox()];
    if (!main || !side) throw new Error("the view and the inspector are both shown");
    expect(main.x + main.width, `nothing of the view is under the inspector at ${width}px`).toBeLessThanOrEqual(side.x + 1);
  }
});

test("on a narrow window a link to a token opens its details, and its row reopens them", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("./"); await openFiles(page, fixture);
  const pane = page.locator(".pane");
  await page.evaluate(() => { location.hash = "#/tokens"; });
  const row = page.locator('button[data-token="gap"]');
  await expect(row).toBeVisible();
  await expect(pane, "browsing the tokens leaves the view uncovered").toBeHidden();
  await page.evaluate(() => { location.hash = "#/tokens/gap"; });
  await expect(pane).toBeVisible();
  await expect(pane).toContainText("gap");
  await page.getByRole("button", { name: "Close panel", exact: true }).click();
  await expect(pane).toBeHidden();
  await row.click();
  await expect(pane).toBeVisible();
  expect(new URL(page.url()).hash, "the token stays selected").toBe("#/tokens/gap");
});

test("narrow toolbar scrolling keeps project commands pointer reachable", async ({ page }) => {
  for (const width of [900, 390]) {
    await page.setViewportSize({ width, height: 844 });
    await page.goto("./"); await openFiles(page, fixture);
    const banner = page.getByRole("banner");
    await banner.locator(".project-menu > button").click();
    const close = page.getByRole("menuitem", { name: "Close Project", exact: true });
    await expect(close).toBeInViewport();
    await close.click();
    await expect(page.getByRole("button", { name: /^Open Folder/ })).toBeVisible();
  }
});
