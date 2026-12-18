// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The docs sidebar: Start, Tutorials, Guides, Rules, Reference, Blog and
// Project, in that order. Tutorials opens with its overview and lists every
// docs/tutorials page, Guides lists every docs/guides page, Rules opens with the rule
// index and lists every rule page, the retired one with its badge, and every
// synced page's "Edit page" link opens its source in the repository.

import { readdirSync } from "node:fs";
import { fileURLToPath } from "node:url";

import { expect, test, type Page } from "@playwright/test";

const docs = fileURLToPath(new URL("../../docs/", import.meta.url));
const mdNames = (dir: string) => readdirSync(`${docs}${dir}`).filter((f) => f.endsWith(".md")).map((f) => f.slice(0, -3));

/** The hrefs of the links in the sidebar group with this label. */
async function groupLinks(page: Page, label: string): Promise<string[]> {
  const group = page.locator("#starlight__sidebar details").filter({ has: page.locator("summary", { hasText: new RegExp(`^\\s*${label}\\s*$`) }) });
  await expect(group).toHaveCount(1);
  // locator("a"), not getByRole: a collapsed group's links are hidden, and still there.
  return group.locator("a").evaluateAll((links) => links.map((a) => a.getAttribute("href") ?? ""));
}

test("the sidebar's groups are Start, Use with agents, Tutorials, Guides, Rules, Reference, Blog and Project", async ({ page }) => {
  await page.goto("/start/");
  const labels = await page.locator("#starlight__sidebar details > summary").allInnerTexts();
  expect(labels.map((l) => l.trim())).toEqual(["Start", "Use with agents", "Tutorials", "Guides", "Rules", "Reference", "Blog", "Project"]);
  expect(await groupLinks(page, "Start")).toEqual(["/start/"]);
  expect(await groupLinks(page, "Use with agents")).toEqual(
    ["get-started", "command-line", "skills", "mcp", "walkthrough"].map((slug) => `/agents/${slug}/`),
  );
  expect(await groupLinks(page, "Reference")).toEqual(["/spec/", "/schemas/"]);
  expect(await groupLinks(page, "Project")).toEqual(["/releases/", "/app/", "/releasing/", "/license/"]);
});

test("Tutorials opens with the overview and lists every tutorial in docs/tutorials", async ({ page }) => {
  await page.goto("/start/");
  const links = await groupLinks(page, "Tutorials");
  expect(links[0]).toBe("/tutorials/");
  expect(links.slice(1).sort()).toEqual(mdNames("tutorials").map((n) => `/tutorials/${n}/`).sort());
});

test("Guides lists every guide in docs/guides", async ({ page }) => {
  await page.goto("/start/");
  const links = await groupLinks(page, "Guides");
  expect([...links].sort()).toEqual(mdNames("guides").map((n) => `/guides/${n}/`).sort());
});

test("Rules opens with the index and lists every rule page, the retired one badged", async ({ page }) => {
  await page.goto("/start/");
  const links = await groupLinks(page, "Rules");
  expect(links[0]).toBe("/rules/");
  expect(links.slice(1).sort()).toEqual(mdNames("rules").map((n) => `/rules/${n}/`).sort());
  const retired = page.locator('#starlight__sidebar a[href="/rules/emit-unsupported/"]');
  await expect(retired.locator(".sl-badge")).toHaveText("Retired");
});

for (const [path, source] of [
  ["/start/", "README.md"],
  ["/guides/app/", "docs/guides/app.md"],
  ["/rules/alias-cycle/", "docs/rules/alias-cycle.md"],
  ["/spec/", "docs/specs/2026-11-27-airframe-design.md"],
  ["/releasing/", "docs/releasing.md"],
] as const) {
  test(`${path}'s Edit page link opens ${source}`, async ({ page }) => {
    await page.goto(path);
    await expect(page.getByRole("link", { name: "Edit page" })).toHaveAttribute("href", `https://github.com/c65llc/airframe/edit/main/${source}`);
  });
}
