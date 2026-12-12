// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Export for Figma (store.ts exportForFigma): the project menu's command
// writes the folder core.exportFigma builds, or keeps it for download on a
// view-only host, and says where it went.

import type { ExportFigmaResult, Files, LintReport } from "@c65llc/airframe-core";
import { afterEach, describe, expect, it, vi } from "vitest";

const exported = vi.hoisted(() => ({ result: null as ExportFigmaResult | null, error: null as Error | null }));

vi.mock("../../src/core.ts", () => ({
  getCore: () => ({
    lint: (): Promise<LintReport> => Promise.resolve({ version: 1, errors: [], warnings: [] }),
    exportFigma: (): Promise<ExportFigmaResult> => (exported.error ? Promise.reject(exported.error) : Promise.resolve(exported.result as ExportFigmaResult)),
  }),
}));

import { createMemoryHost } from "../../src/host/memory.ts";
import { shellHost } from "../../src/shell-adapter.ts";
import { app, exportForFigma } from "../../src/store.ts";

const project: Files = { "airframe.yaml": "version: 1\n", "design-system/generated/figma/IMPORT.md": "old\n" };
const dir = "design-system/generated/figma";
const folder: Files = {
  [`${dir}/IMPORT.md`]: "# Import into Figma\n",
  [`${dir}/Tokens/Value.tokens.json`]: "{}\n",
};
const ok = (configured: boolean): ExportFigmaResult => ({
  dir,
  configured,
  files: folder,
  diagnostics: { version: 1, errors: [], warnings: [] },
});

afterEach(() => {
  exported.result = null;
  exported.error = null;
  app.close();
  app.notice.value = null;
});

describe("Export for Figma", () => {
  it("is in the project menu, after the recent projects", () => {
    const entries = shellHost.menuAfterRecent();
    expect(entries[0]).toBe("separator");
    expect(entries[1]).toMatchObject({ label: "Export for Figma" });
  });

  it("writes the folder into the project and says how to import it", async () => {
    const host = createMemoryHost(project, { name: "p" });
    await app.open(host);
    exported.result = ok(false);
    await exportForFigma();
    const files = await host.readAll();
    expect(files[`${dir}/IMPORT.md`]).toBe("# Import into Figma\n");
    expect(files[`${dir}/Tokens/Value.tokens.json`]).toBe("{}\n");
    expect(app.notice.value).toBe(
      `Exported 2 files to ${dir}. In Figma, import its collections in the order ${dir}/IMPORT.md gives. ` +
        "To keep it current on every build, add a platform that emits figma to airframe.yaml.",
    );
  });

  it("does not suggest a platform when one already emits figma", async () => {
    await app.open(createMemoryHost(project, { name: "p" }));
    exported.result = ok(true);
    await exportForFigma();
    expect(app.notice.value).toBe(`Exported 2 files to ${dir}. In Figma, import its collections in the order ${dir}/IMPORT.md gives.`);
  });

  it("keeps the folder for download on a view-only host", async () => {
    await app.open(createMemoryHost(project, { name: "p", canWrite: false }));
    exported.result = ok(false);
    await exportForFigma();
    expect([...app.dirty.value].sort()).toEqual(Object.keys(folder).sort());
    expect(app.notice.value).toContain(`The Figma folder (${dir}, 2 files) is ready to download with your other changes.`);
  });

  it("writes nothing for a project that does not build, and says why", async () => {
    const host = createMemoryHost(project, { name: "p" });
    await app.open(host);
    exported.result = { ...ok(false), files: {} };
    await exportForFigma();
    expect((await host.readAll())[`${dir}/IMPORT.md`]).toBe("old\n");
    expect(app.notice.value).toMatch(/has errors, so it cannot be exported for Figma/);
  });

  it("says when the core fails", async () => {
    await app.open(createMemoryHost(project, { name: "p" }));
    exported.error = new Error("worker gone");
    await exportForFigma();
    expect(app.notice.value).toBe("Airframe could not export for Figma: worker gone");
  });
});
