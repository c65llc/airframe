// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Starboard's: the start screen, opening the example, the
// toolbar and the lint findings.

import { cspViolations, DEMO_LINT, EXAMPLE_LINT, expectNoAxeViolations, openExample } from "./helpers.ts";
import { expect, test } from "./test.ts";

test.describe("Open a project", () => {
  test("shows the open screen, and axe finds nothing", async ({ page }) => {
    await page.goto("./");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Airframe");
    await expect(page.getByRole("button", { name: "Open Example Project" })).toBeVisible();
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
    const main = page.locator("main.start");
    const heading = page.getByRole("heading", { level: 1 });
    await main.dispatchEvent("dragenter");
    await main.dispatchEvent("dragover");
    await expect(main).toHaveClass(/start--dragging/);
    // Moving onto a child: the child's dragenter comes before main's dragleave.
    await heading.dispatchEvent("dragenter");
    await main.dispatchEvent("dragleave");
    await expect(main).toHaveClass(/start--dragging/);
    await heading.dispatchEvent("dragleave"); // and off the page
    await expect(main).not.toHaveClass(/start--dragging/);
  });

  test("offers editing in place only where showDirectoryPicker exists: Chromium edits, Firefox and WebKit view", async ({
    page,
    browserName,
  }) => {
    await page.goto("./");
    const inPlace = page.getByRole("button", { name: "Open Folder…" });
    const viewOnly = page.getByRole("button", { name: "Open Folder (View Only)…" });
    if (browserName === "chromium") {
      await expect(inPlace).toBeVisible();
      await expect(viewOnly).toHaveCount(0);
      await expect(page.getByText("Airframe reads and writes the files in place; nothing leaves this device.")).toBeVisible();
    } else {
      await expect(viewOnly).toBeVisible();
      await expect(inPlace).toHaveCount(0);
      await expect(page.getByText("This browser opens projects view only")).toBeVisible();
    }
  });

  test("the capability copy follows feature detection, not the user agent", async ({ page }) => {
    await page.addInitScript(() => {
      // As a Chromium without the API (or a policy that removed it) would be.
      delete (window as unknown as Record<string, unknown>)["showDirectoryPicker"];
    });
    await page.goto("./");
    await expect(page.getByRole("button", { name: "Open Folder (View Only)…" })).toBeVisible();
    await expect(page.getByText("This browser opens projects view only")).toBeVisible();
  });

  test("Open Example Project opens testdata/demo, under the CSP, with the lint summary in the toolbar", async ({ page }) => {
    const csp = cspViolations(page);
    await page.goto("./");
    await page.getByRole("button", { name: "Open Example Project" }).click();
    await expect(page).toHaveURL(/#\/tokens$/);
    const banner = page.getByRole("banner");
    await expect(banner).toContainText("demo");
    // No version in the window (@ruling:chrome-version-in-about), and the save state under the name.
    await expect(banner).not.toContainText(/v\d+\.\d+\.\d+|works offline/);
    await expect(banner.getByRole("button", { name: /^demo/ })).toContainText("Saved");
    // The demo lints clean but for the one contrast pair it fails on purpose.
    const summary = page.getByRole("link", { name: DEMO_LINT });
    await expect(summary).toBeVisible({ timeout: 30_000 });
    await expect(summary).toHaveText("2");
    await expect(summary).toHaveAttribute("title", "2 errors · 0 warnings");
    await expectNoAxeViolations(page);
    expect(csp).toEqual([]);
  });

  test("the lint summary leads to the findings, each linking to its rule's page, and axe finds nothing", async ({ page }) => {
    const csp = cspViolations(page);
    await openExample(page);
    await page.getByRole("link", { name: EXAMPLE_LINT }).click();
    await expect(page).toHaveURL(/#\/lint$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Problems");
    const rule = page.getByRole("link", { name: "Rule contrast-below" }).first();
    await expect(rule).toHaveAttribute("href", "https://airframe.uijig.com/rules/contrast-below/");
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

  test("each route has its view, and Close Project goes back", async ({ page }) => {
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
    await page.getByRole("button", { name: /^demo/ }).click();
    await page.getByRole("menuitem", { name: "Close Project" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Airframe");
  });

  test("works by keyboard: Explore is reachable with Tab and opens with Enter", async ({ page, browserName }) => {
    // Safari's Tab skips buttons unless the user turns on "Press Tab to
    // highlight each item"; Option-Tab is its key for every control.
    const tab = browserName === "webkit" ? "Alt+Tab" : "Tab";
    await page.goto("./");
    const explore = page.getByRole("button", { name: "Open Example Project" });
    for (let i = 0; i < 10 && !(await explore.evaluate((el) => el === document.activeElement)); i++) {
      await page.keyboard.press(tab);
    }
    await expect(explore).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(page).toHaveURL(/#\/tokens$/);
  });
});

test("a link followed here says on the start screen what it opens, and that its project is needed", async ({ page }) => {
  await page.goto("./#/tokens/accent");
  await expect(page.getByRole("note")).toHaveText("This link opens the token accent. Open the project it is in, and it shows here.");
  await page.goto("./#/tokens");
  await expect(page.getByRole("note")).toHaveCount(0);
});
