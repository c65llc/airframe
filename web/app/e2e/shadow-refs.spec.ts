// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { expect, test } from "./test.ts";
import { cspViolations, expectNoAxeViolations, openFiles } from "./helpers.ts";

test("the shadow editor retains source property references", async ({ page }) => {
  const csp = cspViolations(page);
  const root = new URL("../../../testdata/shadow-references/", import.meta.url);
  const files = Object.fromEntries(
    ["airframe.yaml", "ds/a.tokens.json"].map((name) => [
      name,
      readFileSync(fileURLToPath(new URL(name, root)), "utf8"),
    ]),
  );
  await page.goto("./");
  await openFiles(page, files, "shadow references");
  await page.evaluate(() => { location.hash = "#/tokens/lift/edit"; });
  const value = page.locator('[id="field-$value"]');
  await expect(value).toHaveValue(/\{ink\}/);
  await expect(value).toHaveValue(/\{distance\}/);
  await expectNoAxeViolations(page);
  expect(csp).toEqual([]);
});
