// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { createHash } from "node:crypto";
import { test, expect } from "./test.ts";
import { openFolds, openFiles, hostFiles, expectNoAxeViolations, cspViolations } from "./helpers.ts";

const source = "design-system/components/row.yaml";
const pin = {name: "foundation", repo: "https://example.com/base", commit: "a".repeat(40)};
const base: Record<string, string> = {
  "airframe.yaml": "version: 1\n",
  [source]: "id: row\nshared: true\nvariants: [{id: plain}, {id: accent, description: '', tokens: []}]\ncontract: {properties: {text: {type: string, default: Base}}, events: {commit: [text]}}\n",
};
const hash = (text: string) => createHash("sha256").update(text).digest("hex");
const digest = `sha256:${hash(Object.keys(base).sort().map(path => `${hash(base[path] ?? "")}  ${path}\n`).join(""))}`;
const fixture = {
  "airframe.yaml": `version: 1\nextends: ${JSON.stringify(pin)}\nplatforms:\n  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}\n  android: {emit: [kotlin], out: {kotlin: generated/Tokens.kt}, options: {package: example}}\n`,
  "airframe.lock.json": JSON.stringify({version: 1, extends: {...pin, digest}, tokens: []}),
  [source]: "# Preserve metadata\nid: row\nnoun: Local row\nshared: true\ntokens: [row-gap]\n",
  "design-system/row.tokens.json": JSON.stringify({"row-gap": {$type: "dimension", $value: {value: 8, unit: "px"}, $extensions: {"com.c65llc.airframe": {tier: "component", component: "row"}}}}),
  ...Object.fromEntries(Object.entries(base).map(([path, bytes]) => [`.airframe/base/foundation/${path}`, bytes])),
};

test("variant controls edit, reorder, save, reopen, empty and reset shared definitions", async ({page}) => {
  const csp = cspViolations(page); const errors: string[] = []; page.on("pageerror", error => errors.push(error.message));
  await page.goto("./"); await openFiles(page, fixture);
  const route = async () => page.evaluate(() => { location.hash = "#/components/row/edit"; }); await route();
  const form = page.getByRole("form", {name: "Edit component row", exact: true});
  await openFolds(form);
  const raw = form.locator('[id="field-variants"]');
  const save = async () => {
    await form.getByRole("button", {name: "Preview", exact: true}).click();
    await expect(form.getByRole("button", {name: "Save", exact: true})).toBeEnabled();
    await form.getByRole("button", {name: "Save", exact: true}).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  };
  await expect(page.getByText("Variants inherited from foundation. Changes replace the shared list.")).toBeVisible();
  await form.getByLabel("Description for variant 2", {exact: true}).fill("Café 🐟\nالعربية");
  expect(await form.getByLabel("Description for variant 2", {exact: true}).evaluate((field: HTMLTextAreaElement) => field.scrollHeight <= field.clientHeight + 1)).toBe(true);
  await form.getByLabel("row-gap for variant 2", {exact: true}).check();
  await form.getByRole("button", {name: "Add variant", exact: true}).click();
  await expect(form.getByLabel("ID for variant 3", {exact: true})).toBeFocused();
  await form.getByLabel("ID for variant 3", {exact: true}).fill("third");
  await form.getByRole("button", {name: "Move variant 3 up", exact: true}).click();
  await expect(form.getByLabel("ID for variant 2", {exact: true})).toHaveValue("third");
  await expect(form.getByLabel("ID for variant 2", {exact: true})).toBeFocused();
  await form.getByRole("button", {name: "Move variant 2 down", exact: true}).click();
  await form.getByRole("button", {name: "Remove variant 3", exact: true}).click();
  expect(JSON.parse(await raw.inputValue())).toEqual([{id: "plain"}, {id: "accent", description: "Café 🐟\nالعربية", tokens: ["row-gap"]}]);
  await expectNoAxeViolations(page);
  await save(); const saved = await hostFiles(page);
  for (const [path, bytes] of Object.entries(fixture)) if (path !== source && path !== "airframe.lock.json") expect(saved[path]).toBe(bytes);
  expect(saved[source]).toContain("# Preserve metadata");
  await openFiles(page, saved, "reopened variants"); await route();
  await openFolds(form);
  await expect(form.getByLabel("Description for variant 2", {exact: true})).toHaveValue("Café 🐟\nالعربية");
  await expect(form.getByLabel("row-gap for variant 2", {exact: true})).toBeChecked();
  await form.getByRole("button", {name: "Use no variants", exact: true}).click(); await save();
  const empty = await hostFiles(page); await openFiles(page, empty, "empty override"); await route();
  await openFolds(form);
  await expect(raw).toHaveValue("[]");
  await raw.fill("[");
  await form.getByLabel("Reset to shared variants", {exact: true}).check();
  await expect(raw).toBeDisabled(); await expect(form.getByRole("button", {name: "Add variant", exact: true})).toBeDisabled(); await save();
  const reset = await hostFiles(page); await openFiles(page, reset, "shared reset"); await route();
  await openFolds(form);
  expect(JSON.parse(await raw.inputValue())).toEqual([{id: "plain"}, {id: "accent", description: "", tokens: []}]);
  expect(reset[source]).not.toContain("variants:");
  for (const path of ["generated/Tokens.swift", "generated/Tokens.kt"]) { expect(saved[path]).toBeTruthy(); expect(empty[path]).toBe(saved[path]); expect(reset[path]).toBe(saved[path]); }
  expect(errors).toEqual([]); expect(csp).toEqual([]);
});

test("invalid variant definitions retain the draft and write nothing", async ({page}) => {
  await page.goto("./"); await openFiles(page, fixture); await page.evaluate(() => { location.hash = "#/components/row/edit"; });
  const form = page.getByRole("form", {name: "Edit component row", exact: true});
  await openFolds(form);
  const initial = await hostFiles(page);
  for (const draft of [[{id: "same"}, {id: "same"}], [{id: "plain", tokens: ["unowned"]}], [{id: ""}]]) {
    await form.locator('[id="field-variants"]').fill(JSON.stringify(draft));
    await form.getByRole("button", {name: "Preview", exact: true}).click();
    await expect(page.getByRole("region", {name: "Preview", exact: true})).toContainText("Nothing would be written");
    await expect(form.getByRole("button", {name: "Save", exact: true})).toBeDisabled();
    expect(JSON.parse(await form.locator('[id="field-variants"]').inputValue())).toEqual(draft); expect(await hostFiles(page)).toEqual(initial);
  }
  for (const field of ["description", "tokens"]) {
    const draft = [{id: "plain", [field]: null}];
    await form.locator('[id="field-variants"]').fill(JSON.stringify(draft));
    await form.getByRole("button", {name: "Preview", exact: true}).click();
    await expect(page.locator("main .edit__status")).toContainText(`${field} cannot be null; omit`);
    await expect(form.getByRole("button", {name: "Save", exact: true})).toBeDisabled();
    expect(JSON.parse(await form.locator('[id="field-variants"]').inputValue())).toEqual(draft);
    expect(await hostFiles(page)).toEqual(initial);
  }
  await page.emulateMedia({colorScheme: "dark", reducedMotion: "reduce"}); await expectNoAxeViolations(page);
});
