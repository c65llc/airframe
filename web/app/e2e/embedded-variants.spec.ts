// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { test, expect } from "./test.ts";
import { openPanel } from "./embed-harness.ts";
import type { VscodeTheme } from "./embed-harness.ts";
import { expectNoAxeViolations, cspViolations } from "./helpers.ts";

for (const theme of ["vscode-light", "vscode-dark", "vscode-high-contrast"] satisfies VscodeTheme[]) {
  test(`populated variant controls pass axe and native CSP in ${theme}`, async ({page}) => {
    const csp = cspViolations(page); const panel = await openPanel(page, theme); await panel.goto("#/components/button/edit");
    const form = page.getByRole("form", {name: "Edit component button", exact: true});
    await form.getByRole("button", {name: "Add variant", exact: true}).click();
    await form.getByLabel("ID for variant 1", {exact: true}).fill("plain");
    await form.getByRole("button", {name: "Add variant", exact: true}).click();
    await form.getByLabel("ID for variant 2", {exact: true}).fill("accent");
    await form.getByLabel("Description for variant 2", {exact: true}).fill("Café 🐟\nالعربية");
    await form.getByLabel("button-bg for variant 2", {exact: true}).check();
    await form.getByRole("button", {name: "Preview", exact: true}).click();
    await expect(page.getByRole("region", {name: "Preview", exact: true})).toBeVisible();
    await expect(form.getByRole("button", {name: "Apply", exact: true})).toBeEnabled();
    // Save and Preview stick to the pane's foot over whatever is scrolled there: measure them where they rest, at the form's end.
    await form.evaluate((element) => element.scrollIntoView({block: "end"}));
    await expectNoAxeViolations(page); expect(panel.errors).toEqual([]); expect(csp).toEqual([]);
  });
}
