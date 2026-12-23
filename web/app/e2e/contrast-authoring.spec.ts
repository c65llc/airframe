// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { createHash } from "node:crypto";

import { test, expect } from "./test.ts";
import { cspViolations, expectNoAxeViolations, hostFiles, openFiles, putFile, toDarkTheme } from "./helpers.ts";

const source = "ds/invariants.yaml";
const tokens = "ds/tokens/colors.tokens.json";
const color = (value: number, dark: number, alpha = 1) => ({
  $type: "color", $value: { colorSpace: "srgb", components: [value, value, value], alpha },
  $extensions: { "com.c65llc.airframe": { tier: "primitive", modes: { "appearance:dark": { colorSpace: "srgb", components: [dark, dark, dark], alpha } } } },
});
const fixture = {
  "airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  density: {values: [compact, standard, relaxed], base: standard, binding: runtime, web: {attr: data-density}}
  platform: {values: [shared, macos, android], base: shared, binding: runtime, web: {attr: data-platform}}
  text-scale: {values: [standard, large], base: standard, binding: runtime, web: {attr: data-text-scale}}
platforms:
  web: {emit: [css], out: {css: generated/tokens.css}}
`,
  [tokens]: JSON.stringify({ ink: color(0, 1), surface: color(1, 0), veil: color(0.5, 0.5, 0.2) }),
  [source]: "# Keep the unrelated policy\n- id: neutral\n  kind: max-chroma\n  only: [ink, surface, veil]\n  max: 0.1\n",
};

test("contrast controls create, rename, reorder, reopen and remove across all contexts", async ({ page }) => {
  const errors: string[] = [], csp = cspViolations(page);
  page.on("pageerror", error => errors.push(error.message));
  await page.goto("./"); await openFiles(page, fixture);
  const before = await hostFiles(page);
  await page.evaluate(() => { location.hash = "#/contrast"; });
  await page.getByRole("button", { name: "New contrast rule", exact: true }).click();
  const form = page.getByRole("form", { name: /^Edit contrast rule / });
  await form.getByLabel("Rule ID", { exact: true }).fill("readable-café");
  await form.getByLabel("Foreground", { exact: true }).selectOption("ink");
  await form.getByLabel("Background layer 1", { exact: true }).selectOption("surface");
  // Only the axes these colours vary by are on to begin with; the rest are there to add.
  await expect(form.getByRole("checkbox", { name: "Check appearance", exact: true })).toBeChecked();
  for (const axis of ["density", "platform", "text-scale"]) {
    const check = form.getByRole("checkbox", { name: `Check ${axis}`, exact: true });
    await expect(check).not.toBeChecked();
    await check.check();
  }
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText(source);
  expect(await hostFiles(page)).toEqual(before);
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page).toHaveURL(/#\/contrast\/readable-caf%C3%A9\/edit$/);
  await expect(form.getByLabel("Rule ID", { exact: true })).toHaveValue("readable-café");
  await form.getByRole("button", { name: "Add background layer", exact: true }).click();
  await expect(form.getByLabel("Background layer 2", { exact: true })).toBeFocused();
  await form.getByLabel("Background layer 2", { exact: true }).selectOption("veil");
  await form.getByRole("button", { name: "Move background layer 2 earlier", exact: true }).click();
  await expect(form.getByLabel("Background layer 1", { exact: true })).toBeFocused();
  await expect(form.getByLabel("Background layer 1", { exact: true })).toHaveValue("veil");
  await form.getByRole("button", { name: "Move background layer 1 later", exact: true }).click();
  await expect(form.getByLabel("Background layer 1", { exact: true })).toHaveValue("surface");
  await form.getByLabel("Minimum ratio", { exact: true }).fill("7");
  await form.getByLabel("Rule ID", { exact: true }).fill("renamed-policy");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page).toHaveURL(/#\/contrast\/renamed-policy\/edit$/);
  const authored = await hostFiles(page);
  expect(authored[tokens]).toBe(before[tokens]);
  expect(authored[source]).toContain("# Keep the unrelated policy");
  expect(authored[source]).toContain("id: neutral");
  await openFiles(page, authored);
  await page.evaluate(() => { location.hash = "#/contrast/renamed-policy/edit"; });
  await expect(form.getByLabel("Minimum ratio", { exact: true })).toHaveValue("7");
  await expect(form.getByLabel("Background layer 2", { exact: true })).toHaveValue("veil");
  await page.getByRole("link", { name: "Back to Contrast", exact: true }).click();
  await page.getByRole("combobox", { name: "Rule", exact: true }).selectOption("renamed-policy");
  await expect(page.locator(".contrast__table tbody td")).toHaveCount(36);
  await expect(page.locator(".contrast__table tbody td.contrast__cell--fail")).toHaveCount(0);
  await page.getByRole("link", { name: "Edit contrast rule renamed-policy", exact: true }).click();
  await expectNoAxeViolations(page); await toDarkTheme(page); await expectNoAxeViolations(page);
  await form.getByLabel("Remove this rule", { exact: true }).check();
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  expect(await hostFiles(page)).toEqual(authored);
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page).toHaveURL(/#\/contrast$/);
  const removed = await hostFiles(page);
  expect(removed[tokens]).toBe(before[tokens]);
  expect(removed[source]).toBe(before[source]);
  expect(errors).toEqual([]); expect(csp).toEqual([]);
});

test("invalid policy edits and changed source snapshots cannot write", async ({ page }) => {
  await page.goto("./"); await openFiles(page, { ...fixture, [source]: fixture[source] + "- id: body\n  kind: contrast\n  fg: ink\n  bg: surface\n  min: 4.5\n  forEach: [appearance, density, platform, text-scale]\n" });
  await page.evaluate(() => { location.hash = "#/contrast/body/edit"; });
  const form = page.getByRole("form", { name: "Edit contrast rule body", exact: true });
  const before = await hostFiles(page);
  await form.getByLabel("Minimum ratio", { exact: true }).fill("0");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(page.getByRole("region", { name: "Preview", exact: true })).toContainText("Nothing would be written");
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeDisabled();
  expect(await hostFiles(page)).toEqual(before);
  await form.getByLabel("Minimum ratio", { exact: true }).fill("7");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  const external = before[source] + "\n# Changed by another editor\n";
  await putFile(page, source, external);
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toContainText("Not written");
  expect((await hostFiles(page))[source]).toBe(external);
  await expect(form.getByLabel("Minimum ratio", { exact: true })).toHaveValue("7");
});

test("inherited policies expose their fields without offering edits or changing the base", async ({page}) => {
  const base = {...fixture, [source]: fixture[source] + "- id: inherited-text\n  kind: contrast\n  fg: ink\n  bg: [surface]\n  min: 4.5\n  forEach: [appearance, density, platform, text-scale]\n"};
  const sha = (text: string) => createHash("sha256").update(text).digest("hex");
  const lines = Object.entries(base).sort(([a], [b]) => a.localeCompare(b)).map(([name, text]) => `${sha(text)}  ${name}\n`).join("");
  const pin = {name: "foundation", repo: "https://github.com/c65llc/airframe", commit: "a".repeat(40), digest: `sha256:${sha(lines)}`};
  const files = {
    "airframe.yaml": fixture["airframe.yaml"] + `extends: {name: foundation, repo: ${pin.repo}, commit: ${pin.commit}}\n`,
    "airframe.lock.json": JSON.stringify({version: 1, extends: pin, tokens: []}),
    ...Object.fromEntries(Object.entries(base).map(([name, text]) => [`.airframe/base/foundation/${name}`, text])),
  };
  await page.goto("./"); await openFiles(page, files);
  const before = await hostFiles(page);
  await page.evaluate(() => {location.hash = "#/contrast";});
  await page.getByRole("link", {name: "Inspect contrast rule inherited-text", exact: true}).click();
  await expect(page.locator("main")).toContainText("read-only");
  const details = page.locator("main dl");
  await expect(details).toContainText("inherited-text");
  await expect(details.locator("dd")).toHaveText(["inherited-text", "ink", "surface", "4.5", "appearancedensityplatformtext-scale"]);
  await expect(page.locator("form.edit__form")).toHaveCount(0);
  expect(await hostFiles(page)).toEqual(before);
  await expectNoAxeViolations(page); await toDarkTheme(page); await expectNoAxeViolations(page);
});

test("additional YAML documents report source errors without losing bytes", async ({page}) => {
  const errors: string[] = [], csp = cspViolations(page);
  page.on("pageerror", error => errors.push(error.message));
  await page.goto("./");
  for (const suffix of ["---\n- id: preserve-this\n  kind: max-chroma\n  only: [surface]\n  max: 0.1\n", "---\n", "---\n[unterminated\n"]) {
    await openFiles(page, {...fixture, [source]: fixture[source] + suffix});
    const before = await hostFiles(page);
    await page.evaluate(() => {location.hash = "#/contrast";});
    await expect(page.locator("main [role=alert]")).toContainText("fix the policy file");
    await expect(page.locator("main [role=alert]")).toContainText(source);
    await expect(page.getByRole("button", {name: "New contrast rule", exact: true})).toBeDisabled();
    await expect(page.locator("main")).not.toContainText("declares no contrast invariants");
    await page.evaluate(() => {location.hash = "#/contrast/new";});
    await expect(page.locator("main [role=alert]")).toContainText("fix the policy file");
    await expect(page.locator("form.edit__form")).toHaveCount(0);
    expect(await hostFiles(page)).toEqual(before);
  }
  expect(errors).toEqual([]); expect(csp).toEqual([]);
});

test("creating and removing the first rule retains the policy file notes", async ({page}) => {
  const notes = "# Keep the project policy notes\n# Link to the design review\n";
  await page.goto("./"); await openFiles(page, {...fixture, [source]: notes});
  await page.evaluate(() => {location.hash = "#/contrast";});
  await page.getByRole("button", {name: "New contrast rule", exact: true}).click();
  const form = page.getByRole("form", {name: /^Edit contrast rule /});
  await form.getByLabel("Rule ID", {exact: true}).fill("first-policy");
  await form.getByLabel("Foreground", {exact: true}).selectOption("ink");
  await form.getByLabel("Background layer 1", {exact: true}).selectOption("surface");
  await form.getByRole("button", {name: "Preview", exact: true}).click();
  expect((await hostFiles(page))[source]).toBe(notes);
  await form.getByRole("button", {name: "Save", exact: true}).click();
  await expect(page).toHaveURL(/#\/contrast\/first-policy\/edit$/);
  const authored = await hostFiles(page);
  expect(authored[source]).toContain(notes.trim());
  await openFiles(page, authored);
  await page.evaluate(() => {location.hash = "#/contrast/first-policy/edit";});
  await form.getByLabel("Remove this rule", {exact: true}).check();
  await form.getByRole("button", {name: "Preview", exact: true}).click();
  expect((await hostFiles(page))[source]).toBe(authored[source]);
  await form.getByRole("button", {name: "Save", exact: true}).click();
  await expect(page).toHaveURL(/#\/contrast$/);
  const removed = await hostFiles(page);
  expect(removed[source]).toContain(notes.trim());
  expect(removed[source]).not.toContain("first-policy");
  expect(removed[tokens]).toBe(authored[tokens]);
});
