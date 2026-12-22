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
  /** What a screen reader hears: "Lint: 0 errors, 2 warnings", and "3 in all" where there are both, so it holds the number shown. */
  label: string;
  /** error, warn, ok or busy. */
  tone: string;
  /** The number the toolbar shows beside its glyph: every error and warning, as the list it opens has them. */
  shown: number;
}

export function lintSummary(lint: LintReport | null): LintSummary {
  if (!lint) return { text: "Linting…", label: "Linting the project", tone: "busy", shown: 0 };
  const e = lint.errors.length;
  const w = lint.warnings.length;
  const errors = count(e, "error");
  const warnings = count(w, "warning");
  const tone = e > 0 ? "error" : w > 0 ? "warn" : "ok";
  const shown = e + w;
  const inAll = e > 0 && w > 0 ? `, ${shown} in all` : "";
  return { text: `${errors} · ${warnings}`, label: `Lint: ${errors}, ${warnings}${inAll}`, tone, shown };
}
