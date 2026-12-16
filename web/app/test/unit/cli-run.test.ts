// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// Project → Base Status… and the other extends runs, from the page's side:
// the menu offers them only in the desktop app and enables them when
// airframe.yaml extends a base, the dialog's wording says how a run ended,
// a run that writes has the folder checked again, and a run that ends
// after the project changed is dropped.

import { afterEach, describe, expect, it, vi } from "vitest";

import { cliRun, closeCliRun, outcome, runCli } from "../../src/cli-run.ts";
import type { Bridge } from "../../src/host/desktop.ts";
import { DesktopHost } from "../../src/host/desktop.ts";
import type { CliRan } from "../../src/host/desktop-messages.ts";
import { createMemoryHost } from "../../src/host/memory.ts";
import { shellHost } from "../../src/shell-adapter.ts";
import { app } from "../../src/store.ts";

const ran = (over: Partial<CliRan> = {}): CliRan => ({ command: "airframe extends status", code: 0, stdout: "", stderr: "", truncated: false, timedOut: false, ...over });

/** desktop is a DesktopHost whose cli_run answers when answer is called, or fails with refusal; sent lists the commands it got. */
function desktop(refusal?: { name: string; message: string }) {
  let answer: (value: CliRan | null) => void = () => {};
  const sent: string[] = [];
  const bridge: Bridge = {
    invoke: (cmd) => {
      sent.push(cmd);
      if (cmd !== "cli_run") return Promise.resolve(null);
      if (refusal) return Promise.reject(refusal);
      return new Promise((resolve) => (answer = resolve));
    },
    listen: () => Promise.resolve(() => {}),
  } as Bridge;
  const host = new DesktopHost(bridge, { rootId: 0, name: "proj" }, { scope: (() => Promise.resolve({})) as never });
  return { host, sent, answer: (value: CliRan | null) => answer(value) };
}

afterEach(() => {
  closeCliRun();
  app.host.value = null;
  app.notice.value = null;
  app.files.value = {};
});

describe("extends runs in the desktop app", () => {
  it("says how a run ended and what to do next", () => {
    expect(outcome(ran())).toBe("airframe extends status finished.");
    expect(outcome(ran({ code: 2 }))).toBe("airframe extends status ended with exit code 2. Read its output below, fix what it names, then run it again.");
    expect(outcome(ran({ code: null }))).toMatch(/was stopped before it finished/);
    expect(outcome(ran({ code: null, timedOut: true }))).toMatch(/took too long and was stopped\. Run it in a terminal/);
  });

  it("shows the run while it goes, then its output; a declined run shows nothing", async () => {
    const { host, sent, answer } = desktop();
    app.host.value = host;
    const going = runCli("extends-status");
    expect(cliRun.value).toEqual({ label: "Base Status", ran: null });
    answer(ran({ stdout: "ok\n" }));
    await going;
    expect(cliRun.value).toEqual({ label: "Base Status", ran: ran({ stdout: "ok\n" }) });
    expect(sent).toEqual(["cli_run"]);
    const declined = desktop();
    app.host.value = declined.host;
    const asking = runCli("extends-vendor");
    declined.answer(null);
    await asking;
    expect(cliRun.value).toBeNull();
    expect(declined.sent).toEqual(["cli_run"]);
  });

  it("reads the whole project again after a run that writes, so files it created show", async () => {
    const { host, sent, answer } = desktop();
    app.host.value = host;
    const reload = vi.spyOn(app, "reload").mockResolvedValue(undefined);
    try {
      const going = runCli("extends-vendor");
      answer(ran({ command: "airframe extends vendor" }));
      await going;
      expect(reload).toHaveBeenCalledTimes(1);
      expect(sent).toEqual(["cli_run"]);
      expect(app.notice.value).toBe("Read the project again after Vendor Base.");
      expect(cliRun.value?.label).toBe("Vendor Base");
    } finally {
      reload.mockRestore();
    }
  });

  it("will not start a writing run over unsaved changes, and keeps changes made while it ran", async () => {
    const first = desktop();
    app.host.value = first.host;
    app.dirty.value = new Set(["tokens/a.tokens.json"]);
    const reload = vi.spyOn(app, "reload").mockResolvedValue(undefined);
    try {
      await runCli("extends-update");
      expect(first.sent).toEqual([]);
      expect(cliRun.value).toBeNull();
      expect(app.notice.value).toBe("Save your changes first: Update Base reads the project again afterwards, which would drop changes not yet on disk.");
      app.dirty.value = new Set();
      const going = runCli("extends-vendor");
      app.dirty.value = new Set(["tokens/a.tokens.json"]);
      first.answer(ran({ command: "airframe extends vendor" }));
      await going;
      expect(reload).not.toHaveBeenCalled();
      expect(first.sent).toEqual(["cli_run", "refresh"]);
    } finally {
      reload.mockRestore();
      app.dirty.value = new Set();
    }
  });

  it("drops a run that ends after the project changed or its dialog closed, and says what failed otherwise", async () => {
    const { host, answer } = desktop();
    app.host.value = host;
    const going = runCli("extends-check");
    app.host.value = createMemoryHost({ "airframe.yaml": "version: 1\n" }, { name: "other" });
    answer(ran());
    await going;
    expect(cliRun.value?.ran ?? null).toBeNull();
    const second = desktop();
    app.host.value = second.host;
    const closing = runCli("extends-check");
    closeCliRun();
    second.answer(ran());
    await closing;
    expect(cliRun.value).toBeNull();
    app.host.value = desktop({ name: "CliMissingError", message: "This copy of Airframe does not carry its command line tool." }).host;
    await runCli("extends-status");
    expect(cliRun.value).toBeNull();
    expect(app.notice.value).toBe("Airframe could not run Base Status: This copy of Airframe does not carry its command line tool.");
    app.host.value = createMemoryHost({ "airframe.yaml": "version: 1\n" }, { name: "p" });
    await runCli("extends-status");
    expect(cliRun.value).toBeNull();
  });

  it("is offered in the desktop app's Project menu only, enabled when airframe.yaml extends a base", () => {
    app.host.value = desktop().host;
    app.files.value = { "airframe.yaml": "version: 1\n" };
    const runs = () => shellHost.commands().filter((c) => c.id.startsWith("cli-"));
    expect(runs().map((c) => [c.id, c.label, c.menu, c.enabled])).toEqual([
      ["cli-extends-status", "Base Status…", "project", false],
      ["cli-extends-check", "Check Base for Updates…", "project", false],
      ["cli-extends-vendor", "Vendor Base…", "project", false],
      ["cli-extends-update", "Update Base…", "project", false],
    ]);
    app.files.value = { "airframe.yaml": "version: 1\nextends:\n  name: brand\n" };
    expect(runs().every((c) => c.enabled === true)).toBe(true);
    app.host.value = createMemoryHost({ "airframe.yaml": "version: 1\n" }, { name: "p" });
    expect(runs()).toEqual([]);
  });
});
