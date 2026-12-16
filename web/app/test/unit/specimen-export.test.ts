// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Export Specimen Sheets (store.ts exportSpecimens): the project menu's
// command writes the sheets core.exportSpecimen renders, as `airframe
// specimen` does, or keeps them for download on a view-only host.

import type { ExportSpecimenResult, Files, LintReport } from "@c65llc/airframe-core";
import { afterEach, describe, expect, it, vi } from "vitest";

const exported = vi.hoisted(() => ({ result: null as ExportSpecimenResult | null, error: null as Error | null, run: null as (() => Promise<ExportSpecimenResult>) | null }));

vi.mock("../../src/core.ts", () => ({
  getCore: () => ({
    lint: (): Promise<LintReport> => Promise.resolve({ version: 1, errors: [], warnings: [] }),
    exportSpecimen: (): Promise<ExportSpecimenResult> =>
      exported.run ? exported.run() : (exported.error ? Promise.reject(exported.error) : Promise.resolve(exported.result as ExportSpecimenResult)),
  }),
}));

import { createMemoryHost } from "../../src/host/memory.ts";
import { shellHost } from "../../src/shell-adapter.ts";
import { app, exportSpecimens } from "../../src/store.ts";

const dir = "design-system/generated/specimen";
const project: Files = { "airframe.yaml": "version: 1\n", [`${dir}/colors.svg`]: "<svg/>\n" };
const sheets: Files = {
  [`${dir}/colors.svg`]: "<svg/>\n",
  [`${dir}/type.svg`]: "<svg>type</svg>\n",
  [`${dir}/spacing.svg`]: "<svg>spacing</svg>\n",
};
const ok = (): ExportSpecimenResult => ({ dir, files: sheets, diagnostics: { version: 1, errors: [], warnings: [] } });

afterEach(() => {
  exported.result = null;
  exported.error = null;
  exported.run = null;
  app.close();
  app.notice.value = null;
});

describe("Export Specimen Sheets", () => {
  it("is in the Project menu", async () => {
    await app.open(createMemoryHost(project, { name: "p" }));
    expect(shellHost.commands().find((c) => c.id === "export-specimen")).toMatchObject({ label: "Export Specimen Sheets", menu: "project" });
  });

  it("writes the sheets that changed into the project and says where", async () => {
    const host = createMemoryHost(project, { name: "p" });
    await app.open(host);
    exported.result = ok();
    await exportSpecimens();
    expect(await host.readAll()).toEqual({ ...project, ...sheets });
    expect(app.notice.value).toBe(`Exported 3 sheets to ${dir}.`);
  });

  it("keeps the changed sheets for download on a view-only host", async () => {
    await app.open(createMemoryHost(project, { name: "p", canWrite: false }));
    exported.result = ok();
    await exportSpecimens();
    expect([...app.dirty.value].sort()).toEqual([`${dir}/spacing.svg`, `${dir}/type.svg`]);
    expect(app.notice.value).toBe(`The specimen sheets (${dir}, 3 sheets) are ready to download with your other changes.`);
  });

  it("writes nothing for a project that does not load, and says why", async () => {
    const host = createMemoryHost(project, { name: "p" });
    await app.open(host);
    exported.result = { ...ok(), files: {} };
    await exportSpecimens();
    expect(await host.readAll()).toEqual(project);
    expect(app.notice.value).toMatch(/has errors, so its specimen sheets cannot be exported/);
  });

  it("says one sheet in the singular", async () => {
    await app.open(createMemoryHost(project, { name: "p" }));
    exported.result = { ...ok(), files: { [`${dir}/colors.svg`]: "<svg/>\n" } };
    await exportSpecimens();
    expect(app.notice.value).toBe(`Exported 1 sheet to ${dir}.`);
  });

  it("discards a late result after switching projects", async () => {
    let resolveExport!: (result: ExportSpecimenResult) => void;
    exported.run = vi.fn(() => new Promise<ExportSpecimenResult>((resolve) => (resolveExport = resolve)));
    await app.open(createMemoryHost(project, { name: "old" }));
    const exporting = exportSpecimens();
    await vi.waitFor(() => expect(exported.run).toHaveBeenCalledOnce());
    const newerHost = createMemoryHost(project, { name: "new" });
    await app.open(newerHost);
    app.notice.value = "Newer project notice";
    resolveExport(ok());
    await exporting;
    expect(app.notice.value).toBe("Newer project notice");
    expect(await newerHost.readAll()).toEqual(project);
  });

  it("says when the core fails", async () => {
    await app.open(createMemoryHost(project, { name: "p" }));
    exported.error = new Error("worker gone");
    await exportSpecimens();
    expect(app.notice.value).toBe(
      "Airframe could not export the specimen sheets: worker gone. Retry Export Specimen Sheets; if it keeps failing, reopen the project.",
    );
  });

  it("does nothing with no project open", async () => {
    await exportSpecimens();
    expect(app.notice.value).toBeNull();
  });
});
