// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The page's frame: every view starts on the same inset as the header
// (#35), and a phone's project header is two rows, not three (#37).

import { openExample } from "./helpers.ts";
import { expect, test } from "./test.ts";

const VIEWS = ["tokens", "contrast", "components", "diff", "lint", "specimen"];

for (const [width, inset] of [
  [1280, 24],
  [375, 16],
] as const) {
  test(`every view starts ${inset}px in at ${width}px wide`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await openExample(page);
    for (const v of VIEWS) {
      await page.evaluate((x) => {
        location.hash = `#/${x}`;
      }, v);
      const h1 = page.locator("main h1");
      await expect(h1).toBeVisible();
      const box = await h1.boundingBox();
      expect(Math.round(box?.x ?? -1), `#/${v}'s heading`).toBe(inset);
    }
  });
}

test("a phone's project header is two rows: the mark, project and status, then the tabs", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 800 });
  await openExample(page);
  const header = page.locator("header.app-header");
  const height = (await header.boundingBox())?.height ?? 0;
  expect(height).toBeLessThan(100);
  await expect(page.getByRole("link", { name: "Airframe home" })).toBeVisible();
  await expect(header.getByRole("status")).toBeVisible();
  const nav = page.getByRole("navigation", { name: "Project" });
  // The tabs scroll sideways; the page never does.
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
  await nav.getByRole("link", { name: "Specimen" }).click();
  await expect(page.locator("main h1")).toHaveText(/Specimen/);
});
