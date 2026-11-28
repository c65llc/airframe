// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Starboard's: the Open screen, opening the example, the header
// and the lint findings.

import { cspViolations, DEMO_LINT, EXAMPLE_LINT, expectNoAxeViolations, openExample } from "./helpers.ts";
import { expect, test } from "./test.ts";

test.describe("Open a project", () => {
  test("shows the open screen, and axe finds nothing", async ({ page }) => {
    await page.goto("./");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Open an Airframe project");
    await expect(page.getByRole("button", { name: "Explore the example" })).toBeVisible();
    await expectNoAxeViolations(page);
  });

  test("the dark theme passes axe too", async ({ page }) => {
    await page.emulateMedia({ colorScheme: "dark" });
    await page.goto("./");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expectNoAxeViolations(page);
  });

  test("a drag over the page's children keeps the drop highlight until it leaves the page", async ({ page }) => {
    await page.goto("./");
    const main = page.locator("main.open");
    const heading = page.getByRole("heading", { level: 1 });
    await main.dispatchEvent("dragenter");
    await main.dispatchEvent("dragover");
    await expect(main).toHaveClass(/open--dragging/);
    // Moving onto a child: the child's dragenter comes before main's dragleave.
    await heading.dispatchEvent("dragenter");
    await main.dispatchEvent("dragleave");
    await expect(main).toHaveClass(/open--dragging/);
    await heading.dispatchEvent("dragleave"); // and off the page
    await expect(main).not.toHaveClass(/open--dragging/);
  });

  test("offers editing in place only where showDirectoryPicker exists: Chromium edits, Firefox and WebKit view", async ({
    page,
    browserName,
  }) => {
    await page.goto("./");
    const inPlace = page.getByRole("button", { name: "Open folder…" });
    const viewOnly = page.getByRole("button", { name: "Open folder (view only)" });
    if (browserName === "chromium") {
      await expect(inPlace).toBeVisible();
      await expect(viewOnly).toHaveCount(0);
      await expect(page.getByText("Airframe reads and writes the files in place.")).toBeVisible();
    } else {
      await expect(viewOnly).toBeVisible();
      await expect(inPlace).toHaveCount(0);
      await expect(page.getByText("This browser opens projects to browse")).toBeVisible();
    }
  });

  test("the capability copy follows feature detection, not the user agent", async ({ page }) => {
    await page.addInitScript(() => {
      // As a Chromium without the API (or a policy that removed it) would be.
      delete (window as unknown as Record<string, unknown>)["showDirectoryPicker"];
    });
    await page.goto("./");
    await expect(page.getByRole("button", { name: "Open folder (view only)" })).toBeVisible();
    await expect(page.getByText("This browser opens projects to browse")).toBeVisible();
  });

  test("Explore the example opens testdata/demo, under the CSP, with the lint summary in the header", async ({ page }) => {
    const csp = cspViolations(page);
    await page.goto("./");
    await page.getByRole("button", { name: "Explore the example" }).click();
    await expect(page).toHaveURL(/#\/tokens$/);
    const banner = page.getByRole("banner");
    await expect(banner).toContainText("demo");
    await expect(banner).toContainText(/(v\d+\.\d+\.\d+|dev) · works offline/);
    await expect(banner.getByRole("status")).toHaveText("Saved");
    // The demo lints clean but for the one contrast pair it fails on purpose.
    const summary = page.getByRole("link", { name: DEMO_LINT });
    await expect(summary).toBeVisible({ timeout: 30_000 });
    await expect(summary).toHaveText("2 errors · 0 warnings");
    await expectNoAxeViolations(page);
    expect(csp).toEqual([]);
  });

  test("the lint summary leads to the findings, each linking to its rule's page, and axe finds nothing", async ({ page }) => {
    const csp = cspViolations(page);
    await openExample(page);
    await page.getByRole("link", { name: EXAMPLE_LINT }).click();
    await expect(page).toHaveURL(/#\/lint$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Lint findings");
    const rule = page.getByRole("link", { name: "Rule contrast-below" }).first();
    await expect(rule).toHaveAttribute("href", "https://airframe.c65llc.com/rules/contrast-below/");
    // The core names the token the finding is about, and the link opens it.
    await expect(page.getByRole("link", { name: "Token ink-faint" }).first()).toHaveAttribute("href", "#/tokens/ink-faint");
    await expect(rule).toHaveAttribute("rel", "noopener noreferrer");
    const findings = page.getByRole("main").getByRole("listitem");
    expect(await findings.count()).toBeGreaterThan(0);
    await expectNoAxeViolations(page);
    await page.emulateMedia({ colorScheme: "dark" });
    await expectNoAxeViolations(page);
    expect(csp).toEqual([]);
  });

  test("each route has its view, and Home goes back", async ({ page }) => {
    await openExample(page);
    for (const [hash, heading] of [
      ["#/tokens", "Tokens"],
      ["#/contrast", "Contrast"],
      ["#/components", "Components"],
      ["#/components/button", "Component button"],
      ["#/components/button/edit", "Edit component button"],
      ["#/usages/surface", "Usages of surface"],
      ["#/diff", "Diff"],
      ["#/specimen", "Specimen"],
      ["#/tokens/surface/edit", "Edit token surface"],
      ["#/nope", "Not found"],
    ] as const) {
      // In-page, as a link would: a goto to the address already shown
      // reloads in WebKit, and the example lives in memory.
      await page.evaluate((h) => {
        location.hash = h;
      }, hash);
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(heading);
    }
    await page.getByRole("link", { name: "Airframe home" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Open an Airframe project");
  });

  test("works by keyboard: Explore is reachable with Tab and opens with Enter", async ({ page, browserName }) => {
    // Safari's Tab skips buttons unless the user turns on "Press Tab to
    // highlight each item"; Option-Tab is its key for every control.
    const tab = browserName === "webkit" ? "Alt+Tab" : "Tab";
    await page.goto("./");
    const explore = page.getByRole("button", { name: "Explore the example" });
    for (let i = 0; i < 10 && !(await explore.evaluate((el) => el === document.activeElement)); i++) {
      await page.keyboard.press(tab);
    }
    await expect(explore).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(page).toHaveURL(/#\/tokens$/);
  });
});
