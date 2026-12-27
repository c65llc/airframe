// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The colour picker in a colour token's edit form (the PWA's, as the
// desktop app's is the same form): it reads every colour from the core's
// gamut function, warns per platform where a colour is out of gamut, with
// the value written and its ΔE, and writes the token's $value as OKLCH.
// What it says each platform writes is what the save then writes (Review
// Focus 3). axe in both themes.

import type { Page } from "@playwright/test";

import { openFolds, expectNoAxeViolations, hostFiles, openConsumers, toDarkTheme } from "./helpers.ts";
import { expect, test } from "./test.ts";

async function go(page: Page, hash: string): Promise<void> {
  await page.evaluate((h) => {
    location.hash = h;
  }, hash);
}

/** channel sets one of the picker's OKLCH channels exactly, as a user typing it would. */
async function channel(page: Page, label: string, value: string): Promise<void> {
  const input = page.getByRole("spinbutton", { name: `${label}, exactly` });
  await input.fill(value);
  await input.press("Tab");
}

test.describe("The colour picker", () => {
  test("writes OKLCH, warns where a platform maps it, and the save writes what it said", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/tokens/accent/edit");
    const form = page.getByRole("form", { name: "Edit token accent" });
    await openFolds(form);
    await form.getByRole("button", { name: "Pick a colour for Value" }).click();
    const picker = form.getByRole("group", { name: "Colour picker" });
    // It starts from the token's resolved value: accent is an alias of blue.500.
    await expect(picker.locator(".picker__oklch")).toHaveText("oklch(55% 0.2 260)");
    await expect(picker.getByRole("status")).toHaveText("Every platform writes this colour as it is.");

    await channel(page, "Lightness", "0.7");
    await channel(page, "Chroma", "0.35");
    await channel(page, "Hue", "30");
    await expect(picker.locator(".picker__oklch")).toHaveText("oklch(70% 0.35 30)");
    await expect(picker.getByText("Outside sRGB and Display P3")).toBeVisible();
    await expect(picker.getByRole("status")).toHaveText(
      "Out of gamut on apple (colorsets), android (kotlin), windows (xaml): mapped into gamut there.",
    );
    const rows = picker.getByRole("table", { name: "What each platform writes for this colour" });
    const xamlRow = rows.getByRole("row").filter({ has: page.getByRole("rowheader", { name: "windows" }) });
    await expect(xamlRow).toContainText(/Out of gamut: mapped, ΔE 0\.\d{4}/);
    const written = (await xamlRow.locator("td code").last().textContent()) ?? "";
    expect(written).toMatch(/^#FF[0-9A-F]{6}$/);
    const cssRow = rows.getByRole("row").filter({ has: page.getByRole("rowheader", { name: "web" }) });
    await expect(cssRow).toContainText("oklch(70% 0.35 30)");
    await expect(cssRow).toContainText("CSS preserved · display dependent");
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);

    await picker.getByRole("button", { name: "Use this colour" }).click();
    await expect(form.getByRole("textbox", { name: /^Value/ })).toHaveValue('{"colorSpace":"oklch","components":[0.7,0.35,30]}');
    await form.getByRole("button", { name: "Preview" }).click();
    await page.getByRole("button", { name: "Save with 1 new error", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved: wrote \d+ files\. Undo$/);
    const files = await hostFiles(page);
    expect(files["windows/Generated/DesignTokens.xaml"]).toContain(`x:Key="DesignAccent" Color="${written}"`);
    expect(files["web/src/generated/tokens.css"]).toContain("--accent: oklch(70% 0.35 30);");
  });

  test("takes an sRGB colour from the system picker, converted by the core", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/tokens/accent/edit");
    const form = page.getByRole("form", { name: "Edit token accent" });
    await openFolds(form);
    await form.getByRole("button", { name: "Pick a colour for Value" }).click();
    const picker = form.getByRole("group", { name: "Colour picker" });
    await expect(picker.locator(".picker__oklch")).toHaveText("oklch(55% 0.2 260)");
    // It opens on the colour being edited, not on black.
    await expect(picker.getByLabel("From the system picker (sRGB)")).toHaveValue(/^#(?!000000)[0-9a-f]{6}$/);
    await picker.getByLabel("From the system picker (sRGB)").fill("#3366cc");
    await expect(picker.getByText("In sRGB")).toBeVisible();
    const rows = picker.getByRole("table", { name: "What each platform writes for this colour" });
    await expect(rows.getByRole("row").filter({ has: page.getByRole("rowheader", { name: "windows" }) })).toContainText("#FF3366CC");
    await expect(picker.getByRole("status")).toHaveText("Every platform writes this colour as it is.");
  });

  test("is offered on colour tokens alone", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/tokens/gap/edit");
    await expect(page.getByRole("form", { name: "Edit token gap" })).toBeVisible();
    await expect(page.getByRole("button", { name: /^Pick a colour/ })).toHaveCount(0);
  });
});
