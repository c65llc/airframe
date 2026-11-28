// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The real airframe.wasm for the unit tests, in web/core's test worker
// (which Node runs from TypeScript), and testdata/consumers laid onto the
// stub's disk.

import { readdirSync, readFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";

import { createClient } from "@c65llc/airframe-core";
import type { Files } from "@c65llc/airframe-core";

import { nodeTransport } from "../../src/core.ts";

import { disk } from "./vscode-stub.ts";

const coreDir = fileURLToPath(new URL("../../../core/", import.meta.url));
export const repo = fileURLToPath(new URL("../../../../", import.meta.url));

/** core is one session over the module `make wasm` built. */
export const core = createClient(
  nodeTransport({
    worker: `${coreDir}test/node-worker.ts`,
    wasm: `${coreDir}dist/airframe.wasm`,
    wasmExec: `${coreDir}dist/wasm_exec.js`,
  }),
);

/** read is every file under dir, by slash path. */
export function read(dir: string): Files {
  const out: Files = {};
  const walk = (d: string) => {
    for (const e of readdirSync(d, { withFileTypes: true })) {
      const p = join(d, e.name);
      if (e.isDirectory()) walk(p);
      else out[relative(dir, p).split(sep).join("/")] = readFileSync(p, "utf8");
    }
  };
  walk(dir);
  return out;
}

/** consumers is testdata/consumers, without its golden. */
export function consumers(): Files {
  const files = read(join(repo, "testdata", "consumers"));
  delete files["scan.golden.json"];
  return files;
}

/** loadProject puts testdata/consumers, with extra laid over it, on the stub disk under root. */
export function loadProject(root: string, extra: Files = {}): Files {
  const files = { ...consumers(), ...extra };
  const encoder = new TextEncoder();
  for (const [name, text] of Object.entries(files)) disk.set(`${root}/${name}`, encoder.encode(text));
  return files;
}
