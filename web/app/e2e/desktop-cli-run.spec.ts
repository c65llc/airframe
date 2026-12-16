// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Project → Base Status…, Check Base for Updates…, Vendor Base… and Update
// Base… in the desktop app: the real desktop host over the e2e hook's
// stand-in for Rust (src/e2e-desktop.ts), which stands in for Rust's
// confirmation and the CLI it carries: status passes, update fails, vendor
// is declined. The browser app offers none of them, and the in-app menu
// leaves them out without an extends block.

import type { Locator, Page } from "@playwright/test";

import { expectNoAxeViolations, openFiles, readTestdata } from "./helpers.ts";
import { expect, test } from "./test.ts";

type Files = Record<string, string>;
type HookWindow = { __airframeE2E: { desktopOpen(files: Files, name: string): Promise<void> } };

function withBase(): Files {
  const files = readTestdata("minimal");
  return { ...files, "airframe.yaml": `${files["airframe.yaml"]}extends:\n  name: brand\n  repo: https://example.invalid/brand.git\n  ref: 0123456789abcdef0123456789abcdef01234567\n` };
}

async function openDesktop(page: Page, files: Files): Promise<void> {
  await page.goto("./");
  await page.waitForFunction(() => "__airframeE2E" in globalThis);
  await page.evaluate((f) => (globalThis as unknown as HookWindow).__airframeE2E.desktopOpen(f, "minimal"), files);
  await expect(page.getByRole("banner").getByRole("button", { name: /^minimal/ })).toBeVisible({ timeout: 30_000 });
}

async function projectMenu(page: Page): Promise<Locator> {
  await page.getByRole("banner").getByRole("button", { name: /^minimal/ }).click();
  return page.getByRole("menu", { name: "Project minimal" });
}

test.describe("extends runs in the desktop app", () => {
  test("Base Status… shows what the CLI printed and that it finished", async ({ page }) => {
    await openDesktop(page, withBase());
    await (await projectMenu(page)).getByRole("menuitem", { name: "Base Status…" }).click();
    const dialog = page.getByRole("dialog", { name: "Base Status" });
    await expect(dialog.getByRole("status")).toHaveText("airframe extends status finished.");
    await expect(dialog.getByLabel("Output")).toHaveText("base: pinned, vendored copy matches the lock");
    await expectNoAxeViolations(page);
    await dialog.getByRole("button", { name: "Close" }).click();
    await expect(dialog).toBeHidden();
  });

  test("Update Base… says a failed run's exit code, and a declined Vendor Base… shows nothing", async ({ page }) => {
    await openDesktop(page, withBase());
    await (await projectMenu(page)).getByRole("menuitem", { name: "Update Base…" }).click();
    const dialog = page.getByRole("dialog", { name: "Update Base" });
    await expect(dialog.getByRole("status")).toContainText("ended with exit code 1");
    await expect(dialog.getByLabel("Output")).toContainText("could not fetch the base");
    await dialog.getByRole("button", { name: "Close" }).click();
    await (await projectMenu(page)).getByRole("menuitem", { name: "Vendor Base…" }).click();
    await expect(page.getByRole("dialog", { name: "Vendor Base" })).toBeHidden();
  });

  test("the runs are left out of the menu without an extends block, and the browser app has none", async ({ page }) => {
    await openDesktop(page, readTestdata("minimal"));
    await expect((await projectMenu(page)).getByRole("menuitem", { name: "Format Files" })).toBeVisible();
    await expect(page.getByRole("menuitem", { name: "Base Status…" })).toHaveCount(0);
    await page.keyboard.press("Escape");
    await openFiles(page, withBase(), "minimal");
    await expect((await projectMenu(page)).getByRole("menuitem", { name: "Base Status…" })).toHaveCount(0);
  });
});
