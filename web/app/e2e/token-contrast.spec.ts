// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A colour's edit page: the contrast rules that read it through an alias,
// the token it is offered to pass one, and a preview that is in view.
import { expect, test } from "./test.ts";
import { expectNoAxeViolations, openFiles } from "./helpers.ts";

const grey = (value: number) => ({ $type: "color", $value: { colorSpace: "srgb", components: [value, value, value] }, $extensions: { "com.c65llc.airframe": { tier: "primitive" } } });
const alias = (to: string, tier: string) => ({ $type: "color", $value: `{${to}}`, $extensions: { "com.c65llc.airframe": { tier } } });
const files = {
  "airframe.yaml": 'version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css], out: {css: generated/tokens.css}}\n',
  "ds/tokens/colors.tokens.json": JSON.stringify({
    white: grey(1), pale: grey(0.8), dim: grey(0.35), black: grey(0),
    ink: alias("black", "semantic"), surface: alias("white", "semantic"), "button-ink": alias("ink", "component"),
  }, null, 2),
  "ds/invariants.yaml": "- {id: button-reads, kind: contrast, fg: button-ink, bg: surface, min: 4.5}\n- {id: ink-reads, kind: contrast, fg: ink, bg: surface, min: 4.5}\n",
};

test("a colour checked through an alias shows its rule and is offered a token that passes", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, files);
  await page.evaluate(() => (location.hash = "#/tokens/ink/edit"));
  const form = page.getByRole("form", { name: "Edit token ink" });
  await form.getByLabel(/^Alias for Value/).selectOption("pale");
  await expect(form.getByText(/No contrast rule/)).toHaveCount(0);
  await expect(form.getByRole("row").filter({ hasText: "button-ink" })).toBeVisible();
  await expect(form.getByRole("button", { name: "Save with 2 contrast errors", exact: true })).toBeVisible();
  await form.getByRole("button", { name: /^Use dim: / }).click();
  await expect(form.getByLabel(/^Alias for Value/)).toHaveValue("dim");
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await expectNoAxeViolations(page);
});

for (const [where, width] of [["beside the form", 1440], ["under it", 1000]] as const) {
  test(`the preview is in view ${where} at ${width}px, and so is what Save wrote`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto("./");
    await openFiles(page, files);
    await page.evaluate(() => (location.hash = "#/tokens/ink/edit"));
    const form = page.getByRole("form", { name: "Edit token ink" });
    await form.getByLabel(/^Alias for Value/).selectOption("dim");
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    const heading = page.getByRole("heading", { name: "Preview", exact: true });
    await expect(heading).toBeInViewport();
    await expect(heading).toBeFocused();
    await form.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
    await expect(page.locator("main .edit__status")).toBeInViewport();
  });
}

test("a preview that arrives while the reader is in a field leaves the focus there", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, files);
  await page.evaluate(() => (location.hash = "#/tokens/ink/edit"));
  const form = page.getByRole("form", { name: "Edit token ink" });
  const field = form.getByLabel(/^Alias for Value/);
  await field.selectOption("dim");
  // In one step, so that the preview cannot come first.
  await field.evaluate((element) => {
    const { form: owner } = element as HTMLSelectElement;
    owner?.querySelector<HTMLButtonElement>('button[type="submit"]')?.focus();
    owner?.requestSubmit();
    (element as HTMLElement).focus();
  });
  await expect(page.getByRole("heading", { name: "Preview", exact: true })).toBeVisible();
  await expect(field).toBeFocused();
});
