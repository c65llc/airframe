// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { expect, test } from "@playwright/test";

for (const colorScheme of ["light", "dark"] as const) {
  test.describe(`scrolling code in ${colorScheme}`, () => {
    test.use({ colorScheme, viewport: { width: 480, height: 800 }, reducedMotion: "reduce" });
    test("is reachable in native tab order and scrolls with the keyboard", async ({ page }, testInfo) => {
      await page.goto("/start/");
      await page.evaluate(() => document.fonts.ready);
      const blocks = page.locator(".expressive-code pre");
      let index = -1;
      for (let i = 0; i < await blocks.count(); i++) {
        if (await blocks.nth(i).evaluate(element => element.scrollWidth > element.clientWidth + 1)) { index = i; break; }
      }
      expect(index, "The responsive documentation must retain an overflowing code example").toBeGreaterThanOrEqual(0);
      const code = blocks.nth(index);
      // Explicit focusability works on browsers without automatic scroll-container tab stops.
      await expect(code).toHaveAttribute("tabindex", "0");
      await code.scrollIntoViewIfNeeded();
      const copy = code.locator("..").getByRole("button", { name: "Copy to clipboard" });
      await copy.focus();
      await page.keyboard.press("Shift+Tab");
      await expect(code).toBeFocused();
      const before = await code.evaluate(element => element.scrollLeft);
      await page.keyboard.press("ArrowRight");
      await expect.poll(() => code.evaluate(element => element.scrollLeft)).toBeGreaterThan(before);
      await page.screenshot({ path: testInfo.outputPath("focused-scrolling-code.png") });
    });
  });
}
