// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Review Focus 2, a large project: about 600 tokens and 2,000 consumer
// files open in under 5 s, and the main thread never blocks for more than
// 200 ms meanwhile (every core call runs in the worker). The Tokens view
// (its two values calls) and the Components view are timed too. Chromium
// only: it is the browser with the Long Tasks API, and the timings are the
// app's, not the browser's.

import type { Page } from "@playwright/test";

import { openFiles } from "./helpers.ts";
import { largeProject } from "./perf-fixture.ts";
import { expect, test } from "./test.ts";

const OPEN_MS = 5_000;
const VIEW_MS = 5_000;
const LONG_TASK_MS = 200;

/** watchLongTasks records every main-thread task longer than 50 ms, from before the app runs. */
async function watchLongTasks(page: Page): Promise<void> {
  await page.addInitScript(() => {
    const seen: number[] = [];
    (globalThis as unknown as { __longTasks: number[] }).__longTasks = seen;
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) seen.push(Math.round(e.duration));
    }).observe({ type: "longtask", buffered: true });
  });
}

async function longTasks(page: Page): Promise<number[]> {
  return page.evaluate(() => [...(globalThis as unknown as { __longTasks: number[] }).__longTasks]);
}

test.describe("A large project", { tag: "@performance" }, () => {
  test.skip(({ browserName }) => browserName !== "chromium", "the Long Tasks API is Chromium's");
  test.setTimeout(120_000);

  test("opens in under 5 s, its views follow, and the main thread never blocks for 200 ms", async ({ page }) => {
    const { files, tokens, consumers } = largeProject();
    expect(tokens).toBeGreaterThanOrEqual(600);
    expect(consumers).toBe(2000);
    await watchLongTasks(page);
    await page.goto("./");
    // The core's module is loaded and compiled first, as on any visit
    // after the first: what is timed is the project, not the download.
    await page.getByRole("button", { name: "Open Example Project" }).click();
    await expect(page.getByRole("link", { name: /^Lint: / })).toBeVisible({ timeout: 60_000 });
    await page.evaluate(() => {
      location.hash = "#/";
    });
    const before = (await longTasks(page)).length;

    const t0 = Date.now();
    await openFiles(page, files, "large");
    await expect(page.getByRole("link", { name: /^Lint: / })).toBeVisible({ timeout: 60_000 });
    const opened = Date.now() - t0;

    await expect(page.locator('button[data-token="role0"]')).toBeVisible({ timeout: 60_000 });
    const tokensShown = Date.now() - t0;

    const t1 = Date.now();
    await page.evaluate(() => {
      location.hash = "#/components";
    });
    await expect(page.getByRole("link", { name: "widget19", exact: true })).toBeVisible({ timeout: 60_000 });
    const componentsShown = Date.now() - t1;

    const tasks = (await longTasks(page)).slice(before);
    console.log(
      `large project: open ${opened} ms, tokens view ${tokensShown} ms, components view ${componentsShown} ms, ` +
        `long tasks ${JSON.stringify(tasks)}`,
    );
    expect(opened, "open, to the lint summary").toBeLessThan(OPEN_MS);
    expect(tokensShown, "open, to the Tokens view's rows").toBeLessThan(OPEN_MS + VIEW_MS);
    expect(componentsShown, "the Components view").toBeLessThan(VIEW_MS);
    expect(Math.max(0, ...tasks), "the longest main-thread task").toBeLessThanOrEqual(LONG_TASK_MS);

    // The observer sees long tasks, so an empty list above is a measurement.
    // The block runs in a task of the page's own (work Playwright evaluates
    // directly is not attributed to one), as the app's work is.
    await page.evaluate(() => {
      setTimeout(() => {
        const start = performance.now();
        while (performance.now() - start < 120) {
          // block the main thread on purpose
        }
      }, 0);
    });
    await expect.poll(async () => Math.max(0, ...(await longTasks(page)))).toBeGreaterThanOrEqual(100);
  });
});
