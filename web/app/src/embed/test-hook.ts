// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The panel's test hook, ported in spirit from Gantry's useTestReport and
// test-apply: under the extension's integration tests alone (the page's
// config says test, which the panel sets only when AIRFRAME_PANEL_TEST is
// set), the page reports what it shows each time that changes, and lets
// the extension fill the token edit form, preview it and press Apply,
// through the form's own controls, so a test drives what a user would.
// embed.tsx starts it only when the config says test; otherwise nothing
// here runs and the extension's test-preview and test-apply are ignored.

import { effect } from "@preact/signals";
import type { ReadonlySignal } from "@preact/signals";

import type { Channel } from "./channel.ts";
import { MAX_TEST_TEXT } from "../host/vscode-messages.ts";
import type { TestStatus } from "../host/vscode-messages.ts";
import { hrefFor, navigate, route } from "../router.ts";
import { app } from "../store.ts";

/** How long the hook waits for the form to appear or to be ready. */
const WAIT_MS = 30_000;

/** until resolves with get's value once it is not null, polling, or rejects after WAIT_MS. */
async function until<T>(what: string, get: () => T | null): Promise<T> {
  const start = Date.now();
  for (;;) {
    const v = get();
    if (v !== null) return v;
    if (Date.now() - start > WAIT_MS) throw new Error(`the test hook timed out waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 25));
  }
}

/** status is what the page shows now. */
function status(project: string): TestStatus {
  const main = document.getElementById("main");
  return {
    project,
    route: hrefFor(route.value),
    status: document.querySelector(".edit__status")?.textContent ?? "",
    notice: app.notice.value ?? "",
    text: (main?.innerText ?? "").slice(0, MAX_TEST_TEXT),
    preview: document.querySelector(".edit__preview") !== null,
  };
}

/**
 * preview opens token's edit form, types each of fields (by its key) into
 * its input as a user would, and submits the form, which previews.
 */
async function preview(token: string, fields: Record<string, string>, isCurrent: () => boolean): Promise<void> {
  const host = await until("the project", () => isCurrent() ? app.host.value : false);
  if (!host) return;
  const owns = () => isCurrent() && app.host.value === host;
  try {
    // Fixture restoration changes editor buffers before the panel's reload message
    // necessarily arrives. Read those buffers before creating the next draft.
    await app.reload();
    if (!owns()) return;
    navigate({ name: "tokenEdit", token });
    const form = await until("the edit form", () => {
      if (!owns()) return false;
      return [...document.querySelectorAll<HTMLFormElement>("form.edit__form")]
        .find((candidate) => candidate.getAttribute("aria-label") === `Edit token ${token}`) ?? null;
    });
    if (!form) return;
    for (const [key, value] of Object.entries(fields)) {
      const input = await until(`the field ${key}`, () => !owns() ? false :
        form.querySelector<HTMLInputElement | HTMLTextAreaElement>(`#${CSS.escape(`field-${key}`)}`),
      );
      if (!input) return;
      input.value = value;
      input.dispatchEvent(new Event("input", { bubbles: true }));
    }
    // Let the form render the typed values before it reads them.
    await new Promise((r) => setTimeout(r, 50));
    if (owns() && form.isConnected) form.requestSubmit();
  } catch (err) {
    if (owns()) throw err;
  }
}

/** apply presses the edit form's Apply once a preview enables it. */
async function apply(): Promise<void> {
  const button = await until("an enabled Apply", () => {
    const b = document.querySelector<HTMLButtonElement>(".edit__actions .button--primary");
    return b && !b.disabled ? b : null;
  });
  button.click();
}

/** startTestHook reports the page's status over channel whenever it changes, and answers test-preview and test-apply. */
export function startTestHook(channel: Channel, project: ReadonlySignal<string>, projectRevision: ReadonlySignal<number>): void {
  let last = "";
  let timer: ReturnType<typeof setTimeout> | undefined;
  const report = () => {
    timer = undefined;
    const s = status(project.value);
    const key = JSON.stringify(s);
    if (key === last) return;
    last = key;
    channel.post({ type: "test-status", ...s });
  };
  const soon = () => {
    timer ??= setTimeout(report, 50);
  };
  new MutationObserver(soon).observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true });
  // The signals the report reads that the page may not render at once.
  effect(() => {
    void project.value;
    void app.notice.value;
    void route.value;
    soon();
  });
  const failed = (err: unknown) => {
    // The test reads this as the status, and fails on it.
    app.notice.value = `test hook: ${err instanceof Error ? err.message : String(err)}`;
  };
  channel.on("test-preview", (msg) => {
    if (msg.type !== "test-preview") return;
    const revision = projectRevision.value;
    const isCurrent = () => projectRevision.value === revision;
    preview(msg.token, msg.fields, isCurrent).catch((err) => { if (isCurrent()) failed(err); });
  });
  channel.on("test-apply", () => {
    apply().catch(failed);
  });
}
