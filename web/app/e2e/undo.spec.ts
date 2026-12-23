// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Undo and redo with the real core: a saved edit taken back leaves every
// file, the outputs included, as it was byte for byte, from the project
// menu, the notice and the keys, and shows the record it was made on.

import { changedPaths, expectNoAxeViolations, hostFiles, openConsumers, putFile } from "./helpers.ts";
import { expect, test } from "./test.ts";

test("takes Format Files back byte for byte, from the menu, the notice and the keys", async ({ page }) => {
  await openConsumers(page);
  const semantic = "design-system/tokens/semantic.tokens.json";
  const opened = await hostFiles(page);
  await putFile(page, semantic, ` ${opened[semantic]}`);
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await expect(page.getByText("Reloaded: changed on disk")).toBeVisible();
  const before = await hostFiles(page);

  const projectMenu = page.getByRole("banner").getByRole("button", { name: /^consumers/ });
  await projectMenu.click();
  await page.getByRole("menuitem", { name: "Format Files" }).click();
  await expect.poll(async () => changedPaths(before, await hostFiles(page))).toContain(semantic);
  const after = await hostFiles(page);

  await projectMenu.click();
  await page.getByRole("menuitem", { name: "Undo Format Files" }).click();
  await expect(page.getByText("Undid Format Files.")).toBeVisible();
  expect(await hostFiles(page)).toEqual(before);
  await expectNoAxeViolations(page);

  await page.getByRole("button", { name: "Redo", exact: true }).click();
  await expect(page.getByText("Redid Format Files.")).toBeVisible();
  expect(await hostFiles(page)).toEqual(after);

  await page.locator("#main").focus();
  await page.keyboard.press("ControlOrMeta+z");
  await expect(page.getByText("Undid Format Files.")).toBeVisible();
  expect(await hostFiles(page)).toEqual(before);
});
