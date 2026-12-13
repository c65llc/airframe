// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { cpSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

/**
 * Creates a disposable native profile independent of checkout depth (#235).
 * The complete profile is copied to artifactsDirectory before cleanup; failures
 * retain the profile and report the original cause without masking suite errors.
 * Creation can throw a filesystem error; collect reports its own I/O failures.
 */
export function createTestProfile(artifactsDirectory: string, report: (message: string, cause: unknown) => void = console.error) {
  const userDataDir = mkdtempSync(join(tmpdir(), "av-"));
  return {
    userDataDir,
    collect: (): void => {
      try {
        cpSync(userDataDir, artifactsDirectory, { recursive: true });
        rmSync(userDataDir, { recursive: true, force: true });
      } catch (cause) {
        report(`Native test log collection or cleanup failed. Inspect ${userDataDir}, save its logs, then remove the profile.`, cause);
      }
    },
  };
}
