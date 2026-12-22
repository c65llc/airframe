// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { createHash } from "node:crypto";
import { test, expect } from "./test.ts";
import { openFolds, openFiles, hostFiles } from "./helpers.ts";

const component = "design-system/components/outline-row.yaml";
const base = {
  "airframe.yaml": "version: 1\ncontent: design-system\nmodes:\n  density: {values: [standard, compact], base: standard, binding: runtime, group: input, web: {attr: data-density}}\n",
  "design-system/tokens/base.tokens.json": '{"foundation-size":{"$type":"number","$value":6}}',
  [component]: `id: outline-row
shared: true
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
  states: {disabled: {enabled: false}}
  events: {commit: [text]}
`,
};
// The public BaseDigest format: sorted sha256sum lines, then their SHA-256.
const lines = Object.entries(base).sort(([a], [b]) => a.localeCompare(b)).map(([name, text]) => `${createHash("sha256").update(text).digest("hex")}  ${name}\n`).join("");
const pin = { name: "foundation", repo: "https://github.com/c65llc/airframe", commit: "a".repeat(40), path: "", digest: `sha256:${createHash("sha256").update(lines).digest("hex")}` };
const fixture = {
  "airframe.yaml": `version: 1
content: design-system
extends: {name: foundation, repo: https://github.com/c65llc/airframe, commit: ${pin.commit}}
platforms:
  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}
  android: {emit: [kotlin], out: {kotlin: generated/Colors.kt}, options: {package: example, sharedOut: generated/Tokens.kt}}
`,
  "airframe.lock.json": JSON.stringify({ version: 1, extends: pin }),
  "design-system/tokens/app.tokens.json": '{"gap":{"$type":"number","$value":8}}',
  [component]: "# Preserve local metadata\nid: outline-row\nnoun: Local row\nshared: true\n",
  ...Object.fromEntries(Object.entries(base).map(([name, text]) => [`.airframe/base/foundation/${name}`, text])),
};

