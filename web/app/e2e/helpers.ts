// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What the e2e specs share (ported from Starboard's): axe, the CSP report
// collector, opening the example, and the app's e2e hook (src/e2e-hook.ts), which exists only
// when navigator.webdriver is true, as under Playwright.

import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";

import AxeBuilder from "@axe-core/playwright";
import { expect } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

export type Files = Record<string, string>;

const repo = fileURLToPath(new URL("../../../", import.meta.url));

interface Hook {
  open(files: Files, name: string): Promise<void>;
  files(): Promise<Files | null>;
  format(files: Files): Promise<Files>;
  put(path: string, text: string): Promise<void>;
}

/** cspViolations collects the page's Content-Security-Policy reports. */
export function cspViolations(page: Page): string[] {
  const seen: string[] = [];
  page.on("console", (msg) => {
    if (/Content[- ]Security[- ]Policy|Refused to/i.test(msg.text())) seen.push(msg.text());
  });
  return seen;
}

export async function expectNoAxeViolations(page: Page): Promise<void> {
  const results = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]).analyze();
  expect(
    results.violations.map((v) => `${v.id}: ${v.nodes.map((n) => `${n.target.join(" ")} (${n.failureSummary ?? ""})`).join(", ")}`),
  ).toEqual([]);
}

/** openFolds opens every folded part of a form, once it is there: its variations, names, and each value as its file has it. */
export async function openFolds(form: Locator): Promise<void> {
  await form.waitFor();
  await form.locator("details").evaluateAll((folds) => { for (const fold of folds) (fold as HTMLDetailsElement).open = true; });
}

/**
 * toDarkTheme switches the page to the dark theme, as axe should see it:
 * with reduced motion, so no button is caught mid-transition between the
 * two themes' colours.
 */
export async function toDarkTheme(page: Page): Promise<void> {
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
}

/** The header's lint summary link, for any project. */
export const EXAMPLE_LINT = /^Lint: \d+ errors?, \d+ warnings?(, \d+ in all)?$/;

/** The example (testdata/demo)'s lint summary: the one contrast pair it fails on purpose, in light and dark. */
export const DEMO_LINT = "Lint: 2 errors, 0 warnings";

/** openExample opens testdata/consumers from the Open screen and waits for its lint. */
export async function openExample(page: Page): Promise<void> {
  await page.goto("./");
  await page.getByRole("button", { name: "Open Example Project" }).click();
  await expect(page.getByRole("link", { name: EXAMPLE_LINT })).toBeVisible({ timeout: 30_000 });
}

/** readTestdata is every file under testdata/<name>, as Files (scan.golden.json, the scanner's golden, left out). */
export function readTestdata(name: string): Files {
  const dir = join(repo, "testdata", name);
  const out: Files = {};
  for (const entry of readdirSync(dir, { recursive: true, withFileTypes: true })) {
    if (!entry.isFile()) continue;
    const path = relative(dir, join(entry.parentPath, entry.name)).split(sep).join("/");
    if (path !== "scan.golden.json") out[path] = readFileSync(join(dir, path), "utf8");
  }
  return out;
}

/**
 * openConsumers opens testdata/consumers, the scanner's fixture with
 * findings on every view by design, in a memory host, and waits for its
 * lint: the specs that need a finding, a wrapper read or a missing
 * implementation use it rather than the clean example.
 */
export async function openConsumers(page: Page): Promise<void> {
  await page.goto("./");
  await openFiles(page, readTestdata("consumers"), "consumers");
  await expect(page.getByRole("link", { name: EXAMPLE_LINT })).toBeVisible({ timeout: 30_000 });
}

async function waitForHook(page: Page): Promise<void> {
  await page.waitForFunction(() => "__airframeE2E" in globalThis);
}

/** openFiles opens files in a memory host through the e2e hook. */
export async function openFiles(page: Page, files: Files, name = "fixture"): Promise<void> {
  await waitForHook(page);
  await page.evaluate(
    ([f, n]) => (globalThis as unknown as { __airframeE2E: Hook }).__airframeE2E.open(f, n),
    [files, name] as const,
  );
}

/** hostFiles is the open memory host's files as they are now. */
export async function hostFiles(page: Page): Promise<Files> {
  await waitForHook(page);
  const files = await page.evaluate(() => (globalThis as unknown as { __airframeE2E: Hook }).__airframeE2E.files());
  if (!files) throw new Error("no memory host is open");
  return files;
}

/** coreFormat is core.format of files, run by the app's own core. */
export async function coreFormat(page: Page, files: Files): Promise<Record<string, string>> {
  await waitForHook(page);
  return page.evaluate((f) => (globalThis as unknown as { __airframeE2E: Hook }).__airframeE2E.format(f), files);
}

/** putFile changes a file of the open memory host underneath the app, as an editor or an agent would. */
export async function putFile(page: Page, path: string, text: string): Promise<void> {
  await waitForHook(page);
  await page.evaluate(
    ([p, t]) => (globalThis as unknown as { __airframeE2E: Hook }).__airframeE2E.put(p, t),
    [path, text] as const,
  );
}

/** changedPaths lists the paths whose text differs between before and after, or that only one holds. */
export function changedPaths(before: Files, after: Files): string[] {
  const all = new Set([...Object.keys(before), ...Object.keys(after)]);
  return [...all].filter((p) => before[p] !== after[p]).sort();
}
