// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What the third walkthrough review found and this app now does: feedback
// where the choice is made, focus that goes somewhere, and pages that fit.

import type { Page } from "@playwright/test";

import { expect, test } from "./test.ts";
import { expectNoAxeViolations, openFiles, readTestdata } from "./helpers.ts";

async function open(page: Page, hash: string): Promise<void> {
  await page.goto("./");
  const files = readTestdata("consumers");
  files["design-system/invariants.yaml"] = "- {id: ink-on-surface, kind: contrast, fg: ink, bg: surface, min: 4.5}\n";
  await openFiles(page, files, "consumers");
  await page.evaluate((to) => { location.hash = to; }, hash);
}

test("the colour picker measures contrast while a colour is being chosen, and gives focus back", async ({ page }) => {
  await open(page, "#/tokens/ink/edit");
  const pick = page.getByRole("button", { name: "Pick a colour for Value", exact: true });
  await pick.click();
  await page.getByLabel("Lightness, exactly").fill("0.95");
  await expect(page.locator(".picker__contrast")).toContainText(/checks? fails?/);
  await expectNoAxeViolations(page);
  await page.keyboard.press("Escape");
  await expect(pick).toBeFocused();
  await expect(page.getByRole("button", { name: "Preview", exact: true })).toBeDisabled();
});

test("a group of tokens has an address that opens it again", async ({ page }) => {
  await open(page, "#/tokens");
  await page.getByRole("navigation", { name: "Token groups" }).getByRole("button", { name: /^gray/ }).click();
  await expect(page).toHaveURL(/#\/tokens\?in=primitive\/gray$/);
  await expect(page.getByText(/^Showing \d+ of \d+ tokens/)).toBeVisible();
  await expect(page.getByRole("button", { name: "blue-600", exact: true })).toHaveCount(0);
});

test("removing a mode that tokens still use says how many before anything is saved", async ({ page }) => {
  await open(page, "#/modes");
  await page.getByRole("button", { name: "Edit appearance", exact: true }).click();
  await page.getByRole("button", { name: "Remove dark", exact: true }).click();
  await expect(page.getByText(/tokens? still ha(s|ve) a dark value/)).toBeVisible();
  await expect(page.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
});

for (const width of [390, 1024]) {
  test(`the edit page fits ${width}px with a refusal's long Save label`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await open(page, "#/tokens/ink/edit");
    await page.getByRole("button", { name: "Pick a colour for Value", exact: true }).click();
    await page.getByLabel("Lightness, exactly").fill("0.95");
    await page.getByRole("button", { name: "Use this colour", exact: true }).click();
    const save = page.getByRole("button", { name: /^Save with \d+ new errors?$/ });
    await expect(save).toBeVisible();
    const box = await save.boundingBox();
    expect(box).not.toBeNull();
    expect((box?.x ?? 0) + (box?.width ?? width)).toBeLessThanOrEqual(width);
  });
}
