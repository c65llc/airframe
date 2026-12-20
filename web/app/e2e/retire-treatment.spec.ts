// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Retire Treatment…: from the project menu, the uses lint will report,
// then retired.yaml written to the memory host, byte for byte what
// `airframe retire --treatment` writes.

import { execFileSync } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { expectNoAxeViolations, hostFiles, openConsumers, openFiles } from "./helpers.ts";
import { expect, test } from "./test.ts";

const repo = fileURLToPath(new URL("../../../", import.meta.url));
const cli = join(repo, "bin", "airframe");
const FILE = "design-system/retired.yaml";

test("Retire Treatment… writes what airframe retire --treatment writes", async ({ page }) => {
  await openConsumers(page);
  await page.getByRole("banner").getByRole("button", { name: /^consumers/ }).click();
  await page.getByRole("menu", { name: "Project consumers" }).getByRole("menuitem", { name: "Retire Treatment…" }).click();
  const dialog = page.getByRole("dialog", { name: "Retire Treatment" });
  await dialog.getByRole("textbox", { name: "Id" }).fill("hairline-shadow");
  const addSpelling = dialog.getByRole("button", { name: "Add Spelling" });
  const beforePreview = await addSpelling.boundingBox();
  if (!beforePreview) throw new Error("Add Spelling is missing before the preview");
  await dialog.getByRole("textbox", { name: "Spelling 1 pattern" }).fill("0 0 0 1px");
  await expect(dialog.getByRole("status")).toContainText("(retired-used)");
  const afterPreview = await addSpelling.boundingBox();
  if (!afterPreview) throw new Error("Add Spelling is missing after the preview");
  expect(Math.abs(afterPreview.y - beforePreview.y)).toBeLessThan(1);
  await addSpelling.click();
  await dialog.getByRole("combobox", { name: "Spelling 2 adapter" }).selectOption("swift");
  await dialog.getByRole("textbox", { name: "Spelling 2 pattern" }).fill("\\.shadow\\(");
  await dialog.getByRole("textbox", { name: /^Ruling/ }).fill("@ruling:x");
  await expect(dialog.getByRole("status")).toContainText("(retired-used)");
  await expectNoAxeViolations(page);
  await dialog.getByRole("button", { name: "Retire Treatment" }).click();
  await expect(dialog).toBeHidden();

  const root = mkdtempSync(join(tmpdir(), "airframe-e2e-"));
  try {
    const dir = join(root, "consumers");
    cpSync(join(repo, "testdata", "consumers"), dir, { recursive: true });
    execFileSync(cli, ["--root", dir, "retire", "--treatment", "hairline-shadow", "--spelling", "css=0 0 0 1px", "--spelling", "swift=\\.shadow\\(", "--ruling", "@ruling:x"]);
    expect((await hostFiles(page))[FILE]).toBe(readFileSync(join(dir, FILE), "utf8"));
  } finally {
    rmSync(root, { recursive: true, force: true });
  }

  // Retiring it again is refused, and nothing can be written.
  await page.getByRole("banner").getByRole("button", { name: /^consumers/ }).click();
  await page.getByRole("menu", { name: "Project consumers" }).getByRole("menuitem", { name: "Retire Treatment…" }).click();
  await dialog.getByRole("textbox", { name: "Id" }).fill("hairline-shadow");
  await dialog.getByRole("textbox", { name: "Spelling 1 pattern" }).fill("x");
  await expect(dialog.getByRole("alert")).toContainText("treatment hairline-shadow is already retired");
  await expect(dialog.getByRole("button", { name: "Retire Treatment" })).toBeDisabled();

  // Another project opening under the dialog closes it.
  await openFiles(page, await hostFiles(page), "other");
  await expect(dialog).toBeHidden();
});
