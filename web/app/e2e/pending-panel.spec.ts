// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test, expect } from "./test.ts";

const component = "design-system/components/outline-row.yaml";
const files = {
  "airframe.yaml": "version: 1\ncontent: design-system\nplatforms:\n  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}\n  android: {emit: [kotlin], out: {kotlin: generated/Tokens.kt}, options: {package: example}}\n",
  "design-system/tokens/gap.tokens.json": '{"gap":{"$type":"number","$value":8}}',
  [component]: 'id: outline-row\nnoun: Outline row\nshared: true\ncontract:\n  properties:\n    text: {type: string, default: ""}\n',
};

test("read-only changes remain downloadable below a narrow toolbar", async ({ page }, testInfo) => {
  const temporary = mkdtempSync(join(tmpdir(), "airframe-pending-"));
  const folder = join(temporary, "fixture");
  try {
    for (const [name, text] of Object.entries(files)) {
      const file = join(folder, name); mkdirSync(dirname(file), { recursive: true }); writeFileSync(file, text);
    }
    await page.addInitScript(() => { delete (window as unknown as Record<string, unknown>)["showDirectoryPicker"]; });
    await page.goto("./");
    await page.locator('main.start input[type="file"]').setInputFiles(folder);
    await expect(page.getByRole("banner")).toContainText("View only");
    await page.evaluate(() => { location.hash = "#/components/outline-row/edit"; });
    const form = page.getByRole("form", { name: "Edit component outline-row", exact: true });
    await form.getByLabel("Default for text", { exact: true }).fill("Queued narrow edit");
    await form.getByRole("button", { name: "Preview", exact: true }).click();
    await expect(form.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
    await form.getByRole("button", { name: "Save", exact: true }).click();
    const pending = page.getByRole("banner").getByRole("button", { name: /^Not saved to disk/ });
    await expect(pending).toBeVisible();
    for (const width of [900, 390]) {
      await page.setViewportSize({ width, height: 844 });
      await pending.click();
      const panel = page.getByRole("region", { name: "Changes not saved to disk", exact: true });
      const download = panel.getByRole("button", { name: "Download changes", exact: true });
      await expect(download).toBeInViewport({ ratio: 1 });
      await testInfo.attach(`pending-${width}`, { body: await page.screenshot(), contentType: "image/png" });
      if (width === 900) {
        await panel.press("Escape"); await expect(panel).toBeHidden();
      } else {
        await panel.press("Escape"); await expect(panel).toBeHidden();
        await expect(pending).toBeFocused();
        await pending.press("Enter");
        await expect(download).toBeInViewport({ ratio: 1 });
        const started = page.waitForEvent("download"); await download.click();
        const result = await started; expect(await result.failure()).toBeNull();
      }
    }
    expect(readFileSync(join(folder, component), "utf8")).toBe(files[component]);
  } finally { rmSync(temporary, { recursive: true, force: true }); }
});
