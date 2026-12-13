// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A project that extends a base opens from its vendored copy: the app's
// own design project (web/app, which extends app-design, vendored in
// .airframe/base/app-design/) is opened in a memory host, as the example
// is, and the app, whose core has no git, lints it clean and shows the
// base's tokens, marked with the base's name and read-only.

import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";

import type { Locator, Page } from "@playwright/test";

import { expectNoAxeViolations, openFiles } from "./helpers.ts";
import type { Files } from "./helpers.ts";
import { expect, test } from "./test.ts";

const app = fileURLToPath(new URL("../", import.meta.url));

/** appProject is web/app's design project: its config, lock, token files, vendored base and outputs. */
function appProject(): Files {
  const out: Files = {};
  const add = (path: string) => {
    out[path] = readFileSync(join(app, path), "utf8");
  };
  for (const f of ["airframe.yaml", "airframe.lock.json", "src/generated/chrome.css"]) add(f);
  for (const dir of ["design-system", ".airframe"]) {
    for (const entry of readdirSync(join(app, dir), { recursive: true, withFileTypes: true })) {
      if (entry.isFile()) add(relative(app, join(entry.parentPath, entry.name)).split(sep).join("/"));
    }
  }
  return out;
}

function row(page: Page, token: string): Locator {
  return page.locator(`tr:has(button[data-token="${token}"])`);
}

test.describe("A project that extends a base", () => {
  test("its inherited token inspector passes axe", async ({ page }) => {
    await page.goto("./");
    await openFiles(page, appProject(), "app");
    await row(page, "accent").getByRole("button", { name: "accent" }).click();
    await expect(page.getByRole("complementary", { name: "accent" })).toBeVisible();
    // Give the accessibility scan its own test budget (#207), so its cost
    // does not consume the time for the ownership and edit assertions.
    await expectNoAxeViolations(page);
  });
  test("opens from its vendored copy, with the base's tokens read-only", async ({ page }) => {
    const files = appProject();
    expect(Object.keys(files)).toContain(".airframe/base/app-design/airframe.yaml");
    await page.goto("./");
    await openFiles(page, files, "app");
    await expect(page.getByRole("link", { name: "Lint: 0 errors, 0 warnings" })).toBeVisible({ timeout: 30_000 });
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Tokens");

    // A base token: marked with the base, and no Edit in its inspector.
    await expect(row(page, "accent")).toBeVisible({ timeout: 30_000 });
    await expect(row(page, "accent").locator(".tokens__layer")).toContainText("app-design");
    await row(page, "accent").getByRole("button", { name: "accent" }).click();
    const inspector = page.getByRole("complementary", { name: "accent" });
    await expect(inspector).toBeVisible();
    await expect(inspector).toContainText("app-design (read-only)");
    await expect(inspector.getByRole("link", { name: "Edit accent" })).toHaveCount(0);
    await page.keyboard.press("Escape");

    // The app's own token: no mark, and Edit.
    await expect(row(page, "brand-icon-size").locator(".tokens__layer")).toHaveCount(0);
    await row(page, "brand-icon-size").getByRole("button", { name: "brand-icon-size" }).click();
    await expect(page.getByRole("complementary", { name: "brand-icon-size" }).getByRole("link", { name: "Edit brand-icon-size" })).toBeVisible();

    // The edit page of a base token says why there is no form.
    await page.evaluate(() => (location.hash = "#/tokens/accent/edit"));
    await expect(page.getByRole("alert")).toContainText("belongs to the base app-design");
    await expect(page.getByRole("form")).toHaveCount(0);
  });
});
