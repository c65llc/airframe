// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The desktop app's path, in a plain browser (ported from Gantry's desktop
// spec): the real desktop host and its guards over a stand-in for the Rust
// side (src/e2e-desktop.ts). A project opens through it, an edit saves
// through its write, and an outside edit in the project's scope is checked
// and linted again as soon as the watcher reports it; one outside the
// scope is not.

import type { Page } from "@playwright/test";

import { EXAMPLE_LINT, readTestdata } from "./helpers.ts";
import { expect, test } from "./test.ts";

type Files = Record<string, string>;

interface DesktopHook {
  desktopOpen(files: Files, name: string): Promise<void>;
  desktopChange(path: string, text: string): void;
  desktopText(path: string): string | null;
  desktopCalls(): string[];
}

const hook = (page: Page) => page.waitForFunction(() => "__airframeE2E" in globalThis);

async function desktopOpen(page: Page): Promise<void> {
  await page.goto("./");
  await hook(page);
  const files = readTestdata("consumers");
  await page.evaluate((f) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopOpen(f, "consumers"), files);
  await expect(page.getByRole("link", { name: EXAMPLE_LINT })).toBeVisible({ timeout: 30_000 });
}

const change = (page: Page, path: string, text: string) =>
  page.evaluate(([p, t]) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopChange(p, t), [path, text] as const);

const text = (page: Page, path: string) =>
  page.evaluate((p) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopText(p), path);

const calls = (page: Page) => page.evaluate(() => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopCalls());

const SEMANTIC = "design-system/tokens/semantic.tokens.json";

test.describe("The desktop app's path", () => {
  test("opens a project through Rust, scoped, and saves an edit through its write", async ({ page }) => {
    await desktopOpen(page);
    const sent = await calls(page);
    expect(sent).toContain("set_scope");
    expect(sent).toContain("walk");
    expect(sent).not.toContain("write");
    await page.evaluate(() => {
      location.hash = "#/tokens/accent/edit";
    });
    const form = page.getByRole("form", { name: "Edit token accent" });
    await form.getByRole("textbox", { name: /^Description/ }).fill("Saved from the desktop app");
    await form.getByRole("button", { name: "Preview" }).click();
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved: wrote \d+ files\.$/);
    expect(await text(page, SEMANTIC)).toContain("Saved from the desktop app");
    // The app's own write is no outside change.
    await expect(page.locator(".toast").filter({ hasText: "Reloaded: changed on disk" })).toHaveCount(0);
  });

  test("an outside edit in scope reloads and lints again; one outside it does not", async ({ page }) => {
    await desktopOpen(page);
    const before = await page.getByRole("link", { name: EXAMPLE_LINT }).getAttribute("aria-label");
    await change(page, "README.md", "not the project's\n");
    await page.waitForTimeout(500);
    await expect(page.locator(".toast").filter({ hasText: "Reloaded: changed on disk" })).toHaveCount(0);
    // A literal in a semantic token is a finding lint reports.
    const semantic = (await text(page, SEMANTIC)) ?? "";
    await change(page, SEMANTIC, semantic.replace('"{blue.500}"', '{ "colorSpace": "oklch", "components": [0.5, 0.1, 30] }'));
    await expect(page.locator(".toast").filter({ hasText: "Reloaded: changed on disk" })).toBeVisible({ timeout: 5_000 });
    await expect(page.getByRole("link", { name: EXAMPLE_LINT })).not.toHaveAttribute("aria-label", before ?? "", { timeout: 5_000 });
  });

  test("a new file in scope is read and linted", async ({ page }) => {
    await desktopOpen(page);
    await change(page, "design-system/tokens/extra.tokens.json", '{ "extra": { "$type": "color", "$value": "{gray.50}" } }\n');
    await expect(page.locator(".toast").filter({ hasText: "Reloaded: changed on disk" })).toBeVisible({ timeout: 5_000 });
    await page.evaluate(() => {
      location.hash = "#/tokens/extra";
    });
    await expect(page.getByRole("main")).toContainText("extra");
  });
});
