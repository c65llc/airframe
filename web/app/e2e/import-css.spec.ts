// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// File → Import CSS… (`airframe import css`): the dialog plans the import
// with the app's own core, shows its findings and summary, and writes the
// token files `airframe import css` writes for the same stylesheet.

import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import type { Page } from "@playwright/test";

import { expectNoAxeViolations, hostFiles, openFiles, readTestdata } from "./helpers.ts";
import { expect, test } from "./test.ts";

const cli = fileURLToPath(new URL(`../../../bin/${process.platform === "win32" ? "airframe.exe" : "airframe"}`, import.meta.url));
const fixture = readTestdata("import");
const config = fixture["airframe.yaml"] ?? "";
const theme = fixture["theme.css"] ?? "";

/** cliImport is what `airframe import css theme.css` writes into a project holding only airframe.yaml. */
function cliImport(): Record<string, string> {
  const dir = mkdtempSync(join(tmpdir(), "airframe-import-css-"));
  try {
    writeFileSync(join(dir, "airframe.yaml"), config);
    writeFileSync(join(dir, "theme.css"), theme);
    execFileSync(cli, ["--root", dir, "import", "css", join(dir, "theme.css")]);
    const out: Record<string, string> = {};
    for (const name of ["design-system/tokens/primitive.tokens.json", "design-system/tokens/semantic.tokens.json"]) out[name] = readFileSync(join(dir, name), "utf8");
    return out;
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

async function openDialog(page: Page) {
  await page.getByRole("banner").getByRole("button", { name: /^import/ }).click();
  await page.getByRole("menu", { name: "Project import" }).getByRole("menuitem", { name: "Import CSS…" }).click();
  const dialog = page.getByRole("dialog", { name: "Import CSS" });
  await expect(dialog).toBeVisible();
  return dialog;
}

test("Import CSS… writes the token files airframe import css writes", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, { "airframe.yaml": config }, "import");
  const dialog = await openDialog(page);
  await dialog.getByLabel("Stylesheets").setInputFiles({ name: "theme.css", mimeType: "text/css", buffer: Buffer.from(theme) });
  await expect(dialog.getByRole("status")).toContainText(/equivalent in \d+ environments/);
  await expect(dialog).toContainText("design-system/tokens/primitive.tokens.json");
  await expectNoAxeViolations(page);
  await dialog.getByRole("button", { name: "Import" }).click();
  await expect(dialog).toBeHidden();
  const files = await hostFiles(page);
  for (const [name, text] of Object.entries(cliImport())) expect(files[name], name).toBe(text);
});

test("Import CSS… lists a stylesheet's findings and imports nothing", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, { "airframe.yaml": config }, "import");
  const dialog = await openDialog(page);
  await dialog.getByLabel("Stylesheets").setInputFiles({ name: "bad.css", mimeType: "text/css", buffer: Buffer.from(":root { --a: var(--missing); }\n") });
  await expect(dialog.getByRole("list", { name: "Findings" })).toContainText("bad.css:1: error");
  await expect(dialog.getByRole("button", { name: "Import" })).toBeDisabled();

  // Reopened, the dialog starts over: the input holds no pick, so choosing the same file again is seen.
  await dialog.getByRole("button", { name: "Cancel" }).click();
  const again = await openDialog(page);
  await expect(again.getByLabel("Stylesheets")).toHaveValue("");
  await again.getByLabel("Stylesheets").setInputFiles({ name: "theme.css", mimeType: "text/css", buffer: Buffer.from(theme) });
  await expect(again.getByRole("status")).toContainText(/equivalent/);
});

test("Import CSS… asks before replacing existing token files, and closes when another project opens", async ({ page }) => {
  await page.goto("./");
  await openFiles(page, { "airframe.yaml": config, ...cliImport() }, "import");
  const dialog = await openDialog(page);
  await dialog.getByLabel("Stylesheets").setInputFiles({ name: "theme.css", mimeType: "text/css", buffer: Buffer.from(theme) });
  const importButton = dialog.getByRole("button", { name: "Import" });
  await expect(dialog.getByRole("status")).toContainText(/equivalent/);
  await expect(importButton).toBeDisabled();
  await dialog.getByRole("checkbox", { name: /Replace/ }).check();
  await expect(importButton).toBeEnabled();
  await openFiles(page, { "airframe.yaml": config }, "other");
  await expect(dialog).toBeHidden();
});
