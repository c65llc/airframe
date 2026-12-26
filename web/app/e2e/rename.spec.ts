// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Rename Token…: from a token's inspector, the plan `airframe rename`
// makes, then the rename written to the memory host, byte for byte what
// the CLI writes; manual items wait for the person's say-so.

import { execFileSync } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, readdirSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";

import { changedPaths, expectNoAxeViolations, hostFiles, openConsumers, openFiles } from "./helpers.ts";
import type { Files } from "./helpers.ts";
import { expect, test } from "./test.ts";

const repo = fileURLToPath(new URL("../../../", import.meta.url));
const cli = join(repo, "bin", "airframe");

/** cliRename is the files `airframe rename old new` leaves in a copy of testdata/consumers. */
function cliRename(old: string, newName: string): Files {
  const root = mkdtempSync(join(tmpdir(), "airframe-e2e-"));
  try {
    const dir = join(root, "consumers");
    cpSync(join(repo, "testdata", "consumers"), dir, { recursive: true });
    execFileSync(cli, ["--root", dir, "rename", old, newName], { encoding: "utf8" });
    return readTree(dir);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}

/** readTree is every file under dir, as Files. */
function readTree(dir: string): Files {
  const out: Files = {};
  for (const entry of readdirSync(dir, { recursive: true, withFileTypes: true })) {
    if (!entry.isFile()) continue;
    const abs = join(entry.parentPath, entry.name);
    out[relative(dir, abs).split(sep).join("/")] = readFileSync(abs, "utf8");
  }
  return out;
}

test("Rename… in the inspector writes what airframe rename writes", async ({ page }) => {
  await openConsumers(page);
  const before = await hostFiles(page);
  await page.evaluate(() => (location.hash = "#/tokens/gap"));
  const inspector = page.getByRole("complementary", { name: "gap" });
  await inspector.getByRole("button", { name: "Rename… gap" }).click();
  const dialog = page.getByRole("dialog", { name: "Rename gap" });
  await dialog.getByRole("textbox", { name: "New name" }).fill("spacing");
  await expect(dialog.getByRole("status")).toContainText("gap → spacing:");
  await expect(dialog.getByRole("status")).toContainText("outputs included");
  await expectNoAxeViolations(page);
  await dialog.getByRole("button", { name: "Rename" }).click();
  await expect(dialog).toBeHidden();
  await expect(page.getByRole("complementary", { name: "spacing" })).toBeVisible();

  const after = await hostFiles(page);
  const want = cliRename("gap", "spacing");
  const changed = changedPaths(before, after);
  expect(changed.length).toBeGreaterThan(2);
  for (const p of changed) expect(after[p], p).toBe(want[p]);
});

test("a rename with references to finish by hand waits for the checkbox", async ({ page }) => {
  await openConsumers(page);
  const before = await hostFiles(page);
  await page.evaluate(() => (location.hash = "#/tokens/space-2"));
  await page.getByRole("complementary", { name: "space-2" }).getByRole("button", { name: "Rename… space-2" }).click();
  const dialog = page.getByRole("dialog", { name: "Rename space-2" });
  await dialog.getByRole("textbox", { name: "New name" }).fill("space-two");
  await expect(dialog.getByRole("status")).toContainText("to finish by hand");
  const rename = dialog.getByRole("button", { name: "Rename" });
  await expect(rename).toBeDisabled();
  await dialog.getByRole("checkbox", { name: "Rename anyway, and finish these by hand" }).check();
  await rename.click();
  await expect(dialog).toBeHidden();
  const after = await hostFiles(page);
  expect(after["airframe.yaml"]).toContain("small: space-two");
  expect(changedPaths(before, after).length).toBeGreaterThan(0);

  // A refused name says why and offers nothing to write.
  await page.getByRole("complementary", { name: "space-two" }).getByRole("button", { name: "Rename… space-two" }).click();
  const again = page.getByRole("dialog", { name: "Rename space-two" });
  await again.getByRole("textbox", { name: "New name" }).fill("hairline");
  await expect(again.getByRole("alert")).toHaveText("token hairline already exists");
  await expect(again.getByRole("button", { name: "Rename" })).toBeDisabled();
  await again.getByRole("button", { name: "Cancel" }).click();
  await expect(again).toBeHidden();

  // Another project opening under the dialog closes it: the token was the old project's.
  await page.getByRole("complementary", { name: "space-two" }).getByRole("button", { name: "Rename… space-two" }).click();
  await expect(again).toBeVisible();
  await openFiles(page, before, "other");
  await expect(again).toBeHidden();
});

test("a rename in a view-only folder opens the renamed token, waiting for download", async ({ page }) => {
  const temporary = mkdtempSync(join(tmpdir(), "airframe-rename-view-only-"));
  const folder = join(temporary, "consumers");
  try {
    cpSync(fileURLToPath(new URL("../../../testdata/consumers", import.meta.url)), folder, { recursive: true });
    await page.addInitScript(() => {
      delete (window as unknown as Record<string, unknown>)["showDirectoryPicker"];
    });
    await page.goto("./");
    await page.locator('main.start input[type="file"]').setInputFiles(folder);
    await expect(page.getByRole("banner")).toContainText("View only");
    await page.evaluate(() => (location.hash = "#/tokens/gap"));
    await page.getByRole("complementary", { name: "gap" }).getByRole("button", { name: "Rename… gap" }).click();
    const dialog = page.getByRole("dialog", { name: "Rename gap" });
    await dialog.getByRole("textbox", { name: "New name" }).fill("spacing");
    await expect(dialog.getByRole("status")).toContainText("gap → spacing:");
    await dialog.getByRole("button", { name: "Rename" }).click();
    await expect(dialog).toBeHidden();
    await expect(page).toHaveURL(/#\/tokens\/spacing$/);
    await expect(page.getByRole("complementary", { name: "spacing" })).toBeVisible();
  } finally {
    rmSync(temporary, { recursive: true, force: true });
  }
});

test("a rename lists where it writes and the Gantry rulings it leaves", async ({ page }) => {
  const token = (value: number, tier: string) => ({ $type: "dimension", $value: { value, unit: "px" }, $extensions: { "com.c65llc.airframe": { tier } } });
  const ruling = "docs/design/rulings/card.md";
  const words = "---\nid: card\n---\n\nCards sit @token:gap apart, never @token:gap-lg.\n";
  await page.goto("./");
  await openFiles(page, {
    "airframe.yaml": 'version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css], out: {css: generated/tokens.css}}\n',
    "ds/tokens/space.tokens.json": JSON.stringify({ gap: token(8, "primitive"), "gap-lg": token(16, "primitive") }, null, 2),
    [ruling]: words,
  });
  await page.evaluate(() => (location.hash = "#/tokens/gap"));
  await page.getByRole("button", { name: "Rename… gap", exact: true }).click();
  const dialog = page.getByRole("dialog", { name: "Rename gap" });
  await dialog.getByRole("textbox", { name: "New name" }).fill("spacing");
  await expect(dialog.getByText("Not updated: a Gantry ruling cites gap.")).toBeVisible();
  await expect(dialog.getByRole("listitem").filter({ hasText: "docs/design/rulings/card.md:5" })).toBeVisible();
  await expect(dialog.getByText(/Replace @token:gap with @token:spacing/)).toBeVisible();
  await dialog.getByText("Where it changes").click();
  await expect(dialog.getByRole("listitem").filter({ hasText: "ds/tokens/space.tokens.json" })).toBeVisible();
  await expectNoAxeViolations(page);
  await dialog.getByRole("button", { name: "Rename", exact: true }).click();
  await expect(page.getByText(/Next: amend 1 Gantry ruling that still cites gap \(card\)/)).toBeVisible();
  expect((await hostFiles(page))[ruling]).toBe(words);
});
