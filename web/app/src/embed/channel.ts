// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The webview's end of the panel's message protocol (vscode-messages.ts):
// request sends a message with a fresh id and settles with the reply of
// that id; on hears the extension's other messages. Every incoming message
// goes through checkFromExtension, so nothing but a well-formed message is
// acted on. VS Code lets a page acquire its webview API only once, so
// getChannel holds the one Channel that embed/core.ts and the host share.

import { checkFromExtension } from "../host/vscode-messages.ts";
import type { FromExtension, ToExtension } from "../host/vscode-messages.ts";

/** Distributes Omit over the union, so each message keeps its own fields. */
type WithoutId<T> = T extends unknown ? Omit<T, "id"> : never;

type Pushed = Exclude<FromExtension, { type: "reply" }>;

export interface Channel {
  /** Sends msg under a fresh id and settles with the value of the reply to it. */
  request<T>(msg: WithoutId<ToExtension>): Promise<T>;
  /** Sends a message that has no reply (ready, usages). */
  post(msg: ToExtension): void;
  /** Hears the extension's own messages of one type; returns a function that stops it. */
  on(type: "reload" | "project", fn: (m: FromExtension) => void): () => void;
}

/** The ends a Channel needs: VS Code's webview API, and where the extension's messages arrive. */
export interface Api {
  postMessage(m: unknown): void;
}

/** createChannel is the Channel over api and target; getChannel is its one use, tests make their own. */
export function createChannel(api: Api, target: EventTarget): Channel {
  let next = 1;
  const pending = new Map<number, { resolve(v: unknown): void; reject(e: Error): void }>();
  const handlers: { type: string; fn: (m: FromExtension) => void }[] = [];

  target.addEventListener("message", (e) => {
    const checked = checkFromExtension((e as MessageEvent).data);
    // A message that fails its guard is dropped: the page has no one to tell.
    if (!checked.ok) return;
    const msg = checked.value;
    if (msg.type === "reply") {
      const call = pending.get(msg.id);
      if (!call) return;
      pending.delete(msg.id);
      if (msg.ok) {
        call.resolve(msg.value);
      } else {
        // The extension's refusals keep their names, as the state reads them (DeletionRefusedError).
        const err = new Error(msg.error);
        err.name = msg.name;
        call.reject(err);
      }
      return;
    }
    for (const h of [...handlers]) if (h.type === (msg as Pushed).type) h.fn(msg);
  });

  return {
    request<T>(msg: WithoutId<ToExtension>): Promise<T> {
      const id = next++;
      return new Promise<T>((resolve, reject) => {
        pending.set(id, { resolve: resolve as (v: unknown) => void, reject });
        api.postMessage({ ...msg, id });
      });
    },
    post(msg) {
      api.postMessage(msg);
    },
    on(type, fn) {
      const entry = { type, fn };
      handlers.push(entry);
      return () => {
        const i = handlers.indexOf(entry);
        if (i >= 0) handlers.splice(i, 1);
      };
    },
  };
}

declare function acquireVsCodeApi(): Api;

let channel: Channel | undefined;

export function getChannel(): Channel {
  channel ??= createChannel(acquireVsCodeApi(), window);
  return channel;
}
