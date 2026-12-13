// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Project menu's Format Files and Build Outputs (src/project-commands.ts).

import type { LintReport } from "@c65llc/airframe-core";
import { describe, expect, it } from "vitest";

import { built, formatted } from "../../src/project-commands.ts";

const report = (errors: LintReport["errors"] = []): LintReport => ({ version: 1, errors, warnings: [] });

describe("formatted", () => {
  it("gives what format gives", async () => {
    const core = { format: () => Promise.resolve({ files: { "tokens/a.yaml": "a: 1\n" } }) };
    expect(await formatted(core, {})).toEqual({ "tokens/a.yaml": "a: 1\n" });
  });

  it("refuses when a file does not parse, naming each", async () => {
    const one = { format: () => Promise.resolve({ files: {}, errors: { "tokens/a.yaml": "bad" } }) };
    await expect(formatted(one, {})).rejects.toThrow("tokens/a.yaml did not parse; fix it, then format again.");
    const two = { format: () => Promise.resolve({ files: {}, errors: { "tokens/b.yaml": "bad", "tokens/a.yaml": "bad" } }) };
    await expect(formatted(two, {})).rejects.toThrow("tokens/a.yaml, tokens/b.yaml did not parse; fix them, then format again.");
  });
});

describe("built", () => {
  it("gives the outputs build makes", async () => {
    const core = { build: () => Promise.resolve({ files: { "dist/tokens.css": ":root {}\n" }, diagnostics: report() }) };
    expect(await built(core, {})).toEqual({ "dist/tokens.css": ":root {}\n" });
  });

  it("refuses a build with errors, naming each rule once", async () => {
    const err = (rule: string) => ({ rule, severity: "error" as const, file: "tokens/a.yaml", path: "", message: "m" });
    const core = { build: () => Promise.resolve({ files: {}, diagnostics: report([err("token-unresolved"), err("token-unresolved"), err("type-mismatch")]) }) };
    await expect(built(core, {})).rejects.toThrow("the build has 3 errors (token-unresolved, type-mismatch); fix the problems, then build again.");
  });
});
