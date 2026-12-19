// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { readFileSync } from "node:fs";

import { cspViolations, EXAMPLE_LINT, expectNoAxeViolations, openFiles, putFile } from "./helpers.ts";
import { expect, test } from "./test.ts";

const fixture = new URL("../../../internal/selftest/fixtures/flag/figma-drift/", import.meta.url);
const snapshot = "snapshot/Primitives/Value.tokens.json";

test("configured native Figma drift appears in lint and clears when the snapshot changes", async ({ page }) => {
  const files = Object.fromEntries(
    ["airframe.yaml", "design-system/a.tokens.json", snapshot].map((path) => [path, readFileSync(new URL(path, fixture), "utf8")]),
  );
  const csp = cspViolations(page);
  await page.goto("./");
  await openFiles(page, files, "figma-drift");
  await page.getByRole("link", { name: EXAMPLE_LINT }).click();
  const rule = page.getByRole("link", { name: "Rule figma-drift" });
  await expect(rule).toHaveAttribute("href", "https://airframe.uijig.com/rules/figma-drift/");
  const finding = page.getByRole("listitem").filter({ has: rule });
  await expect(finding).toContainText("warning");
  await expect(finding).toContainText(snapshot);
  await expect(finding.getByRole("link", { name: "Token gap" })).toBeVisible();
  await expectNoAxeViolations(page);

  const changed = files[snapshot]?.replace('"$value":5', '"$value":4');
  if (!changed || changed === files[snapshot]) throw new Error("the fixture no longer has the drifted variable");
  await putFile(page, snapshot, changed);
  // Folder hosts check their stamps when the app returns to the foreground.
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await expect(rule).toHaveCount(0);
  expect(csp).toEqual([]);
});


test("the scoped desktop watcher relints a changed Figma snapshot", async ({ page }) => {
  const files = Object.fromEntries(
    ["airframe.yaml", "design-system/a.tokens.json", snapshot].map((path) => [path, readFileSync(new URL(path, fixture), "utf8")]),
  );
  const csp = cspViolations(page);
  await page.goto("./");
  await page.waitForFunction(() => "__airframeE2E" in globalThis);
  type DesktopHook = {
    desktopOpen(files: Record<string, string>, name: string): Promise<void>;
    desktopChange(path: string, text: string): void;
  };
  await page.evaluate((initial) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopOpen(initial, "figma-drift"), files);
  await page.getByRole("link", { name: EXAMPLE_LINT }).click();
  const rule = page.getByRole("link", { name: "Rule figma-drift" });
  await expect(rule).toBeVisible();
  const changed = files[snapshot]?.replace('"$value":5', '"$value":4');
  if (!changed || changed === files[snapshot]) throw new Error("the fixture no longer has the drifted variable");
  await page.evaluate(([path, text]) => (globalThis as unknown as { __airframeE2E: DesktopHook }).__airframeE2E.desktopChange(path, text), [snapshot, changed] as const);
  await expect(rule).toHaveCount(0);
  expect(csp).toEqual([]);
});
