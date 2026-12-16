// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Declare Starboard Widget…: from the project menu, the Starboard
// project's widgets and the tokens one mints; the dialog closes when
// another project opens under it, so nothing of the old project is
// declared into the new one.

import { expectNoAxeViolations, hostFiles, openFiles, readTestdata } from "./helpers.ts";
import { expect, test } from "./test.ts";

const STARBOARD = {
  "starboard.yaml": "version: 1\n",
  "docs/flows/screens.yaml": "widgets:\n  card:\n    title: Card\n    layout: [{region: box, kind: section, style: {surface: surface}}]\n",
};

test("Declare Starboard Widget… declares a widget's tokens, and closes when another project opens", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, { ...readTestdata("minimal"), ...STARBOARD }, "minimal");
  await page.getByRole("banner").getByRole("button", { name: /^minimal/ }).click();
  await page.getByRole("menu", { name: "Project minimal" }).getByRole("menuitem", { name: "Declare Starboard Widget…" }).click();
  const dialog = page.getByRole("dialog", { name: "Declare Starboard Widget" });
  await expect(dialog.getByRole("combobox", { name: "Widget" })).toHaveValue("card");
  await expect(dialog.getByRole("status")).toContainText("design-system/widgets/card.tokens.json");
  await expectNoAxeViolations(page);
  await dialog.getByRole("button", { name: "Declare Widget" }).click();
  await expect(dialog).toBeHidden();
  expect(Object.keys(await hostFiles(page))).toContain("design-system/widgets/card.tokens.json");

  await page.getByRole("banner").getByRole("button", { name: /^minimal/ }).click();
  await page.getByRole("menu", { name: "Project minimal" }).getByRole("menuitem", { name: "Declare Starboard Widget…" }).click();
  await expect(dialog).toBeVisible();
  await openFiles(page, readTestdata("minimal"), "other");
  await expect(dialog).toBeHidden();
});
