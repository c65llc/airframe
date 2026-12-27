// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The tier browser and the specimen sheets: columns per appearance and
// density, the switcher, find, the readable-by-file filter, the inspector,
// a value equal to the CLI's, the specimen pickers, axe in both themes, and
// a description that tries to run code.

import { execFileSync } from "node:child_process";
import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";

import type { Locator, Page } from "@playwright/test";

import { cspViolations, expectNoAxeViolations, openConsumers, openFiles, toDarkTheme } from "./helpers.ts";
import type { Files } from "./helpers.ts";
import { expect, test } from "./test.ts";

const repo = fileURLToPath(new URL("../../../", import.meta.url));
const cli = join(repo, "bin", "airframe");

/** read loads every file under testdata/<name> as Files. */
function read(name: string): Files {
  const dir = join(repo, "testdata", name);
  const out: Files = {};
  for (const entry of readdirSync(dir, { recursive: true, withFileTypes: true })) {
    if (entry.isFile()) {
      const abs = join(entry.parentPath, entry.name);
      out[relative(dir, abs).split(sep).join("/")] = readFileSync(abs, "utf8");
    }
  }
  return out;
}

/** shownResolved is `airframe show --json`'s resolved value of token under key, for testdata/<name>. */
function shownResolved(name: string, token: string, key: string): string {
  const shown = JSON.parse(execFileSync(cli, ["--root", join(repo, "testdata", name), "show", "--json", token], { encoding: "utf8" })) as {
    values: { key: string; resolved?: string }[];
  };
  const v = shown.values.find((x) => x.key === key);
  if (!v?.resolved) throw new Error(`show ${token} has no resolved value for ${key}`);
  return v.resolved;
}

/** row is the table row of the named token. */
function row(page: Page, token: string): Locator {
  return page.locator(`tr:has(button[data-token="${token}"])`);
}

/** openTokens opens the example and waits for its tables. */
async function openTokens(page: Page): Promise<void> {
  await openConsumers(page);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Tokens");
  await expect(row(page, "surface")).toBeVisible({ timeout: 30_000 });
}

