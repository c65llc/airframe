// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The project's lint result in words: the toolbar's problems indicator and
// the VS Code panel's header say it, as Starboard's does.

import type { LintReport } from "@c65llc/airframe-core";

/** count is "1 error" or "3 warnings". */
function count(n: number, one: string): string {
  return `${n} ${one}${n === 1 ? "" : "s"}`;
}

export interface LintSummary {
  /** "0 errors · 2 warnings". */
  text: string;
  /** What a screen reader hears: "Lint: 0 errors, 2 warnings". */
  label: string;
  /** error, warn, ok or busy. */
  tone: string;
  /** The number the toolbar shows beside its glyph: errors, else warnings, else 0. */
  shown: number;
}

export function lintSummary(lint: LintReport | null): LintSummary {
  if (!lint) return { text: "Linting…", label: "Linting the project", tone: "busy", shown: 0 };
  const e = lint.errors.length;
  const w = lint.warnings.length;
  const errors = count(e, "error");
  const warnings = count(w, "warning");
  const tone = e > 0 ? "error" : w > 0 ? "warn" : "ok";
  const shown = e > 0 ? e : w;
  return { text: `${errors} · ${warnings}`, label: `Lint: ${errors}, ${warnings}`, tone, shown };
}
