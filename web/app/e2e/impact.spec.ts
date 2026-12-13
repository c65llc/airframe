// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { expect, test } from "./test.ts";
import { cspViolations, expectNoAxeViolations, openFiles } from "./helpers.ts";

test("explores downstream reads by effective mode without changing direct usages", async ({ page }) => {
  const csp = cspViolations(page);
  await page.goto("./");
  await openFiles(page, {
    "airframe.yaml": "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, web: {light: ':root', dark: ':root[data-theme=dark]'}}\nplatforms:\n  web: {emit: css, consumers: ['web/*.css']}\n",
    "ds/a.tokens.json": JSON.stringify({
      root: { $type: "dimension", $value: { value: 4, unit: "px" } },
      gap: { $type: "dimension", $value: "{root}", $extensions: { "com.c65llc.airframe": { modes: { "appearance:dark": { value: 8, unit: "px" } } } } },
      padding: { $type: "dimension", $value: "{gap}" },
    }),
    "web/a.css": "a { padding: var(--padding); }\n",
  }, "impact");
  await page.evaluate(() => { location.hash = "#/usages/root"; });
  await expect(page.getByRole("heading", { name: "Usages of root" })).toBeVisible();
  await page.getByRole("checkbox", { name: "Show downstream impact" }).check();
  const impact = page.getByRole("region", { name: "Downstream impact" });
  await expect(impact.getByRole("heading", { name: "appearance:light", exact: true })).toBeVisible();
  await expect(impact.getByText("root → gap → padding", { exact: true })).toBeVisible();
  await expect(impact.getByText(/web · web\/a.css/)).toBeVisible();
  await expect(impact.getByText("No downstream tokens in this context.")).toBeVisible();
  await expectNoAxeViolations(page);
  expect(csp).toEqual([]);
  await page.getByRole("checkbox", { name: "Show downstream impact" }).uncheck();
  await expect(impact).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Aliased by" })).toBeVisible();
});
