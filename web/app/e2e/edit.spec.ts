// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Diff and editing: a diff against a second folder and against an imported
// `airframe diff --format json`; an edit previewed and saved through the
// memory host, through the File System Access host in Chromium (over the
// origin-private file system, as Playwright cannot drive the folder
// picker), and kept for download by the view-only host in Firefox and
// WebKit; a save refused because the record changed on disk; untrusted
// text in the preview and the diff; and axe in both themes.

import { execFileSync } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import type { Page } from "@playwright/test";
import { strFromU8, unzipSync } from "fflate";

import { openFolds, expectNoAxeViolations, hostFiles, openConsumers, putFile, toDarkTheme } from "./helpers.ts";
import { expect, test } from "./test.ts";

const repo = fileURLToPath(new URL("../../../", import.meta.url));
const cli = join(repo, "bin", "airframe");
const consumers = join(repo, "testdata", "consumers");
const SEMANTIC = "design-system/tokens/semantic.tokens.json";

/** Markup that would run if it were ever parsed as HTML or SVG. */
const EVIL = "<svg onload=alert(1)><script>alert(2)</script></svg><img src=x onerror=alert(3)>";

/** copyConsumers copies testdata/consumers to a new folder, with change applied to the semantic tokens. */
function copyConsumers(change: (text: string) => string = (t) => t): { dir: string; done(): void } {
  const root = mkdtempSync(join(tmpdir(), "airframe-e2e-"));
  const dir = join(root, "consumers");
  cpSync(consumers, dir, { recursive: true });
  rmSync(join(dir, "scan.golden.json"));
  const path = join(dir, SEMANTIC);
  writeFileSync(path, change(readFileSync(path, "utf8")));
  return { dir, done: () => rmSync(root, { recursive: true, force: true }) };
}

/** watchDialogs records any alert, confirm or prompt: untrusted text must never open one. */
function watchDialogs(page: Page): string[] {
  const seen: string[] = [];
  page.on("dialog", (d) => {
    seen.push(d.message());
    void d.dismiss();
  });
  return seen;
}

async function go(page: Page, hash: string): Promise<void> {
  await page.evaluate((h) => {
    location.hash = h;
  }, hash);
}

/** editDescription opens a token's edit page, sets its description and previews. */
async function editDescription(page: Page, token: string, text: string): Promise<void> {
  await go(page, `#/tokens/${token}/edit`);
  const form = page.getByRole("form", { name: `Edit token ${token}` });
  await openFolds(form);
  await form.getByRole("textbox", { name: /^Description/ }).fill(text);
  await form.getByRole("button", { name: "Preview" }).click();
  await expect(page.getByRole("heading", { name: "Preview" })).toBeVisible({ timeout: 30_000 });
}

/** editStatus is the edit page's own status line (the header has a status of its own). */
function editStatus(page: Page) {
  return page.locator("main .edit__status");
}

async function expectNothingRan(page: Page, dialogs: string[]): Promise<void> {
  await page.waitForTimeout(250); // an image error or onload would have fired by now
  expect(dialogs).toEqual([]);
  expect(await page.locator('main img[src="x"], main svg script, main script').count()).toBe(0);
}

