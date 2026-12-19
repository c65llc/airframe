// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The responsive and interaction rules: no horizontal scrolling from 320 to
// 1440 px, one H1 and the landing page's landmarks and section anchors, a
// navigation that wraps on a phone with every link reachable, visible focus,
// and no smooth scrolling or animation when the visitor asks for reduced
// motion.

import { expect, test } from "@playwright/test";

const WIDTHS = [320, 375, 768, 1024, 1440];

for (const width of WIDTHS) {
  for (const path of ["/", "/start/", "/rules/", "/spec/", "/rules/contrast-below/"]) {
    test(`${path} has no horizontal scroll at ${width}px`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.goto(path);
      await page.evaluate(() => document.fonts.ready);
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(overflow).toBeLessThanOrEqual(0);
    });
  }
}

test("the landing page has one H1, its landmarks and its section anchors", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator("h1")).toHaveCount(1);
  for (const id of ["features", "motion", "workflow"]) await expect(page.locator(`#${id}`)).toHaveCount(1);
  await expect(page.getByRole("banner")).toHaveCount(1);
  await expect(page.getByRole("main")).toHaveCount(1);
  await expect(page.getByRole("contentinfo")).toHaveCount(1);
});

test("on a phone every link of the main navigation is visible and inside the page", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 800 });
  await page.goto("/");
  const nav = page.getByRole("navigation", { name: "Main navigation" });
  for (const name of ["Features", "Workflow", "Docs", "Web app", "GitHub"]) {
    const link = nav.getByRole("link", { name });
    await expect(link).toBeVisible();
    const box = await link.boundingBox();
    expect(box && box.x >= 0 && box.x + box.width <= 320, `${name} fits the page`).toBe(true);
  }
});

test("the landing page links to the start guide and the web app", async ({ page }) => {
  await page.goto("/");
  const nav = page.getByRole("navigation", { name: "Main navigation" });
  await expect(nav.getByRole("link", { name: "Docs" })).toHaveAttribute("href", "/start/");
  await expect(nav.getByRole("link", { name: "Web app" })).toHaveAttribute("href", "/app/");
  const startLinks = page.getByRole("link", { name: "Get started", exact: true });
  await expect(startLinks).toHaveCount(2);
  for (const link of await startLinks.all()) await expect(link).toHaveAttribute("href", "/start/");
});

test("Get started links use the button minimum heights", async ({ page }) => {
  await page.goto("/");
  const header = page.getByRole("banner").getByRole("link", { name: "Get started", exact: true });
  const hero = page.getByRole("main").getByRole("link", { name: "Get started", exact: true });
  await expect(header).toHaveCSS("min-height", "44px");
  await expect(hero).toHaveCSS("min-height", "52px");
});

test("keyboard focus is visible on the landing page's links and buttons", async ({ page }) => {
  await page.goto("/");
  // The first Tab reaches the skip link, the next ones the header.
  for (let i = 0; i < 4; i += 1) {
    await page.keyboard.press("Tab");
    const outline = await page.evaluate(() => {
      const el = document.activeElement as HTMLElement | null;
      if (!el || el === document.body) return "none";
      const s = getComputedStyle(el);
      return s.outlineStyle === "none" || s.outlineWidth === "0px" ? "none" : `${s.outlineStyle} ${s.outlineWidth}`;
    });
    expect(outline).not.toBe("none");
  }
});

test("keyboard focus on a link in the light section shows the darker ember ring", async ({ page }) => {
  await page.goto("/");
  // One Tab puts the page in keyboard mode, so focusing a link then shows :focus-visible.
  await page.keyboard.press("Tab");
  const link = page.locator("#features").getByRole("link", { name: "contrast-below" });
  await link.focus();
  const ring = await link.evaluate((el) => {
    const s = getComputedStyle(el);
    // The colour as sRGB, through a canvas: the site tokens are OKLCH.
    const ctx = Object.assign(document.createElement("canvas"), { width: 1, height: 1 }).getContext("2d")!;
    ctx.fillStyle = s.outlineColor;
    ctx.fillRect(0, 0, 1, 1);
    const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data;
    return { visible: el.matches(":focus-visible"), style: s.outlineStyle, width: s.outlineWidth, color: `rgb(${r}, ${g}, ${b})` };
  });
  expect(ring).toEqual({ visible: true, style: "solid", width: "2px", color: "rgb(163, 76, 40)" });
});

test("the Quick start's Copy button copies every command", async ({ page }) => {
  // The clipboard itself is the browser's; a headless browser has no focused
  // document to grant it, so the test records what the page writes instead.
  await page.addInitScript(() => {
    const w = window as unknown as { __copied?: string };
    Object.defineProperty(navigator, "clipboard", { value: { writeText: async (t: string) => void (w.__copied = t) } });
  });
  await page.goto("/");
  // By its class: its name changes when it is clicked.
  const button = page.locator("button.copy");
  await expect(button).toHaveAccessibleName("Copy commands");
  await button.click();
  await expect(button).toHaveText("Copied");
  await expect(page.getByRole("status")).toHaveText("Quick start commands copied.");
  const text = await page.evaluate(() => (window as unknown as { __copied?: string }).__copied ?? "");
  expect(text.split("\n")).toEqual([expect.stringMatching(/^go install github\.com\/c65llc\/airframe\/cmd\/airframe@/), "airframe init", "airframe lint", "airframe build"]);
});

test("with reduced motion, nothing animates or scrolls smoothly", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  for (const path of ["/", "/start/"]) {
    await page.goto(path);
    const moving = await page.evaluate((landing) => {
      const found: string[] = [];
      if (getComputedStyle(document.documentElement).scrollBehavior === "smooth") found.push("html scroll-behavior");
      for (const el of document.querySelectorAll<HTMLElement>("body *")) {
        const s = getComputedStyle(el);
        const longest = (v: string) => Math.max(...v.split(",").map((t) => parseFloat(t) * (t.trim().endsWith("ms") ? 1 : 1000)));
        if (s.animationName !== "none" && longest(s.animationDuration) > 10) found.push(`${el.tagName}.${el.className} animation`);
        if (landing && longest(s.transitionDuration) > 10) found.push(`${el.tagName}.${el.className} transition`);
      }
      return found;
    }, path === "/");
    expect(moving, path).toEqual([]);
  }
});
