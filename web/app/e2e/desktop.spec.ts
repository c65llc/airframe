// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The desktop app's path, in a plain browser (ported from Gantry's desktop
// spec): the real desktop host and its guards over a stand-in for the Rust
// side (src/e2e-desktop.ts). A project opens through it, an edit saves
// through its write, an outside edit in the project's scope is checked and
// linted again as soon as the watcher reports it (one outside the scope is
// not), and Diff compares two git refs, or a ref and the working tree.

import { readFile } from "node:fs/promises";

import type { Page } from "@playwright/test";

import { cspViolations, EXAMPLE_LINT, expectNoAxeViolations, readTestdata } from "./helpers.ts";
import { expect, test } from "./test.ts";

type Files = Record<string, string>;

interface DesktopHook {
  desktopOpen(files: Files, name: string, refs?: Record<string, Files>): Promise<void>;
  desktopChange(path: string, text: string): void;
  desktopText(path: string): string | null;
  desktopCalls(): string[];
}

const hook = (page: Page) => page.waitForFunction(() => "__airframeE2E" in globalThis);

async function desktopOpen(page: Page, refs: Record<string, Files> = {}): Promise<void> {
  await page.goto("./");
  await hook(page);
  const files = readTestdata("consumers");
  await page.evaluate(
    ([f, r]) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopOpen(f, "consumers", r),
    [files, refs] as const,
  );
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
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved: wrote \d+ files\. Undo$/);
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