for (const [key, value] of [
  ["properties", '{"text":{"type":"string","default":"Café 🐟"},"enabled":{"type":"boolean","default":true}}'],
  ["states", '{"disabled":{"enabled":false},"active":{"enabled":true}}'],
  ["events", '{"commit":["text"],"cancel":["text"]}'],
] as const) {
  test(`first inherited contract ${key} edit preserves the other definitions and native APIs`, async ({ page }) => {
    await page.goto("./"); await openFiles(page, fixture);
    await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
    const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
    await openFolds(form);
    await form.locator(`[id="field-contract.${key}"]`).fill(value);
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
    await form.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
    const saved = await hostFiles(page);
    for (const name of ["properties:", "states:", "events:", "# Preserve local metadata"]) expect(saved[component]).toContain(name);
    expect(saved["generated/Tokens.swift"]).toContain("case commit");
    expect(saved["generated/Tokens.swift"]).toContain("case disabled");
    expect(saved["generated/Tokens.kt"]).toContain("Commit");
    expect(saved["generated/Tokens.kt"]).toContain("Disabled");
    for (const name of Object.keys(base)) expect(saved[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
    await openFiles(page, saved, "reopened inherited contract");
    await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
    await openFolds(form);
    await expect(form.locator('[id="field-contract.properties"]')).toHaveValue(/text/);
    await expect(form.locator('[id="field-contract.states"]')).toHaveValue(/disabled/);
    await expect(form.locator('[id="field-contract.events"]')).toHaveValue(/commit/);
  });
}

test("an inherited axis opens with its full effective definition and supports a selector-only override", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.getByRole("link", { name: "Modes", exact: true }).click();
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  const form = page.getByRole("form", { name: "Edit axis density", exact: true });
  await openFolds(form);
  await expect(form.locator('[id="field-values"]')).toHaveValue('["standard","compact"]');
  await expect(form.locator('[id="field-base"]')).toHaveValue("standard");
  await expect(form.locator('[id="field-binding"]')).toHaveValue("runtime");
  await expect(form.locator('[id="field-group"]')).toHaveValue("input");
  await form.locator('[id="field-web"]').fill('{"attr":"data-spacing"}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  expect(saved["airframe.yaml"]).toContain("data-spacing");
  for (const name of Object.keys(base)) expect(saved[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
  await openFiles(page, saved, "reopened inherited mode override");
  await page.evaluate(() => { location.hash = "#/modes"; });
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  await openFolds(form);
  await expect(form.locator('[id="field-values"]')).toHaveValue('["standard","compact"]');
  await expect(form.locator('[id="field-web"]')).toHaveValue(/data-spacing/);
});


test("inherited axis origins update after override and reset, including reopen", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.getByRole("link", { name: "Modes", exact: true }).click();
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  const form = page.getByRole("form", { name: "Edit axis density", exact: true });
  await openFolds(form);
  await expect(page.getByText("Inherited from foundation. Changes create a local override.", { exact: true })).toBeVisible();
  await expect(form.getByRole("checkbox", { name: "Remove this axis", exact: true })).toHaveCount(0);
  await expect(form.getByRole("checkbox", { name: "Reset to shared definition", exact: true })).toHaveCount(0);
  await form.locator('[id="field-web"]').fill('{"attr":"data-spacing"}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Overrides foundation. Reset restores the shared definition.", { exact: true })).toBeVisible();
  const overridden = await hostFiles(page);
  await openFiles(page, overridden, "reopened axis override origin");
  await page.evaluate(() => { location.hash = "#/modes"; });
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  await openFolds(form);
  await form.getByRole("checkbox", { name: "Reset to shared definition", exact: true }).check();
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Inherited from foundation. Changes create a local override.", { exact: true })).toBeVisible();
  await expect(form.locator('[id="field-web"]')).toHaveValue(/data-density/);
  const reset = await hostFiles(page);
  expect(reset["airframe.yaml"]).not.toContain("data-spacing");
  for (const name of Object.keys(base)) expect(reset[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
  await openFiles(page, reset, "reopened reset axis origin");
  await page.evaluate(() => { location.hash = "#/modes"; });
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  await openFolds(form);
  await expect(form.locator('[id="field-web"]')).toHaveValue(/data-density/);
  await expect(page.getByText("Inherited from foundation. Changes create a local override.", { exact: true })).toBeVisible();
});


test("file-backed base axes explain their required local declaration and offer no destructive reset", async ({ page }) => {
  const config = "version: 1\ncontent: design-system\nmodes:\n  density: {values: from densities.yaml, binding: runtime}\n";
  const fileBase = { ...base, "airframe.yaml": config };
  const digestLines = Object.entries(fileBase).sort(([a], [b]) => a.localeCompare(b)).map(([name, text]) => `${createHash("sha256").update(text).digest("hex")}  ${name}\n`).join("");
  const filePin = { ...pin, digest: `sha256:${createHash("sha256").update(digestLines).digest("hex")}` };
  const files = {
    ...fixture,
    ...Object.fromEntries(Object.entries(fileBase).map(([name, text]) => [`.airframe/base/foundation/${name}`, text])),
    "airframe.yaml": fixture["airframe.yaml"] + "modes:\n  density: {values: from densities.yaml, binding: runtime}\n",
    "airframe.lock.json": JSON.stringify({ version: 1, extends: filePin }),
  };
  await page.goto("./"); await openFiles(page, files);
  await page.getByRole("link", { name: "Modes", exact: true }).click();
  await page.getByRole("combobox", { name: "Existing axis", exact: true }).selectOption("density");
  const form = page.getByRole("form", { name: "Edit axis density", exact: true });
  await openFolds(form);
  await expect(page.getByText("Declared locally from foundation. This file-backed axis requires a local declaration.", { exact: true })).toBeVisible();
  await expect(form.getByRole("checkbox", { name: "Reset to shared definition", exact: true })).toHaveCount(0);
  await expect(form.getByRole("checkbox", { name: "Remove this axis", exact: true })).toHaveCount(0);
  await expect(form.locator('[id="field-values"]')).toHaveValue('"from densities.yaml"');
});

test("runtime contract override can reset to the shared API while preserving local inventory", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  const inherited = page.getByText("Runtime contract inherited from foundation. Changes create a local override.", { exact: true });
  await expect(inherited).toBeVisible();
  await expect(form.getByRole("checkbox", { name: "Reset to shared runtime contract", exact: true })).toHaveCount(0);
  await form.locator('[id="field-description"]').fill("Local description");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const baseline = await hostFiles(page);
  await form.locator('[id="field-contract.properties"]').fill('{"text":{"type":"string","default":"Café 🐟"},"enabled":{"type":"boolean","default":true}}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Runtime contract overrides foundation. Reset restores shared properties, states and events.", { exact: true })).toBeVisible();
  const saved = await hostFiles(page);
  expect(saved["generated/Tokens.swift"]).toContain("Café");
  expect(saved["generated/Tokens.kt"]).toContain("Café");
  await openFiles(page, saved, "reopened runtime contract override");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await form.getByRole("checkbox", { name: "Reset to shared runtime contract", exact: true }).check();
  await form.locator('[id="field-description"]').fill("Description survives reset");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(inherited).toBeVisible();
  const reset = await hostFiles(page);
  expect(reset[component]).not.toContain("contract:");
  expect(reset[component]).toContain("Description survives reset");
  expect(reset[component]).toContain("Local row");
  expect(reset[component]).toContain("# Preserve local metadata");
  for (const name of Object.keys(base)) expect(reset[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
  expect(reset["generated/Tokens.swift"]).toBe(baseline["generated/Tokens.swift"]);
  expect(reset["generated/Tokens.kt"]).toBe(baseline["generated/Tokens.kt"]);
  await openFiles(page, reset, "reopened shared runtime contract");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(inherited).toBeVisible();
  expect(JSON.parse(await form.locator('[id="field-contract.properties"]').inputValue()).text.default).toBe("");
});

test("editing a fully inherited component creates its first local override", async ({ page }) => {
  const files = Object.fromEntries(Object.entries(fixture).filter(([name]) => name !== component));
  await page.goto("./"); await openFiles(page, files);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  await expect(page.getByText("Runtime contract inherited from foundation. Changes create a local override.", { exact: true })).toBeVisible();
  await form.locator('[id="field-contract.properties"]').fill('{"text":{"type":"string","default":"First local 🐟"},"enabled":{"type":"boolean","default":true}}');
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  // The new component has no ruling, which Save says once the draft is checked.
  await form.getByRole("button", { name: "Save with 1 new error", exact: true }).click();
  await expect(page.getByText("Runtime contract overrides foundation. Reset restores shared properties, states and events.", { exact: true })).toBeVisible();
  const saved = await hostFiles(page);
  expect(saved[component]).toContain("contract:");
  expect(saved[component]).toContain("First local");
  expect(saved["generated/Tokens.swift"]).toContain("case commit");
  expect(saved["generated/Tokens.kt"]).toContain("Disabled");
  for (const name of Object.keys(base)) expect(saved[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
  await openFiles(page, saved, "reopened first local component");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(form.locator('[id="field-contract.properties"]')).toHaveValue(/First local/);
});

test("native default controls create an inherited override and reset without changing shared files", async ({ page }) => {
  await page.goto("./"); await openFiles(page, fixture);
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
  await openFolds(form);
  await form.getByLabel("Default for text", { exact: true }).fill("Local typed default");
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const saved = await hostFiles(page);
  for (const name of Object.keys(base)) expect(saved[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
  await openFiles(page, saved, "reopened typed override");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(form.getByLabel("Default for text", { exact: true })).toHaveValue("Local typed default");
  await form.getByRole("checkbox", { name: "Reset to shared runtime contract", exact: true }).check();
  await expect(form.getByLabel("Default for text", { exact: true })).toBeDisabled();
  await expect(form.locator('[id="field-contract.properties"]')).toBeDisabled();
  await form.getByRole("button", { name: "Preview", exact: true }).click();
  await form.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.locator("main .edit__status")).toHaveText(/^Saved:/);
  const reset = await hostFiles(page);
  expect(reset[component]).not.toContain("contract:");
  for (const name of Object.keys(base)) expect(reset[`.airframe/base/foundation/${name}`]).toBe(base[name as keyof typeof base]);
  await openFiles(page, reset, "reopened shared defaults");
  await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
  await openFolds(form);
  await expect(form.getByLabel("Default for text", { exact: true })).toHaveValue("");
});
