// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The rule pages, the URL every finding links to (diag.DocsURL): each
// rule `airframe rules --json` lists opens at its docs URL, titled with its
// ID and showing its default severity; the retired emit-unsupported keeps
// its page, marked retired; and /rules/ lists them all by group. Needs
// bin/airframe (make build), as site-check.mjs does.

import { execFileSync } from "node:child_process";
import { fileURLToPath } from "node:url";

import { expect, test } from "@playwright/test";

const bin = process.env["AIRFRAME_BIN"] ?? fileURLToPath(new URL("../../bin/airframe", import.meta.url));
const listed: { id: string; default: string; docs: string }[] = JSON.parse(execFileSync(bin, ["rules", "--json"], { encoding: "utf8" })).rules;

test("every listed rule's docs URL opens its page, titled with its ID, showing its severity", async ({ page }) => {
  expect(listed.length).toBeGreaterThan(0);
  for (const rule of listed) {
    const url = new URL(rule.docs);
    expect(url.origin).toBe("https://airframe.uijig.com");
    const response = await page.goto(url.pathname);
    expect(response?.status(), rule.docs).toBe(200);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(rule.id);
    await expect(page.locator(".rule-meta")).toHaveAttribute("data-rule-severity", rule.default);
    await expect(page.locator(".rule-meta")).not.toHaveAttribute("data-rule-retired");
  }
});

test("a rule page's On this page list shows Why, Fix and Example", async ({ page }) => {
  for (const rule of listed) {
    await page.goto(`/rules/${rule.id}/`);
    const toc = page.getByRole("navigation", { name: "On this page" }).first();
    await expect(toc.getByRole("link"), rule.id).toHaveText(["Overview", "Why", "Fix", "Example"]);
  }
});

test("the retired emit-unsupported keeps its page, marked retired", async ({ page }) => {
  expect(listed.map((r) => r.id)).not.toContain("emit-unsupported");
  const response = await page.goto("/rules/emit-unsupported/");
  expect(response?.status()).toBe(200);
  await expect(page.locator(".rule-meta")).toHaveAttribute("data-rule-retired", "v0.5.0");
  await expect(page.locator(".rule-meta")).toContainText("retired in v0.5.0");
});

test("/rules/ lists every rule by group, with its severity and since", async ({ page }) => {
  await page.goto("/rules/");
  const headings = await page.locator(".sl-markdown-content h2").allInnerTexts();
  expect(headings).toEqual(["Loading the project", "Checks", "Building", "Import findings", "Retired"]);
  for (const rule of listed) {
    const row = page.locator("tr", { has: page.locator(`a[href="/rules/${rule.id}/"]`) });
    await expect(row).toHaveCount(1);
    await expect(row.locator("td").nth(1)).toHaveText(rule.default);
    await expect(row.locator("td").nth(2)).toHaveText(/^v\d+\.\d+\.\d+$/);
  }
});

test("a guide's link to a rule and to another guide opens the page on the site", async ({ page }) => {
  await page.goto("/guides/consumers/");
  await expect(page.locator('.sl-markdown-content a[href="/rules/fallback-literal/"]').first()).toBeVisible();
  await page.goto("/guides/reference/");
  const readme = page.locator('.sl-markdown-content a[href="/start/#install"]');
  await expect(readme).toHaveCount(1);
  await readme.click();
  await expect(page).toHaveURL(/\/start\/#install$/);
  await expect(page.locator("#install")).toBeVisible();
});
