// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Workspace trust: the extension declares itself fit for Restricted Mode
// because it runs no program and saves nothing. Its sources hold no
// process API and no file-system write, and save no document. The edits it
// makes are WorkspaceEdits the editor applies to its buffers, unsaved: the
// quick fix's to the open document, and the token panel's (panel.ts, the
// one source that applies an edit itself) to the files of an edit the user
// previewed and applied.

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
    expect(pkg.capabilities.untrustedWorkspaces.description).toMatch(
      /never runs a program and saves nothing itself: edits from the token panel stay unsaved for you to review/,
    );
    expect(pkg.activationEvents).toEqual(["workspaceContains:**/airframe.yaml", "onCommand:airframe.showTokens"]);
  });

  it("no source runs a program, writes a file or saves a document", () => {
    const forbidden = [
      /child_process/,
      /\bspawn\(/,
      /\bexecFile\(/,
      /createTask|ShellExecution|ProcessExecution|createTerminal/,
      /fs\.(writeFile|rename|delete|createDirectory|copy)\b/,
      /\bwriteFile(Sync)?\(/,
      /\.save\(|saveAll|files\.save/,
      // A createFile with contents writes them to disk.
      /contents\s*:/,
    ];
    expect(sources.length).toBeGreaterThan(5);
    for (const [file, text] of sources) {
      for (const re of forbidden) expect(re.test(text), `${file} matches ${re}`).toBe(false);
      // Only the token panel applies an edit itself.
      if (file !== "panel.ts") expect(/workspace\.applyEdit/.test(text), `${file} applies an edit`).toBe(false);
    }
  });
});
