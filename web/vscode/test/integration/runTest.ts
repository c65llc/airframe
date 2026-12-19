// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Gantry's web/vscode. Runs the integration suites in VS Code
// 1.105.0, the oldest version engines.vscode allows, downloaded by
// @vscode/test-electron, so a run is the same on every machine. Each suite
// opens its own workspace, built fresh from testdata/.

import { spawn } from "node:child_process";
import { mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

import { downloadAndUnzipVSCode, runTests } from "@vscode/test-electron";
import type { TestOptions } from "@vscode/test-electron";

import { buildFixtures } from "../fixtures/fixtures.ts";
import { createTestProfile } from "./profiles.ts";

const VERSION = "1.105.0";

// Bundled into dist-test/, so the package is one folder up.
const extension = resolve(__dirname, "..");
const testdata = resolve(extension, "../../testdata");
// make build writes bin/airframe.exe on Windows.
const cli = resolve(extension, `../../bin/airframe${process.platform === "win32" ? ".exe" : ""}`);
// Complete diagnostic profiles are retained here; native runs use short temp paths (#235).
const results = join(extension, "test-results");

async function main(): Promise<void> {
  // The long path: on Windows tmpdir() can be an 8.3 short name
  // (C:\Users\RUNNER~1\…), which is not the path VS Code reports for the
  // workspace it opens, so a suite's own Uris would match no project.
  const out = realpathSync.native(mkdtempSync(join(tmpdir(), "airframe-vscode-")));
  rmSync(results, { recursive: true, force: true });
  try {
    const fixtures = buildFixtures(testdata, out);
    for (const [suite, workspace, trusted] of [
      ["diagnostics", fixtures.single, true],
      ["figma", fixtures.figma, true],
      ["tokens", fixtures.tokens, true],
      ["hostile", fixtures.hostile, true],
      ["restricted", fixtures.restricted, false],
      ["perf", fixtures.perf, true],
      ["panel", fixtures.panel, true],
      ["components", fixtures.components, true],
      ["contrast", fixtures.contrast, true],
      // A .code-workspace, not a folder: VS Code opens its roots as one multi-root workspace.
      ["multiroot", fixtures.multiroot, true],
    ] as const) {
      // AIRFRAME_SUITES=a,b runs only those suites, for a quick loop on one.
      const only = process.env["AIRFRAME_SUITES"]?.split(",");
      if (only && !only.includes(suite)) continue;
      console.log(`suite ${suite}: ${workspace}`);
      const nativeProfile = createTestProfile(join(results, suite));
      const profile = nativeProfile.userDataDir;
      try {
        // Restricted Mode: trust stays on, and the folder, never trusted
        // before, opens untrusted with no prompt to ask.
        mkdirSync(join(profile, "User"), { recursive: true });
        writeFileSync(
          join(profile, "User", "settings.json"),
          JSON.stringify({
            "security.workspace.trust.startupPrompt": "never",
            "security.workspace.trust.banner": "never",
            "workbench.startupEditor": "none",
            // Existing-project deletion must work without recursive workspace events (#345).
            ...(suite === "panel" ? {"files.watcherExclude":{"**/gone/**":true}} : {}),
          }),
        );
        await (trusted ? runTests : runUntrusted)({
          version: VERSION,
          extensionDevelopmentPath: extension,
          extensionTestsPath: join(extension, "dist-test", "suite", "index.js"),
          // AIRFRAME_CLI is bin/airframe (make build), which the suites
          // compare with. AIRFRAME_PANEL_TEST turns on the token panel's
          // test-only messages (panel.ts); it is set here and nowhere else.
          extensionTestsEnv: { AIRFRAME_SUITE: suite, AIRFRAME_WORKSPACE: workspace, AIRFRAME_CLI: cli, AIRFRAME_PANEL_TEST: "1" },
          launchArgs: [
            workspace,
            "--disable-extensions",
            "--skip-welcome",
            "--skip-release-notes",
            `--user-data-dir=${profile}`,
            // Ubuntu 24.04 restricts unprivileged user namespaces through
            // AppArmor, which kills Electron's sandbox on CI's Linux runners.
            ...(process.platform === "linux" ? ["--no-sandbox"] : []),
          ],
        });
      } finally {
        nativeProfile.collect();
      }
    }
  } finally {
    rmSync(out, { recursive: true, force: true });
  }
}

/**
 * runUntrusted is runTests without the --disable-workspace-trust that
 * runTests always adds (which makes every workspace trusted), so the
 * workspace opens in Restricted Mode. The rest of its arguments are
 * runTests' own.
 */
async function runUntrusted(options: TestOptions & { version: string; launchArgs: string[] }): Promise<void> {
  const exe = await downloadAndUnzipVSCode(options.version);
  const args = [
    ...options.launchArgs,
    "--no-sandbox",
    "--disable-gpu-sandbox",
    "--disable-updates",
    "--no-cached-data",
    `--extensions-dir=${join(results, "extensions")}`,
    `--extensionTestsPath=${options.extensionTestsPath}`,
    `--extensionDevelopmentPath=${String(options.extensionDevelopmentPath)}`,
  ];
  const code = await new Promise<number | null>((resolve) => {
    const child = spawn(exe, args, { env: { ...process.env, ...options.extensionTestsEnv }, stdio: "inherit" });
    child.on("exit", (c) => resolve(c));
  });
  console.log(`Exit code:   ${code}`);
  if (code !== 0) throw new Error(`the untrusted suite failed with code ${code}`);
}

main().catch((err: unknown) => {
  console.error(err);
  process.exit(1);
});
