// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Export for Figma (store.ts exportForFigma): the project menu's command
// writes the folder core.exportFigma builds, or keeps it for download on a
// view-only host, and says where it went.

import type { ExportFigmaResult, Files, LintReport } from "@c65llc/airframe-core";
import { afterEach, describe, expect, it, vi } from "vitest";

const exported = vi.hoisted(() => ({ result: null as ExportFigmaResult | null, error: null as Error | null, run: null as (() => Promise<ExportFigmaResult>) | null }));

vi.mock("../../src/core.ts", () => ({
  getCore: () => ({
    lint: (): Promise<LintReport> => Promise.resolve({ version: 1, errors: [], warnings: [] }),
    exportFigma: (): Promise<ExportFigmaResult> =>
      exported.run ? exported.run() : (exported.error ? Promise.reject(exported.error) : Promise.resolve(exported.result as ExportFigmaResult)),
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
  exported.run = null;
  app.close();
  app.notice.value = null;
});

describe("Export for Figma", () => {
  it("is in the Project menu, after a separator", async () => {
    await app.open(createMemoryHost(project, { name: "p" }));
    expect(shellHost.commands().find((c) => c.id === "export-figma")).toMatchObject({ label: "Export for Figma", menu: "project", separator: true });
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

  it.each(["failure", "invalid project", "success"])("discards a late %s after switching projects", async (completion) => {
    let resolveExport!: (result: ExportFigmaResult) => void;
    let rejectExport!: (error: Error) => void;
    const deferred = new Promise<ExportFigmaResult>((resolve, reject) => {
      resolveExport = resolve;
      rejectExport = reject;
    });
    exported.run = vi.fn(() => deferred);
    await app.open(createMemoryHost(project, { name: "old" }));
    const exporting = exportForFigma();
    await vi.waitFor(() => expect(exported.run).toHaveBeenCalledOnce());
    const newerHost = createMemoryHost(project, { name: "new" });
    await app.open(newerHost);
    app.notice.value = "Newer project notice";
    if (completion === "failure") rejectExport(new Error("old worker failed"));
    else resolveExport(completion === "invalid project" ? { ...ok(false), files: {} } : ok(false));
    await exporting;
    expect(app.notice.value).toBe("Newer project notice");
    expect(await newerHost.readAll()).toEqual(project);
  });

  it("says when the core fails", async () => {
    await app.open(createMemoryHost(project, { name: "p" }));
    exported.error = new Error("worker gone");
    await exportForFigma();
    expect(app.notice.value).toBe("Airframe could not export for Figma: worker gone. Retry Export for Figma; if it keeps failing, reopen the project.");
  });
});
