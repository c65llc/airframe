// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The extension's side of the token panel, for the browser tests. The page
// under test is the panel's own: the same pageHtml and the same
// Content-Security-Policy the extension builds (web/vscode/src/page.ts),
// serving dist-embed/ as the webview's own origin, with VS Code's theme
// class on the body. Nothing is loosened for the test.
//
// The panel page runs no core, and the policy gives it no wasm, so the
// core cannot live in the page. It lives here, in the test process: the
// PWA's own airframe.wasm and wasm_exec.js (dist/core, from `pnpm build`)
// behind the same client the app uses, in this process rather than a
// worker. The page's acquireVsCodeApi is a stub whose postMessage is a
// Playwright binding: each message goes through the same guard the extension
// uses (checkToExtension), is answered from testdata/demo, the bundled
// example, and the reply is posted back to the page as the editor would.

import { randomBytes } from "node:crypto";
import { readFileSync } from "node:fs";
import { dirname, extname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

import { createClient } from "@c65llc/airframe-core";
import type { AirframeCore } from "@c65llc/airframe-core";
import { serve } from "@c65llc/airframe-core/serve";
import type { Port } from "@c65llc/airframe-core/serve";
import type { Page } from "@playwright/test";

import { checkToExtension } from "../src/host/vscode-messages.ts";
import type { FromExtension } from "../src/host/vscode-messages.ts";
import { pageHtml } from "../../vscode/src/page.ts";
import { readTestdata } from "./helpers.ts";
import type { Files } from "./helpers.ts";

export type VscodeTheme = "vscode-light" | "vscode-dark" | "vscode-high-contrast";

const appDir = fileURLToPath(new URL("../", import.meta.url));
const embedDir = join(appDir, "dist-embed");
const coreDir = join(appDir, "dist", "core");

/** The webview's origin: any host not served by anything else, so only the harness answers it. */
const ORIGIN = "http://panel.test";

const TYPES: Record<string, string> = {
  ".js": "text/javascript",
  ".css": "text/css",
  ".woff2": "font/woff2",
};

type ToWorker = Parameters<Parameters<Port["onMessage"]>[0]>[0];
type FromWorker = Parameters<Port["postMessage"]>[0];

/**
 * The core: web/core's serve loop wired straight to its client, over the
 * PWA's built assets. In-process, because this is the test's own side and
 * only the page is under the production policy.
 */
let core: AirframeCore | undefined;
function getCore(): AirframeCore {
  core ??= createClient((events) => {
    let handle: ((msg: ToWorker) => void) | undefined;
    const port: Port = {
      postMessage: (msg: FromWorker) => queueMicrotask(() => events.message(msg)),
      onMessage: (h) => {
        handle = h;
      },
    };
    serve(port, async (url, imports) => {
      const bytes = readFileSync(new URL(url));
      return (await WebAssembly.instantiate(bytes, imports)).instance;
    });
    handle?.({
      type: "init",
      wasmUrl: pathToFileURL(join(coreDir, "airframe.wasm")).href,
      wasmExecUrl: pathToFileURL(join(coreDir, "wasm_exec.js")).href,
    });
    return { post: (msg) => handle?.(msg), terminate: () => undefined };
  });
  return core;
}

let project: Files | undefined;
function files(): Files {
  project ??= readTestdata("demo");
  return project;
}

/** answer is the extension's reply to one message of the page, or undefined when none is due. */
async function answer(raw: unknown): Promise<FromExtension | undefined> {
  const checked = checkToExtension(raw);
  if (!checked.ok) throw new Error(`the page sent a message the extension would refuse: ${checked.error}`);
  const msg = checked.value;
  if (msg.type === "ready" || msg.type === "usages" || msg.type === "test-status") return undefined;
  const id = msg.id;
  try {
    switch (msg.type) {
      case "readAll":
        return { type: "reply", id, ok: true, value: files() };
      case "stat": {
        const text = files()[msg.path];
        return { type: "reply", id, ok: true, value: text === undefined ? null : { mtime: 1, size: Buffer.byteLength(text) } };
      }
      case "core": {
        const fn = getCore()[msg.fn] as (...args: unknown[]) => Promise<unknown>;
        return { type: "reply", id, ok: true, value: await fn.call(getCore(), files(), ...msg.args) };
      }
      case "write":
        // The pages under test only preview; a write would be a test bug.
        throw new Error("the harness does not write");
    }
  } catch (err) {
    const e = err instanceof Error ? err : new Error(String(err));
    return { type: "reply", id, ok: false, error: e.message, name: e.name };
  }
}

export interface Panel {
  /** Opens a view of the panel, as a hash route, once the page is up. */
  goto(hash: string): Promise<void>;
  /** What went wrong in the harness itself: a message the extension would refuse, an uncaught page error. */
  errors: string[];
}

/**
 * openPanel loads the panel's page into page, in theme (VS Code's class on
 * the body), with its project the bundled example.
 */
export async function openPanel(page: Page, theme: VscodeTheme): Promise<Panel> {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(`page error: ${err.message}`));
  const nonce = randomBytes(16).toString("base64");
  const html = pageHtml({
    cspSource: ORIGIN,
    nonce,
    script: `${ORIGIN}/embed.js`,
    style: `${ORIGIN}/embed.css`,
    config: { project: "demo", route: "tokens" },
  }).replace("<body>", `<body class="${theme}" data-vscode-theme-kind="${theme}">`);

  await page.route(`${ORIGIN}/**`, async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/") return route.fulfill({ contentType: "text/html", body: html });
    try {
      const file = join(embedDir, path.slice(1));
      if (dirname(file).startsWith(embedDir)) {
        return await route.fulfill({ contentType: TYPES[extname(file)] ?? "application/octet-stream", body: readFileSync(file) });
      }
    } catch {
      // Falls through to a 404, which the page's CSP-less console would show.
    }
    return route.fulfill({ status: 404, body: "" });
  });

  await page.exposeFunction("__panelPost", async (msg: unknown) => {
    try {
      return await answer(msg);
    } catch (err) {
      errors.push(String(err));
      return undefined;
    }
  });
  // VS Code's own shape: acquireVsCodeApi, once, whose postMessage reaches the extension.
  await page.addInitScript(() => {
    const w = window as unknown as { __panelPost(m: unknown): Promise<unknown>; acquireVsCodeApi: () => unknown };
    let api: unknown;
    w.acquireVsCodeApi = () => {
      if (api) throw new Error("An instance of the VS Code API has already been acquired");
      api = {
        postMessage(m: unknown) {
          void w.__panelPost(m).then((reply) => {
            if (reply) window.postMessage(reply, "*");
          });
        },
        getState: () => undefined,
        setState: () => undefined,
      };
      return api;
    };
  });

  await page.goto(`${ORIGIN}/`);
  return {
    errors,
    async goto(hash) {
      await page.evaluate((h) => {
        location.hash = h;
      }, hash);
    },
  };
}