test.describe("Desktop token matrix", () => {
  test("filters the matrix, restores empty mode columns, and opens a token from its swatch", async ({ page }) => {
    const csp = cspViolations(page);
    await page.emulateMedia({ colorScheme: "light" });
    await desktopOpen(page);
    const search = page.getByRole("searchbox", { name: "Find" });
    await search.fill("surface");
    await search.press("Enter");
    await expect(page.getByText(/Showing \d+ of \d+ tokens/)).toBeVisible();
    await expect(page.getByRole("columnheader", { name: "compact", exact: true })).toHaveCount(0);
    await page.getByRole("checkbox", { name: "Show every mode column" }).check();
    await expect(page.getByRole("columnheader", { name: "compact", exact: true }).first()).toBeVisible();
    await page.locator('tr:has(button[data-token="surface"]) .swatch').first().click();
    await expect(page.getByRole("complementary", { name: "surface" })).toBeVisible();
    await expect(page.getByRole("slider", { name: "Lightness" })).toBeVisible();
    await expect(page.getByRole("link", { name: /reads of surface/ })).toBeVisible();
    await expectNoAxeViolations(page);
    expect(csp).toEqual([]);
  });

  test("stages an alias-aware contrast repair and only writes after an explicit save", async ({ page }) => {
    await page.emulateMedia({ colorScheme: "light" });
    await page.goto("./");
    await hook(page);
    const files = readTestdata("consumers");
    files["design-system/invariants.yaml"] = "- {id: accent-on-surface, kind: contrast, fg: accent, bg: surface, min: 7}\n";
    await page.evaluate(
      (input) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopOpen(input, "repair"),
      files,
    );
    const row = page.locator('tr:has(button[data-token="accent"])');
    await expect(row).toContainText(/fail/i, { timeout: 30_000 });
    const token = row.getByRole("button", { name: "accent", exact: true });
    await token.click();
    await expect(token).toHaveAttribute("aria-expanded", "true");
    await expectNoAxeViolations(page);
    await page.getByRole("button", { name: "Apply Suggested Fix" }).click();
    await expect(page.getByRole("group", { name: "Alias edit choices" })).toBeVisible();
    await page.getByRole("button", { name: "Update target blue-500" }).click();
    await expect(page.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
    await page.getByRole("button", { name: "Preview Diff" }).click();
    await expect(page.getByRole("dialog", { name: "Colour change preview" })).toBeVisible();
    expect(await calls(page)).not.toContain("write");
    await page.getByRole("button", { name: "Close Preview" }).click();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(row).toContainText("AAA");
    await expect.poll(async () => await calls(page)).toContain("write");
    expect(await text(page, SEMANTIC)).toContain("{blue.500}");
  });
});

test("keeps an unauthored contrast repair in its selected appearance after a slider edit", async ({ page }) => {
  await page.goto("./");
  await hook(page);
  const files = readTestdata("consumers");
  files["design-system/invariants.yaml"] = "- {id: blue-on-surface, kind: contrast, fg: blue-500, bg: surface, min: 4.5, forEach: [appearance]}\n";
  await page.evaluate(
    (input) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopOpen(input, "repair"),
    files,
  );
  // The badge sets the context it measured apart from the level reached.
  await expect(page.locator('tr:has(button[data-token="blue-500"]) .tokens__guard')).toHaveText(/ Fail · Dark$/i);
  await page.getByRole("button", { name: "blue-500", exact: true }).click();
  await page.getByRole("button", { name: "Apply Suggested Fix" }).click();
  await expect(page.getByRole("combobox", { name: "Colour context" })).toHaveValue("appearance:dark");
  const lightness = page.getByRole("spinbutton", { name: "Lightness, exactly" });
  await lightness.fill((Number(await lightness.inputValue()) + 0.01).toFixed(3));
  const save = page.getByRole("button", { name: "Save", exact: true });
  await expect(save).toBeEnabled();
  await save.click();
  await expect.poll(() => text(page, "design-system/tokens/primitive.tokens.json")).toContain('"appearance:dark"');
});

test.describe("Desktop design workbench", () => {
  test("authors a mode value with a chip instead of raw JSON", async ({ page }) => {
    await desktopOpen(page);
    await page.evaluate(() => { location.hash = "#/modes"; });
    await page.getByRole("button", { name: "Edit density", exact: true }).click();
    await page.getByRole("textbox", { name: "New value" }).fill("comfortable");
    await page.getByRole("button", { name: "Add value" }).click();
    await expect(page.getByRole("button", { name: "Remove comfortable" })).toBeVisible();
    await page.getByRole("button", { name: "Preview Diff", exact: true }).click();
    await expect(page.getByRole("dialog", { name: "Preview axis density" })).toBeVisible();
    await page.getByRole("button", { name: "Close Preview" }).click();
    await expect(page.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
    expect(await calls(page)).not.toContain("write");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect.poll(() => text(page, "airframe.yaml")).toContain("comfortable");
  });

  test("retains component inventory edits when switching through runtime and properties", async ({ page }) => {
    await desktopOpen(page);
    await page.evaluate(() => { location.hash = "#/components/button/edit"; });
    await expect(page.getByRole("list", { name: "Owned tokens" })).toContainText("button-bg");
    await page.getByRole("button", { name: "Inventory & Ownership" }).click();
    const noun = page.getByRole("textbox", { name: "Noun", exact: true });
    await noun.fill("App button");
    await page.getByRole("button", { name: "Runtime Contract" }).click();
    await expect(page.getByRole("heading", { name: "Runtime contract" })).toBeVisible();
    await page.getByRole("button", { name: "Properties" }).click();
    await page.getByRole("list", { name: "Owned tokens" }).getByRole("button", { name: "button-bg", exact: true }).click();
    const tokenEditor = page.getByRole("form", { name: "Edit token button-bg" });
    await tokenEditor.getByRole("textbox", { name: /^Description/ }).fill("Saved by the visible token editor");
    await page.keyboard.press("ControlOrMeta+s");
    await expect.poll(() => text(page, "design-system/tokens/component.tokens.json")).toContain("Saved by the visible token editor");
    expect(await text(page, "design-system/components/button.yaml")).not.toContain("App button");
    await page.getByRole("button", { name: "Inventory & Ownership" }).click();
    await expect(noun).toHaveValue("App button");
  });

  test("exports SVG, PNG and PDF from the real specimen sheet with no CSP violation", async ({ page }) => {
    const csp = cspViolations(page);
    await desktopOpen(page);
    await page.evaluate(() => { location.hash = "#/specimen"; });
    await expect(page.getByRole("img", { name: "Colours sheet" })).toBeVisible();
    await page.getByRole("combobox", { name: "Zoom" }).selectOption("actual");
    await page.getByRole("combobox", { name: "Backdrop" }).selectOption("light");
    await expect(page.locator(".specimen__sheet")).toHaveAttribute("data-zoom", "actual");
    await expect(page.locator(".specimen__sheet")).toHaveAttribute("data-backdrop", "light");
    for (const [format, magic] of [["SVG", "<svg"], ["PNG", "89504e47"], ["PDF", "%PDF"]] as const) {
      const downloaded = page.waitForEvent("download");
      await page.getByRole("button", { name: `Export ${format}` }).click();
      const download = await downloaded;
      const path = await download.path();
      const bytes = await readFile(path);
      expect(bytes.subarray(0, 4).toString(format === "PNG" ? "hex" : "utf8")).toBe(magic);
    }
    expect(csp).toEqual([]);
  });
});

test.describe("Compare git refs", () => {
  test("diffs two refs, and a ref against the working tree, read through Rust's git", async ({ page }) => {
    const main = readTestdata("consumers");
    const v1 = { ...main, [SEMANTIC]: (main[SEMANTIC] ?? "").replace('"{blue.500}"', '"{gray.900}"') };
    await desktopOpen(page, { "refs/heads/main": main, "refs/tags/v1": v1 });
    await page.evaluate(() => {
      location.hash = "#/diff";
    });
    const form = page.getByRole("form", { name: "Compare git refs" });
    await expect(form.getByLabel("Base")).toHaveValue("refs/heads/main");
    await form.getByLabel("Head").selectOption({ label: "v1" });
    await form.getByRole("button", { name: "Compare" }).click();
    await expect(page.getByRole("status").filter({ hasText: "From main to v1:" })).toContainText("2 changed");
    // accent, and button-bg, its alias.
    await expect(page.getByRole("heading", { name: "accent" })).toBeVisible();
    await expect(page.getByText("Propagated via alias · accent")).toBeVisible();
    // A ref against the working tree, which follows the project.
    await form.getByLabel("Base").selectOption({ label: "v1" });
    await form.getByLabel("Head").selectOption({ label: "Working tree" });
    await form.getByRole("button", { name: "Compare" }).click();
    await expect(page.getByRole("status").filter({ hasText: "From v1 to the working tree:" })).toContainText("2 changed");
    const sent = await calls(page);
    expect(sent).toContain("git_refs");
    expect(sent).toContain("git_list");
    expect(sent).toContain("git_read");
  });

  test("the PWA says comparing refs is the CLI's or the desktop app's", async ({ page }) => {
    await page.goto("./");
    await page.getByRole("button", { name: "Open Example Project" }).click();
    await expect(page.getByRole("link", { name: EXAMPLE_LINT })).toBeVisible({ timeout: 30_000 });
    await page.evaluate(() => {
      location.hash = "#/diff";
    });
    await expect(page.getByRole("form", { name: "Compare git refs" })).toHaveCount(0);
    await expect(page.getByRole("main")).toContainText("or the desktop app's");
  });
});