test.describe("Edit", () => {
  test("a token edit previews the core's diff and lint change, then saves sources and outputs to the memory host", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/tokens/accent/edit");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Edit token accent");
    const form = page.getByRole("form", { name: "Edit token accent" });
    await openFolds(form);
    // The form starts from the token as the core reports it.
    await expect(form.getByRole("textbox", { name: /^Value/ })).toHaveValue('"{blue.500}"');
    await form.getByRole("textbox", { name: /^Value/ }).fill('"{gray.900}"');
    await form.getByRole("button", { name: "Preview" }).click();
    const diff = page.getByRole("region", { name: "Preview" });
    await expect(diff.getByLabel(`Changes to ${SEMANTIC}`)).toContainText('+    "$value": "{gray.900}"');
    await expect(diff.getByLabel(`Changes to ${SEMANTIC}`)).toContainText('-    "$value": "{blue.500}"');
    const outputs = diff.locator("details").filter({ hasText: /\d+ regenerated outputs/ });
    await outputs.locator("summary").click();
    await expect(outputs.getByLabel("Changes to web/src/generated/tokens.css")).toContainText("--accent: var(--gray-900);");
    await expect(diff.getByRole("heading", { name: "Lint" })).toBeVisible();
    await expectNoAxeViolations(page);
    await toDarkTheme(page);
    await expectNoAxeViolations(page);

    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(editStatus(page)).toHaveText(/^Saved: wrote \d+ files\. Undo$/);
    const files = await hostFiles(page);
    expect(files[SEMANTIC]).toContain('"$value": "{gray.900}"');
    expect(files["web/src/generated/tokens.css"]).toContain("--accent: var(--gray-900);");
    // The form now starts from the saved token.
    await expect(form.getByRole("textbox", { name: /^Value/ })).toHaveValue('"{gray.900}"');
  });

  test("findings an edit resolves are listed muted and struck through, not as errors", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/tokens/hairline/edit");
    const form = page.getByRole("form", { name: "Edit token hairline" });
    await openFolds(form);
    await form.getByRole("textbox", { name: /^Value/ }).fill('"{space.2}"');
    await form.getByRole("button", { name: "Preview" }).click();
    const resolved = page.locator(".edit__findings--resolved");
    // The literal it fixes, among the stale outputs the regenerated ones fix.
    const literal = resolved.locator("li").filter({ hasText: "literal-in-semantic" });
    await expect(literal).toHaveCount(1);
    await expect(literal.locator("s")).toBeVisible();
    await expect(resolved.locator(".finding__severity")).toHaveCount(0);
    await expectNoAxeViolations(page);
  });

  test("a component edit saves every field it changed", async ({ page }) => {
    await openConsumers(page);
    await go(page, "#/components/button/edit");
    const form = page.getByRole("form", { name: "Edit component button" });
    await openFolds(form);
    await form.getByRole("textbox", { name: /^Noun/ }).fill("Button");
    await form.getByRole("textbox", { name: /^Web implementation/ }).fill("n/a: the web uses the platform's button");
    await form.getByRole("button", { name: "Preview" }).click();
    await expect(page.getByLabel("Changes to design-system/components/button.yaml")).toContainText("+noun: Button");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(editStatus(page)).toHaveText(/^Saved: wrote \d+ files\. Undo$/);
    await go(page, "#/components");
    const row = page.getByRole("row").filter({ has: page.getByRole("link", { name: "button" }) });
    await expect(row).toContainText("n/a: the web uses the platform's button");
    await expect(row.getByRole("cell", { name: "missing" })).toHaveCount(3);
  });

  test("a save whose record changed on disk since the preview is refused, and reload offered", async ({ page }) => {
    await openConsumers(page);
    await editDescription(page, "accent", "The brand colour.");
    const outside = (await hostFiles(page))[SEMANTIC]?.replace('"{blue.500}"', '"{gray.50}"') ?? "";
    await putFile(page, SEMANTIC, outside); // an agent or editor wrote it meanwhile
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(editStatus(page)).toContainText("changed on disk");
    expect((await hostFiles(page))[SEMANTIC]).toBe(outside);
    const toast = page.locator(".toast").filter({ hasText: "changed on disk; reload" });
    await expect(toast).toBeVisible();
    await toast.getByRole("button", { name: "Reload" }).click();
    await expect(page.locator(".toast").filter({ hasText: "Reloaded: changed on disk" })).toBeVisible();
    await expect(page.getByRole("textbox", { name: /^Value/ })).toHaveValue('"{gray.50}"');
  });

  test("untrusted text in the preview is shown as text and runs nothing", async ({ page }) => {
    const dialogs = watchDialogs(page);
    await openConsumers(page);
    await editDescription(page, "accent", EVIL);
    await expect(page.getByLabel(`Changes to ${SEMANTIC}`)).toContainText(`"$description": "${EVIL}"`);
    await expectNothingRan(page, dialogs);
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(editStatus(page)).toHaveText(/^Saved: wrote \d+ files\. Undo$/);
    await go(page, "#/tokens/accent");
    await expect(page.getByRole("complementary", { name: "accent" }).getByText(EVIL)).toBeVisible({ timeout: 30_000 });
    await expectNothingRan(page, dialogs);
  });

  test("Chromium writes in place through the File System Access host", async ({ page, browserName }) => {
    test.skip(browserName !== "chromium", "the folder picker is Chromium's");
    const files: Record<string, string> = {};
    const copy = copyConsumers();
    try {
      for (const p of execFileSync("find", [".", "-type", "f"], { cwd: copy.dir, encoding: "utf8" }).trim().split("\n")) {
        files[p.slice(2)] = readFileSync(join(copy.dir, p), "utf8");
      }
    } finally {
      copy.done();
    }
    await page.goto("./");
    // A real directory handle on the origin-private file system, handed to
    // the app where the picker would hand it the user's folder.
    await page.evaluate(async (f) => {
      const root = await navigator.storage.getDirectory();
      const dir = await root.getDirectoryHandle("consumers", { create: true });
      for (const [path, text] of Object.entries(f)) {
        const parts = path.split("/");
        let d = dir;
        for (const p of parts.slice(0, -1)) d = await d.getDirectoryHandle(p, { create: true });
        const w = await (await d.getFileHandle(parts.at(-1) as string, { create: true })).createWritable();
        await w.write(text);
        await w.close();
      }
      (window as unknown as { showDirectoryPicker: () => Promise<FileSystemDirectoryHandle> }).showDirectoryPicker = () =>
        Promise.resolve(dir);
    }, files);
    await page.getByRole("button", { name: "Open folder…" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Tokens", { timeout: 30_000 });
    await editDescription(page, "accent", "Written in place.");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(editStatus(page)).toHaveText(/^Saved: wrote \d+ files\. Undo$/);
    const onDisk = await page.evaluate(async (path) => {
      let d = await (await navigator.storage.getDirectory()).getDirectoryHandle("consumers");
      const parts = path.split("/");
      for (const p of parts.slice(0, -1)) d = await d.getDirectoryHandle(p);
      return (await (await d.getFileHandle(parts.at(-1) as string)).getFile()).text();
    }, SEMANTIC);
    expect(onDisk).toContain('"$description": "Written in place."');
  });

  test("Firefox and WebKit keep the edit for download, sources and outputs together", async ({ page, browserName }) => {
    test.skip(browserName === "chromium", "Chromium edits in place");
    const copy = copyConsumers();
    try {
      await page.goto("./");
      await page.locator('main.start input[type="file"]').setInputFiles(copy.dir);
      await expect(page.getByRole("heading", { level: 1 })).toHaveText("Tokens", { timeout: 30_000 });
      await editDescription(page, "accent", "Kept for download.");
      await page.getByRole("button", { name: "Save", exact: true }).click();
      await expect(editStatus(page)).toContainText("Kept for download");
      await page.getByRole("button", { name: /^Not saved to disk \(\d+\)$/ }).click();
      const downloading = page.waitForEvent("download");
      await page.getByRole("button", { name: "Download changes" }).click();
      const download = await downloading;
      expect(download.suggestedFilename()).toBe("consumers-changes.zip");
      const zip = unzipSync(readFileSync(await download.path()));
      expect(strFromU8(zip[SEMANTIC] as Uint8Array)).toContain('"$description": "Kept for download."');
      expect(Object.keys(zip)).toContain("web/src/generated/tokens.css");
    } finally {
      copy.done();
    }
  });
});

