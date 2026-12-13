// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { afterEach, expect, it } from "vitest";

import { createTestProfile } from "../integration/profiles.ts";

const directories: string[] = [];
afterEach(() => { for (const directory of directories.splice(0)) rmSync(directory, { recursive: true, force: true }); });

it("uses unique short native profiles independent of a deep checkout and preserves the complete profile before cleanup", () => {
  const root = mkdtempSync(join(tmpdir(), "profile-test-")); directories.push(root);
  const artifacts = join(root, "checkout".repeat(15), "test-results", "multiroot");
  expect(Buffer.byteLength(join(artifacts, "1.10-main.sock"))).toBeGreaterThan(103);
  const first = createTestProfile(artifacts);
  const second = createTestProfile(join(root, "second"));
  directories.push(first.userDataDir, second.userDataDir);
  expect(first.userDataDir).not.toBe(second.userDataDir);
  expect(Buffer.byteLength(join(first.userDataDir, "1.10-main.sock"))).toBeLessThanOrEqual(103);
  mkdirSync(join(first.userDataDir, "logs"));
  writeFileSync(join(first.userDataDir, "logs", "main.log"), "native diagnostic fixture");
  writeFileSync(join(first.userDataDir, "settings.json"), "disposable profile fixture");
  first.collect(); second.collect();
  expect(readFileSync(join(artifacts, "logs", "main.log"), "utf8")).toBe("native diagnostic fixture");
  expect(readFileSync(join(artifacts, "settings.json"), "utf8")).toBe("disposable profile fixture");
  expect(existsSync(first.userDataDir)).toBe(false);
  expect(existsSync(second.userDataDir)).toBe(false);
});

it("retains diagnostic files and surfaces the original filesystem cause if collection fails", () => {
  const root = mkdtempSync(join(tmpdir(), "profile-test-")); directories.push(root);
  const blocked = join(root, "blocked"); writeFileSync(blocked, "not a directory");
  const warnings: [string, unknown][] = [];
  const profile = createTestProfile(blocked, (message, cause) => { warnings.push([message, cause]); });
  directories.push(profile.userDataDir);
  mkdirSync(join(profile.userDataDir, "logs"));
  writeFileSync(join(profile.userDataDir, "logs", "main.log"), "retained fixture");
  expect(() => profile.collect()).not.toThrow();
  expect(readFileSync(join(profile.userDataDir, "logs", "main.log"), "utf8")).toBe("retained fixture");
  expect(warnings).toHaveLength(1);
  expect(warnings[0]?.[0]).toContain(profile.userDataDir);
  expect(warnings[0]?.[0]).toContain("Inspect");
  expect(warnings[0]?.[1]).toBeInstanceOf(Error);
  expect((warnings[0]?.[1] as NodeJS.ErrnoException).code).toMatch(/EEXIST|ENOTDIR|ERR_FS_CP_DIR_TO_NON_DIR/);
});
