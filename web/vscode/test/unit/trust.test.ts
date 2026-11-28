// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Workspace trust: the extension declares itself fit for Restricted Mode
// because it only reads. Its sources run no program and write no file:
// they hold no process API and no file-system write, and the one edit
// they make (the quick fix) is a WorkspaceEdit the editor applies to the
// open document.

import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

const here = fileURLToPath(new URL("../../", import.meta.url));
const pkg = JSON.parse(readFileSync(join(here, "package.json"), "utf8")) as {
  activationEvents: string[];
  capabilities: { untrustedWorkspaces: { supported: boolean | string; description: string } };
};

const sources = readdirSync(join(here, "src"))
  .filter((f) => f.endsWith(".ts"))
  .map((f) => [f, readFileSync(join(here, "src", f), "utf8")] as const);

describe("workspace trust", () => {
  it("is declared supported, and the extension activates on airframe.yaml", () => {
    expect(pkg.capabilities.untrustedWorkspaces.supported).toBe(true);
    expect(pkg.capabilities.untrustedWorkspaces.description).toMatch(/never runs a program and never writes a file/);
    expect(pkg.activationEvents).toEqual(["workspaceContains:**/airframe.yaml"]);
  });

  it("no source runs a program or writes a file", () => {
    const forbidden = [
      /child_process/,
      /\bspawn\(/,
      /\bexecFile\(/,
      /createTask|ShellExecution|ProcessExecution|createTerminal/,
      /fs\.(writeFile|rename|delete|createDirectory|copy)\b/,
      /\bwriteFile(Sync)?\(/,
      /workspace\.applyEdit/,
    ];
    expect(sources.length).toBeGreaterThan(5);
    for (const [file, text] of sources) {
      for (const re of forbidden) expect(re.test(text), `${file} matches ${re}`).toBe(false);
    }
  });
});