test.describe("Tokens", () => {
  test("sections by tier, with a column per appearance and density columns, each value as the CLI shows it", async ({ page }) => {
    const csp = cspViolations(page);
    await openTokens(page);
    for (const tier of ["Primitive", "Semantic", "Component"]) {
      await expect(page.getByRole("heading", { level: 2, name: tier })).toBeVisible();
    }
    const semantic = page.getByRole("table", { name: "Semantic" });
    // Two header rows: the axis groups, then one column per value.
    await expect(semantic.getByRole("columnheader", { name: "appearance" })).toBeVisible();
    await expect(semantic.getByRole("columnheader", { name: "density" })).toBeVisible();
    for (const v of ["light", "dark", "compact", "standard"]) {
      await expect(semantic.getByRole("columnheader", { name: v, exact: true })).toBeVisible();
    }
    // Groups by the path's first segment.
    await expect(page.getByRole("table", { name: "Primitive" }).getByRole("rowheader", { name: "gray", exact: true })).toBeVisible();

    // surface: light and dark side by side, each a swatch with its hex and OKLCH as text.
    const cells = row(page, "surface").getByRole("cell");
    const light = cells.nth(0);
    const dark = cells.nth(1);
    await expect(light.locator(".value__hex")).toHaveText(/^#[0-9a-f]{6}$/);
    await expect(dark.locator(".value__oklch")).toHaveText(shownResolved("consumers", "surface", "appearance:dark"));
    await expect(light.locator(".value__oklch")).toHaveText(shownResolved("consumers", "surface", "default"));
    // surface does not vary on density: its density cells say so.
    await expect(cells.nth(2)).toContainText("same in every density");
    // gap does: its density cells hold values.
    await expect(row(page, "gap").getByRole("cell").nth(2)).toHaveText(/^\d+(\.\d+)?(px|rem)$/);
    expect(csp).toEqual([]);
  });

  test("the switcher sets the build axis and the values follow it", async ({ page }) => {
    await page.goto("./");
    await openFiles(page, read("apple"), "apple");
    await expect(row(page, "accent")).toBeVisible({ timeout: 30_000 });
    const lightOklch = row(page, "accent").getByRole("cell").nth(0).locator(".value__oklch");
    await expect(lightOklch).toHaveText(shownResolved("apple", "accent", "default"));
    const app = page.getByRole("group", { name: "Build and accent" }).getByRole("combobox", { name: "app" });
    await expect(app).toHaveValue("notes");
    await app.selectOption("tasks");
    await expect(lightOklch).toHaveText(shownResolved("apple", "accent", "app:tasks"));
    await expect(lightOklch).not.toHaveText(shownResolved("apple", "accent", "default"));
  });

  test("find keeps the core's hits", async ({ page }) => {
    await openTokens(page);
    const search = page.getByRole("search", { name: "Find tokens" });
    await search.getByRole("searchbox", { name: "Find" }).fill("surface");
    await search.getByRole("searchbox", { name: "Find" }).press("Enter");
    await expect(page.getByRole("status").filter({ hasText: "match" })).toHaveText(/\d+ tokens? matche?s? “surface”\./);
    await expect(row(page, "surface")).toBeVisible();
    await expect(row(page, "gray-50")).toHaveCount(0);
    // Clearing the search shows every token again.
    await search.getByRole("searchbox", { name: "Find" }).fill("");
    await search.getByRole("searchbox", { name: "Find" }).press("Enter");
    await expect(row(page, "gray-50")).toBeVisible();
  });

  test("readable by file keeps what the file may read, and says why", async ({ page }) => {
    await openTokens(page);
    const form = page.getByRole("form", { name: "Readable by file" });
    await form.getByRole("textbox", { name: "Readable by file" }).fill("web/src/page.tsx");
    await form.getByRole("button", { name: "Check" }).click();
    await expect(page.getByRole("status").filter({ hasText: "may be read by" })).toContainText(/\d+ of \d+ tokens may be read by web\/src\/page\.tsx/);
    await expect(row(page, "surface").locator(".tokens__why")).toContainText("May read");
    await expect(row(page, "button-bg")).toHaveCount(0);
    await page.getByRole("checkbox", { name: "Show only the tokens it may read" }).uncheck();
    await expect(row(page, "button-bg").locator(".tokens__why")).toContainText(/May not read: component button: owners .* do not match web\/src\/page\.tsx/);
  });

  test("a row opens the inspector: mode keys with alias chains, emitted names, usages and edit", async ({ page }) => {
    await openTokens(page);
    await row(page, "surface").getByRole("button", { name: "surface" }).click();
    const inspector = page.getByRole("complementary", { name: "surface" });
    await expect(inspector).toBeVisible();
    await expect(inspector.getByRole("heading", { name: "surface" })).toBeFocused();
    const keys = inspector.getByRole("table", { name: /in each mode/ });
    await expect(keys.getByRole("row", { name: /^Dark/ })).toContainText("surface → gray-900");
    await expect(keys.getByRole("row", { name: /^Base/ })).toContainText(shownResolved("consumers", "surface", "default"));
    const names = inspector.getByRole("table", { name: /names each platform/ });
    await expect(names).toContainText("--surface");
    await expect(inspector.getByRole("link", { name: "Usages of surface" })).toHaveAttribute("href", "#/usages/surface");
    await expect(inspector.getByRole("link", { name: "Edit surface" })).toHaveAttribute("href", "#/tokens/surface/edit");
    await expectNoAxeViolations(page);
    await page.keyboard.press("Escape");
    await expect(inspector).toHaveCount(0);
    await expect(row(page, "surface").getByRole("button", { name: "surface" })).toBeFocused();
    // Edit leads to the token's edit page.
    await row(page, "surface").getByRole("button", { name: "surface" }).click();
    await page.getByRole("link", { name: "Edit surface" }).click();
    await expect(page).toHaveURL(/#\/tokens\/surface\/edit$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Edit token surface");
  });

  test("axe finds nothing in either theme", async ({ page }) => {
    await openTokens(page);
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);
  });

  test("a description is text: markup in it is shown, never run", async ({ page }) => {
    const dialogs: string[] = [];
    page.on("dialog", (d) => {
      dialogs.push(d.message());
      void d.dismiss();
    });
    const files = read("consumers");
    const name = "design-system/tokens/semantic.tokens.json";
    const evil = "<img src=x onerror=alert(1)>";
    const doc = JSON.parse(files[name] ?? "") as Record<string, Record<string, unknown>>;
    if (!doc["surface"]) throw new Error("no surface");
    doc["surface"]["$description"] = evil;
    files[name] = JSON.stringify(doc, null, 2) + "\n";
    await page.goto("./");
    await openFiles(page, files, "untrusted");
    await expect(row(page, "surface")).toBeVisible({ timeout: 30_000 });
    await expect(row(page, "surface").locator(".tokens__description")).toHaveText(evil);
    await row(page, "surface").getByRole("button", { name: "surface" }).click();
    await expect(page.getByRole("complementary", { name: "surface" }).getByText(evil)).toBeVisible();
    expect(await page.locator('main img[src="x"]').count()).toBe(0);
    await page.waitForTimeout(250); // an image error would fire by now
    expect(dialogs).toEqual([]);
  });
});

test.describe("Specimen", () => {
  test("draws the core's sheet, with a sheet picker, sanitised and axe-clean in both themes", async ({ page }) => {
    const csp = cspViolations(page);
    await openConsumers(page);
    await page.evaluate(() => {
      location.hash = "#/specimen";
    });
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Specimen");
    const sheet = page.locator(".specimen__sheet svg");
    await expect(sheet).toHaveAttribute("aria-label", "Colours sheet");
    await expect(sheet.locator("text").first()).toHaveText("design-system · colors");
    // A project that does not fan out has no variant picker.
    await expect(page.getByRole("combobox", { name: "Variant" })).toHaveCount(0);
    await page.getByRole("combobox", { name: "Sheet" }).selectOption("spacing");
    await expect(sheet).toHaveAttribute("aria-label", "Spacing sheet");
    await expect(sheet.locator("script, foreignObject")).toHaveCount(0);
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);
    expect(csp).toEqual([]);
  });

  test("a project that fans out picks its variant", async ({ page }) => {
    await page.goto("./");
    await openFiles(page, read("apple"), "apple");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Tokens");
    await page.evaluate(() => {
      location.hash = "#/specimen";
    });
    const variant = page.getByRole("combobox", { name: "Variant" });
    await expect(variant).toHaveValue("notes");
    const sheet = page.locator(".specimen__sheet svg");
    await expect(sheet.locator("title")).toHaveText(/app=notes/);
    await variant.selectOption("tasks");
    await expect(sheet).toHaveAttribute("aria-label", "Colours sheet, tasks");
    await expect(sheet.locator("title")).toHaveText(/app=tasks/);
  });
});

test("mobile view selector clears the token tier filter directly", async ({ page }) => {
  await openConsumers(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.evaluate(() => { location.hash = "#/tokens?in=primitive"; });
  const view = page.getByRole("combobox", { name: "Project view", exact: true });
  await expect(view).toHaveValue("");
  await view.selectOption("Tokens");
  await expect(page).toHaveURL(/#\/tokens$/);
  await expect(view).toHaveValue("Tokens");
});
