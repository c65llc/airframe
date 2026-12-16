// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Extract Patterns…: from the project menu, the comps boards and the
// patterns `airframe extract` finds in one; the dialog closes when another
// project opens under it.

import { expectNoAxeViolations, openFiles, readTestdata } from "./helpers.ts";
import { expect, test } from "./test.ts";

const BOARD = `<style>
.chip { padding: 4px 10px; background: var(--accent); color: var(--gone) }
</style>
<span class="chip">One</span><span class="chip">Two</span>
`;

function withComps(boards: Record<string, string>) {
  const files = readTestdata("minimal");
  return { ...files, "airframe.yaml": `${files["airframe.yaml"]}comps: [design/*.html]\n`, ...boards };
}

async function openExtract(page: import("@playwright/test").Page, project: string) {
  await page.getByRole("banner").getByRole("button", { name: new RegExp(`^${project}`) }).click();
  await page.getByRole("menu", { name: `Project ${project}` }).getByRole("menuitem", { name: "Extract Patterns…" }).click();
  return page.getByRole("dialog", { name: "Extract Patterns" });
}

test("Extract Patterns… lists a comps board's patterns as airframe extract does, and closes when another project opens", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, withComps({ "design/board.html": BOARD, "design/empty.html": "<p>none</p>" }), "minimal");
  const dialog = await openExtract(page, "minimal");
  await expect(dialog.getByRole("combobox", { name: "Board" })).toHaveValue("design/board.html");
  const report = dialog.getByRole("region", { name: "Patterns in design/board.html" });
  await expect(report).toContainText(".chip chip, 2 uses from line 4; no component models a chip");
  await expect(report.getByRole("row", { name: /background/ })).toContainText("token accent");
  await expect(report.getByRole("row", { name: /color/ })).toContainText("not a token: --gone");
  await expect(report.getByRole("row", { name: /padding/ })).toContainText("hardcoded");
  await expectNoAxeViolations(page);

  await dialog.getByRole("combobox", { name: "Board" }).selectOption("design/empty.html");
  await expect(dialog.getByRole("region", { name: "Patterns in design/empty.html" })).toContainText("design/empty.html repeats no styled class.");
  await dialog.getByRole("button", { name: "Done" }).click();
  await expect(dialog).toBeHidden();

  await openExtract(page, "minimal");
  await expect(dialog).toBeVisible();
  await openFiles(page, readTestdata("minimal"), "other");
  await expect(dialog).toBeHidden();
});

test("Extract Patterns… says how to add comps when no board matches", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, readTestdata("minimal"), "minimal");
  const dialog = await openExtract(page, "minimal");
  await expect(dialog.getByRole("status")).toContainText("No HTML board to read: add comps: globs");
});
