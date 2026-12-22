// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The contrast matrix, the component inventory and a token's usages: a
// ratio equal to the CLI's, the failing-only and invariant filters, the
// coverage table's "missing", the component page, a read through a
// wrapper, an unknown token, and axe in both themes.

import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

import type { Page } from "@playwright/test";

import { expectNoAxeViolations, hostFiles, openConsumers, openFiles, toDarkTheme } from "./helpers.ts";
import type { Files } from "./helpers.ts";
import { expect, test } from "./test.ts";

const cli = fileURLToPath(new URL("../../../bin/airframe", import.meta.url));

const oklch = (l: number, c: number, h: number) => ({ colorSpace: "oklch", components: [l, c, h] });
const color = (value: object, modes: Record<string, object> = {}) => ({
  $type: "color",
  $value: value,
  $extensions: { "com.c65llc.airframe": { tier: "primitive", ...(Object.keys(modes).length ? { modes } : {}) } },
});

/** A project with an appearance axis and an accent axis: ink on surface passes everywhere; accent-ink on accent fails for tasks. */
const contrastProject: Files = {
  "airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  app: {values: [notes, tasks], base: notes, binding: build, web: {attr: data-app}, group: accent}
platforms:
  web: {emit: [css], out: {css: web/tokens.css}}
`,
  "ds/invariants.yaml": `- {id: ink-on-surface, kind: contrast, fg: ink, bg: surface, min: 4.5, forEach: [appearance]}
- {id: accent-text, kind: contrast, fg: accent-ink, bg: accent, min: 4.5, forEach: [accentGroup, appearance]}
`,
  "ds/colors.tokens.json":
    JSON.stringify(
      {
        surface: color(oklch(0.98, 0.005, 250), { "appearance:dark": oklch(0.2, 0.01, 250) }),
        ink: color(oklch(0.2, 0.01, 250), { "appearance:dark": oklch(0.98, 0.005, 250) }),
        accent: color(oklch(0.45, 0.15, 255), { "app:tasks": oklch(0.75, 0.15, 150) }),
        "accent-ink": color(oklch(0.99, 0, 0)),
      },
      null,
      2,
    ) + "\n",
};

/** cliContrast is the CLI's contrast-below findings' messages for files. */
function cliContrast(files: Files): string[] {
  const dir = mkdtempSync(join(tmpdir(), "airframe-contrast-"));
  try {
    for (const [path, text] of Object.entries(files)) {
      mkdirSync(dirname(join(dir, path)), { recursive: true });
      writeFileSync(join(dir, path), text);
    }
    let out: string;
    try {
      out = execFileSync(cli, ["--root", dir, "lint", "--json"], { encoding: "utf8" });
    } catch (err) {
      out = String((err as { stdout?: string }).stdout ?? ""); // lint exits 1 on findings
    }
    const report = JSON.parse(out) as { errors: { rule: string; message: string }[] };
    return report.errors.filter((d) => d.rule === "contrast-below").map((d) => d.message);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

async function go(page: Page, hash: string): Promise<void> {
  // In-page, as a link would: the project lives in memory.
  await page.evaluate((h) => {
    location.hash = h;
  }, hash);
}

test.describe("Contrast", () => {
  test("each cell is the core's ratio, as the CLI's contrast-below reports it, with pass or fail in words", async ({ page }) => {
    await page.goto("./");
    await openFiles(page, contrastProject, "contrast");
    await go(page, "#/contrast");
    const table = page.getByRole("table", { name: /Contrast ratio/ });
    await expect(table).toBeVisible({ timeout: 30_000 });
    // Columns: appearance under each accent value.
    for (const g of ["app: notes", "app: tasks"]) await expect(table.getByRole("columnheader", { name: g, exact: true })).toBeVisible();
    await expect(page.getByRole("status").filter({ hasText: "checks measured" })).toHaveText("6 checks measured, 2 failing.");

    const [message] = cliContrast(contrastProject);
    const m = /accent-text: accent-ink on accent is (\d+\.\d\d:1) at app:tasks \(min 4\.5\)/.exec(message ?? "");
    if (!m?.[1]) throw new Error(`no contrast-below finding: ${message}`);
    const accentRow = table.getByRole("row").filter({ hasText: "accent-text" });
    const failing = accentRow.locator(".contrast__cell--fail");
    await expect(failing).toHaveCount(2);
    for (const cell of await failing.all()) {
      await expect(cell.locator(".contrast__ratio")).toHaveText(m[1]);
      await expect(cell).toContainText("fail");
      await expect(cell).toContainText("min 4.5");
    }
    await expect(table.getByRole("row").filter({ hasText: "ink-on-surface" }).locator(".contrast__cell--pass")).toHaveCount(2);
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);
  });

  test("filters to the failing cells only, and to one invariant", async ({ page }) => {
    await page.goto("./");
    await openFiles(page, contrastProject, "contrast");
    await go(page, "#/contrast");
    const table = page.getByRole("table", { name: /Contrast ratio/ });
    await expect(table).toBeVisible({ timeout: 30_000 });
    await page.getByRole("checkbox", { name: "Failing checks only" }).check();
    await expect(table.locator(".contrast__cell--pass")).toHaveCount(0);
    await expect(table.locator(".contrast__cell--fail")).toHaveCount(2);
    await expect(table.getByRole("row").filter({ hasText: "ink-on-surface" })).toHaveCount(0);
    await expect(table.getByRole("columnheader", { name: "app: notes", exact: true })).toHaveCount(0);
    await page.getByRole("checkbox", { name: "Failing checks only" }).uncheck();
    await page.getByRole("combobox", { name: "Rule" }).selectOption("ink-on-surface");
    await expect(table.getByRole("row").filter({ hasText: "accent-text" })).toHaveCount(0);
    await expect(table.locator(".contrast__cell--pass")).toHaveCount(2);
  });

  test("a project with no contrast invariants says so", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/contrast");
    await expect(page.getByText("The project declares no contrast invariants.")).toBeVisible({ timeout: 30_000 });
    const before = await hostFiles(page);
    await page.getByRole("button", {name: "New contrast rule", exact: true}).click();
    await expect(page.getByRole("form", {name: "Edit contrast rule new", exact: true})).toBeVisible();
    expect(await hostFiles(page)).toEqual(before);
  });
});

test.describe("Components", () => {
  test("a mapped component shows its Storybook source path", async ({ page }) => {
    const stories = "stories/Button.stories.tsx";
    await page.goto("./");
    await openFiles(page, {
      "airframe.yaml": "version: 1\ncontent: ds\n",
      "ds/gap.tokens.json": JSON.stringify({ gap: { $type: "number", $value: 4, $extensions: { "com.c65llc.airframe": { tier: "primitive" } } } }),
      "ds/components/button.yaml": `id: button\nshared: true\nstorybook: {framework: react, component: Button, stories: ${stories}}\n`,
    }, "storybook-project");
    await go(page, "#/components/button");
    await expect(page.getByText("Storybook", { exact: true })).toBeVisible();
    await expect(page.getByText(stories, { exact: true })).toBeVisible();
    await expectNoAxeViolations(page);
  });
  test("the inventory shows each platform's coverage, missing in words, and axe finds nothing", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/components");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Components");
    const table = page.getByRole("table", { name: /implementation on each platform/ });
    for (const p of ["web", "apple", "android", "windows"]) await expect(table.getByRole("columnheader", { name: p })).toBeVisible();
    const button = table.getByRole("row").filter({ has: page.getByRole("link", { name: "button" }) });
    // testdata/consumers's button declares no implementations: every platform is missing.
    await expect(button.getByRole("cell", { name: "missing" })).toHaveCount(4);
    await expect(button).toContainText("malformed");
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);
  });

  test("a component's page: owned tokens open the inspector, owners, consumers by platform, and Edit", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/components");
    await page.locator("#main").getByRole("link", { name: "button", exact: true }).click();
    await expect(page).toHaveURL(/#\/components\/button$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Component button");
    await expect(page.getByRole("region", { name: "Owners" })).toContainText("web/src/button/**");
    const web = page.getByRole("region", { name: /^web/ });
    await expect(web.getByRole("heading")).toHaveText("web 2 files");
    await expect(web).toContainText("web/src/button/Button.tsx 1 read");
    await expect(page.getByRole("link", { name: "Edit button" })).toHaveAttribute("href", "#/components/button/edit");
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);
    await page.getByRole("region", { name: "Owned tokens" }).getByRole("link", { name: "button-bg" }).click();
    await expect(page).toHaveURL(/#\/tokens\/button-bg$/);
    await expect(page.getByRole("complementary", { name: "button-bg" })).toBeVisible({ timeout: 30_000 });
    await page.goBack();
    await page.getByRole("link", { name: "Edit button" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Edit component button");
  });
});

test.describe("Usages", () => {
  test("groups reads by platform, with a read through a wrapper, and lists what aliases the token", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/usages/space-2");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Usages of space-2");
    const web = page.getByRole("table", { name: "Reads of space-2 on web" });
    const read = web.getByRole("row", { name: /web\/src\/button\/Button\.tsx:7:16/ });
    await expect(read).toContainText("theme.space.small");
    await expect(read).toContainText("through wrapper theme.space");
    await expect(page.getByRole("table", { name: "Reads of space-2 on apple" })).toContainText("through wrapper AppTheme.spacing");
    await expect(page.getByRole("region", { name: "Aliased by" }).getByRole("link", { name: "gap" }).first()).toHaveAttribute(
      "href",
      "#/usages/gap",
    );
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);
  });

  test("a component token's reads say whether the reader owns it", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/usages/button-ink");
    const web = page.getByRole("table", { name: "Reads of button-ink on web" });
    await expect(web.getByRole("row", { name: /web\/src\/page\.tsx/ }).getByRole("cell", { name: "not owner", exact: true })).toBeVisible();
    const android = page.getByRole("table", { name: "Reads of button-ink on android" });
    await expect(android.getByRole("row", { name: /android\/src\/button\/Button\.kt/ }).getByRole("cell", { name: "owner", exact: true })).toBeVisible();
  });

  test("an unknown token shows the core's message", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/usages/nope");
    await expect(page.getByRole("alert")).toHaveText('usages: unknown token "nope"; find finds tokens');
  });
});