test.describe("Diff", () => {
  test("against a second folder: the core's added, removed and changed tokens, swatches before and after, text as text", async ({ page }) => {
    const dialogs = watchDialogs(page);
    // The other folder is the older version: the open example is head.
    const other = copyConsumers((t) => {
      const doc = JSON.parse(t) as Record<string, Record<string, unknown>>;
      (doc["accent"] as Record<string, unknown>)["$value"] = "{gray.900}";
      (doc["accent"] as Record<string, unknown>)["$description"] = EVIL;
      doc["old-token"] = { $type: "dimension", $value: { value: 3, unit: "px" }, $extensions: { "com.c65llc.airframe": { tier: "semantic" } } };
      delete doc["hairline"];
      return JSON.stringify(doc, null, 2) + "\n";
    });
    try {
      await openConsumers(page);
      await go(page, "#/diff");
      await expect(page.getByText("comparing with a git ref is the CLI's")).toBeVisible();
      await page.getByLabel("The folder to compare with").setInputFiles(other.dir);
      const status = page.getByRole("status").filter({ hasText: "From the folder" });
      await expect(status).toContainText("1 added, 1 removed", { timeout: 30_000 });
      await expect(page.getByRole("table", { name: "Added tokens with their base value" })).toContainText("hairline");
      await expect(page.getByRole("table", { name: "Removed tokens with their base value" })).toContainText("old-token");
      const accent = page.getByRole("table", { name: "How accent changed" });
      const value = accent.getByRole("row", { name: /value at base/ });
      await expect(value.locator(".value__hex")).toHaveCount(2); // before and after, each with its hex
      await expect(accent.getByRole("row", { name: /description/ })).toContainText(EVIL);
      await expectNothingRan(page, dialogs);
      await expectNoAxeViolations(page);
      await toDarkTheme(page);
      await expectNoAxeViolations(page);
    } finally {
      other.done();
    }
  });

  test("an imported `airframe diff --format json` is shown as the CLI wrote it", async ({ page }) => {
    // A real report: the CLI's diff of a git checkout against its HEAD.
    const work = copyConsumers();
    const out = join(work.dir, "..", "diff.json");
    try {
      const git = (...args: string[]) =>
        execFileSync("git", ["-c", "user.name=e2e", "-c", "user.email=e2e@example.invalid", ...args], { cwd: work.dir });
      git("init", "-q");
      git("add", "-A");
      git("commit", "-q", "-m", "base");
      const path = join(work.dir, SEMANTIC);
      writeFileSync(path, readFileSync(path, "utf8").replace('"{blue.500}"', '"{gray.900}"'));
      writeFileSync(out, execFileSync(cli, ["--root", work.dir, "diff", "--format", "json", "HEAD"], { encoding: "utf8" }));
      await openConsumers(page);
      await go(page, "#/diff");
      await page.getByLabel("Import a diff JSON…").setInputFiles(out);
      await expect(page.getByRole("status").filter({ hasText: "Imported" })).toContainText(/from HEAD \([0-9a-f]{7}\) to the working tree/);
      await expect(page.getByRole("heading", { name: "accent" })).toBeVisible();
      await page.getByLabel("Import a diff JSON…").setInputFiles({ name: "x.json", mimeType: "application/json", buffer: Buffer.from("{}") });
      await expect(page.getByRole("alert")).toHaveText("That file is not a report from airframe diff --format json (version 1).");
      // A report that looks right at the top but whose sides and entries are
      // not diff's is refused as a whole, with the same clear message, and
      // the page stays usable.
      const malformed = '{"version":1,"added":[],"removed":[],"renamed":[],"changed":[{"name":"x"}],"from":null,"to":{}}';
      await page.getByLabel("Import a diff JSON…").setInputFiles({ name: "bad.json", mimeType: "application/json", buffer: Buffer.from(malformed) });
      await expect(page.getByRole("alert")).toHaveText("That file is not a report from airframe diff --format json (version 1).");
      await expect(page.getByRole("heading", { level: 1 })).toHaveText("Diff");
    } finally {
      work.done();
    }
  });
});
