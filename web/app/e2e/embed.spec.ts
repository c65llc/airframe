// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token panel's pages (dist-embed/), in VS Code's three theme classes,
// under the panel's own Content-Security-Policy: axe finds nothing, and the
// browser reports no policy violation. The harness (embed-harness.ts) is the
// extension's side of the page.

import type { Locator, Page } from "@playwright/test";

import { cspViolations, expectNoAxeViolations } from "./helpers.ts";
import { openPanel } from "./embed-harness.ts";
import type { VscodeTheme } from "./embed-harness.ts";
import { expect, test } from "./test.ts";

const THEMES: { class: VscodeTheme; theme: "light" | "dark" }[] = [
  { class: "vscode-light", theme: "light" },
  // VS Code's high-contrast theme is dark, and the page follows.
  { class: "vscode-dark", theme: "dark" },
  { class: "vscode-high-contrast", theme: "dark" },
];

/** Each view, and something only its real content shows, so axe never reads a page still loading. */
const VIEWS: { hash: string; shown: (page: Page) => Locator }[] = [
  { hash: "#/tokens", shown: (page) => page.getByRole("button", { name: "gray-50" }) },
  { hash: "#/tokens/surface", shown: (page) => page.getByRole("heading", { name: "surface" }).first() },
  { hash: "#/tokens/surface/edit", shown: (page) => page.getByRole("heading", { name: "Edit token surface" }) },
  { hash: "#/components", shown: page => page.getByRole("heading", { name: "Components", exact: true }) },
  { hash: "#/components/button/edit", shown: page => page.getByRole("heading", { name: "Edit component button", exact: true }) },
  { hash: "#/contrast", shown: (page) => page.getByText("4 checks measured") },
];

for (const theme of THEMES) {
  for (const view of VIEWS) {
    test(`${view.hash} passes axe in ${theme.class}, under the panel's CSP`, async ({ page }) => {
      const reports = cspViolations(page);
      const panel = await openPanel(page, theme.class);
      await panel.goto(view.hash);
      await expect(view.shown(page)).toBeVisible({ timeout: 30_000 });
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme.theme);
      await expectNoAxeViolations(page);
      expect(panel.errors).toEqual([]);
      expect(reports).toEqual([]);
    });
  }
}

test("the policy is in force: an inline script is refused and reported", async ({ page }) => {
  const reports = cspViolations(page);
  await openPanel(page, "vscode-dark");
  await page.evaluate(() => {
    const s = document.createElement("script");
    s.textContent = "window.__ran = true";
    document.body.append(s);
  });
  await expect.poll(() => reports.length).toBeGreaterThan(0);
  expect(await page.evaluate(() => "__ran" in window)).toBe(false);
});


test("identical reloads preserve the draft and preview; same-name project switches reset them", async ({ page }) => {
  const panel = await openPanel(page, "vscode-light");
  await panel.goto("#/tokens/surface/edit");
  const description = page.getByRole("textbox", { name: /^Description/ });
  await expect(description).toBeVisible({ timeout: 30_000 });
  const original = await description.inputValue();
  await description.fill("Unsaved current-project draft");
  await page.getByRole("button", { name: "Preview", exact: true }).click();
  const preview = page.getByRole("heading", { name: "Preview", exact: true });
  await expect(preview).toBeVisible();

  await page.evaluate(() => window.postMessage({ type: "reload" }, "*"));
  await expect(page.getByText("Reloaded: the editor's files changed", { exact: true })).toBeVisible();
  await expect(description).toHaveValue("Unsaved current-project draft");
  await expect(preview).toBeVisible();

  // Both projects have the same name, token identifiers and complete file contents.
  await page.evaluate(() => window.postMessage({ type: "project", name: "demo" }, "*"));
  await expect(description).toHaveValue(original);
  await expect(preview).toHaveCount(0);
  await description.fill("Fresh project draft");
  await page.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(preview).toBeVisible();
  expect(panel.errors).toEqual([]);
});
