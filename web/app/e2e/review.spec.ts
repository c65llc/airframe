// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { readFileSync } from "node:fs";
import { expect, test } from "./test.ts";
import { cspViolations, expectNoAxeViolations, openExample } from "./helpers.ts";

test("downloads complete review evidence with comparison provenance", async ({ page }) => {
  const csp = cspViolations(page);
  await openExample(page);
  await page.evaluate(() => { location.hash = "#/diff"; });
  const report = {
    version: 1, from: { ref: "main", commit: "abc1234" }, to: { workingTree: true },
    added: [], removed: [], renamed: [],
    changed: [{ name: "accent", changes: [{ kind: "value", context: "appearance:dark", before: { value: "red" }, after: { value: "blue" } }] }],
  };
  await page.getByLabel("Import a diff JSON…").setInputFiles({ name: "comparison.json", mimeType: "application/json", buffer: Buffer.from(JSON.stringify(report)) });
  await expect(page.getByRole("button", { name: "Download review notes" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Prepare PR request" })).toHaveCount(0);
  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download review notes" }).click();
  const file = await download;
  expect(file.suggestedFilename()).toBe("airframe-review.md");
  const path = await file.path();
  expect(path).not.toBeNull();
  if (path === null) throw new Error("The review download did not produce a file.");
  const text = readFileSync(path, "utf8");
  expect(text).toContain('"name": "comparison.json"');
  expect(text).toContain('"commit": "abc1234"');
  expect(text).toContain("appearance:dark");
  expect(text).toContain("Current open project lint:");
  await expectNoAxeViolations(page);
  expect(csp).toEqual([]);
});
