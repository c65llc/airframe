// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// At a phone's width (375 px) no view scrolls sideways: a wide table
// scrolls inside its own container, and the page itself never does.

import type { Page } from "@playwright/test";

import { openConsumers, openExample } from "./helpers.ts";
import { expect, test } from "./test.ts";

/** pageOverflow is how far the page is wider than the viewport, in px (0: no sideways scroll). */
function pageOverflow(page: Page): Promise<number> {
  return page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
}

const VIEWS = [
  "#/tokens",
  "#/tokens/surface",
  "#/tokens/surface/edit",
  "#/contrast",
  "#/components",
  "#/components/button",
  "#/components/button/edit",
  "#/usages/surface",
  "#/diff",
  "#/lint",
  "#/specimen",
];

test.describe("At 375 px", () => {
  test.use({ viewport: { width: 375, height: 800 } });

  test("the Open screen does not scroll sideways", async ({ page }) => {
    await page.goto("./");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    expect(await pageOverflow(page)).toBeLessThanOrEqual(0);
  });

  for (const [name, open] of [
    ["the example", openExample],
    ["testdata/consumers", openConsumers],
  ] as const) {
    test(`no view of ${name} scrolls sideways`, async ({ page }) => {
      await open(page);
      for (const hash of VIEWS) {
        await page.evaluate((h) => {
          location.hash = h;
        }, hash);
        await expect(page.locator("main h1")).toBeVisible();
        // Let the view's core answers arrive: its content is what is wide.
        await page.waitForLoadState("networkidle");
        await expect(page.getByText(/^(Reading|Resolving|Measuring|Scanning|Drawing)…$/)).toHaveCount(0, { timeout: 30_000 });
        expect(await pageOverflow(page), hash).toBeLessThanOrEqual(0);
      }
    });
  }
});
