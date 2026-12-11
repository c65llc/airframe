// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The host inside VS Code's webview: each read and write is a message to
// the extension (vscode-messages.ts), which reads the project with the
// editor's unsaved buffers laid over the disk and writes through a
// WorkspaceEdit. Core is the extension's too: vscodeCore forwards the calls
// the token views make, so the panel and the editor share one model and the
// webview loads no wasm.

import type { AirframeCore, Files } from "@c65llc/airframe-core";

import type { Channel } from "../embed/channel.ts";
import { DeletionRefusedError, inVendorDir, VendoredBaseError } from "./host.ts";
import type { Host, Stamp } from "./host.ts";
import { CORE_FNS } from "./vscode-messages.ts";
import type { CoreFn } from "./vscode-messages.ts";

/** VscodeHost is a Host whose files the extension reads and writes. */
export class VscodeHost implements Host {
  readonly kind = "vscode";
  readonly name: string;
  readonly canWrite = true;
  /** In VS Code the change is as often a buffer typed in as a file on disk. */
  readonly reloadedNotice = "Reloaded: the editor's files changed";
  private readonly channel: Channel;

  constructor(channel: Channel, name: string) {
    this.channel = channel;
    this.name = name;
  }

  readAll(): Promise<Files> {
    return this.channel.request<Files>({ type: "readAll" });
  }

  stat(path: string): Promise<Stamp | null> {
    return this.channel.request<Stamp | null>({ type: "stat", path });
  }

  async write(changes: Record<string, string | null>): Promise<void> {
    const text: Record<string, string> = {};
    // Nothing is sent unless every change is text (Airframe never deletes)
    // outside the vendored base copy (which only the CLI writes).
    for (const [path, value] of Object.entries(changes)) {
      if (inVendorDir(path)) throw new VendoredBaseError(path);
      if (value === null) throw new DeletionRefusedError(path);
      text[path] = value;
    }
    await this.channel.request<unknown>({ type: "write", changes: text });
  }

  showUsages(token: string): void {
    this.channel.post({ type: "usages", token });
  }
}

/** The one core call the panel forwards, its project files left for the extension to supply. */
function forward(channel: Channel, fn: CoreFn) {
  return (_files: Files, ...args: unknown[]): Promise<unknown> => channel.request({ type: "core", fn, args });
}

/**
 * vscodeCore is an AirframeCore whose CORE_FNS (values, matrix, lint,
 * tokenSet, gamut, show and find) the extension's core answers, on the
 * extension's own read of the project; the panel's views make no other
 * call, and the rest throw.
 */
export function vscodeCore(channel: Channel): AirframeCore {
  const core: Record<string, unknown> = {};
  for (const fn of CORE_FNS) core[fn] = forward(channel, fn);
  return new Proxy(core, {
    get(target, prop) {
      if (typeof prop !== "string") return undefined;
      if (prop === "close") return () => undefined;
      if (prop in target) return target[prop];
      // Not a thenable, so awaiting the core does not call this.
      if (prop === "then") return undefined;
      return () => {
        throw new Error(`${prop} is not available in the VS Code panel`);
      };
    },
  }) as unknown as AirframeCore;
}
