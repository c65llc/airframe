// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The desktop app's runs of `airframe extends` (Project → Base Status…,
// Check Base for Updates…, Vendor Base…, Update Base…): these run git to
// read the pinned base's repository, which the page cannot, so Rust asks
// first in its own dialog and runs the CLI the app carries in the open
// project (src-tauri/src/cli_run.rs). The output shows in a dialog
// (components/CliRun.tsx); a run that may have changed files has the app
// read the project again.

import { signal } from "@preact/signals";

import type { DesktopHost } from "./host/desktop.ts";
import type { CliAction, CliRan } from "./host/desktop-messages.ts";
import { app } from "./store.ts";

/** The labels of the runs the Project menu offers. */
export const CLI_RUN_LABELS: Record<CliAction, string> = {
  "extends-status": "Base Status",
  "extends-check": "Check Base for Updates",
  "extends-vendor": "Vendor Base",
  "extends-update": "Update Base",
};

/** The runs that write files (the lock, the vendored copy, airframe.yaml's pin). */
const WRITES: ReadonlySet<CliAction> = new Set(["extends-vendor", "extends-update"]);

/** The run in progress (its label) or its output; null when no run is shown. */
export const cliRun = signal<{ label: string; ran: CliRan | null } | null>(null);
let cliRunRequest = 0;

const message = (err: unknown) => (err instanceof Error && err.message ? err.message : typeof err === "object" && err !== null && "message" in err ? String((err as { message: unknown }).message) : String(err));

/**
 * runCli runs action in the desktop app: Rust asks first, then runs the
 * CLI the app carries in the open project, and the output shows in a
 * dialog. A run the user declines shows nothing; one that finishes after
 * the project changed, or after its dialog was closed, is dropped.
 */
export async function runCli(action: CliAction): Promise<void> {
  const host = app.host.value;
  if (host?.kind !== "desktop") return;
  const label = CLI_RUN_LABELS[action];
  // Reading the project again after a writing run would drop edits not yet on disk.
  if (WRITES.has(action) && app.dirty.value.size > 0) {
    app.notice.value = `Save your changes first: ${label} reads the project again afterwards, which would drop changes not yet on disk.`;
    return;
  }
  const request = ++cliRunRequest;
  cliRun.value = { label, ran: null };
  try {
    const ran = await (host as DesktopHost).runCli(action);
    // Read the whole project again: a first vendor creates files the app
    // never loaded, which a check of the loaded files' stamps cannot find.
    if (ran !== null && WRITES.has(action) && app.host.value === host) {
      if (app.dirty.value.size > 0) {
        // Edited while it ran: keep the edits, and only check the loaded files.
        await (host as DesktopHost).refresh().catch(() => undefined);
      } else {
        await app.reload();
        if (app.host.value === host) app.notice.value = `Read the project again after ${label}.`;
      }
    }
    if (request !== cliRunRequest || app.host.value !== host) return;
    cliRun.value = ran === null ? null : { label, ran };
  } catch (err) {
    if (request !== cliRunRequest || app.host.value !== host) return;
    cliRun.value = null;
    app.notice.value = `Airframe could not run ${label}: ${message(err)}`;
  }
}

/** closeCliRun hides the run's output, and forgets a run still going. */
export function closeCliRun(): void {
  ++cliRunRequest;
  cliRun.value = null;
}

/** outcome says in words how a run ended, and what to do next when it did not pass. */
export function outcome(ran: CliRan): string {
  if (ran.timedOut) return `${ran.command} took too long and was stopped. Run it in a terminal to see it finish.`;
  if (ran.code === 0) return `${ran.command} finished.`;
  if (ran.code === null) return `${ran.command} was stopped before it finished. Run it again, or in a terminal.`;
  return `${ran.command} ended with exit code ${ran.code}. Read its output below, fix what it names, then run it again.`;
}
