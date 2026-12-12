// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { signal } from "@preact/signals";

/** Append a prepared request without replacing unsent user text. */
export function appendDraft(existing: string, incoming: string): string {
  return existing.trim() ? `${existing}\n\n${incoming}` : incoming;
}

/** Create an unsent request queue bound to a project's host identity. */
export function createDraftQueue<Host extends object>() {
  const pending = signal<{ host: Host; text: string } | null>(null);
  return {
    pending,
    request(host: Host, text: string): void { pending.value = { host, text }; },
    /** Consume once; a request for an old project is discarded. */
    take(host: Host | null): string | null {
      const queued = pending.peek();
      pending.value = null;
      return queued?.host === host ? queued.text : null;
    },
    clear(): void { pending.value = null; },
  };
}
