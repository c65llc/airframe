// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What History (file-history.ts) asks of Airframe: which of the project's
// files people write in it, and which of them the record showing is in.

import { effect, signal } from "@preact/signals";
import type { Files } from "@c65llc/airframe-core";

import { recordOf } from "./arrival.ts";
import { getCore } from "./core.ts";
import { CONFIG_FILE } from "./host/host.ts";
import { route } from "./router.ts";
import type { Route } from "./router.ts";
import { app } from "./store.ts";

/** The content root of a project whose airframe.yaml names none (internal/config). */
const DEFAULT_CONTENT = "design-system";

/** contentOf is the content root config names, its path cleaned as core cleans it: "a//b/" is "a/b". */
function contentOf(config: string): string {
  const named = /^content:[ \t]*["']?([^"'#\r\n]*)/m.exec(config)?.[1]?.trim();
  if (!named) return DEFAULT_CONTENT;
  const parts: string[] = [];
  for (const part of named.split("/")) {
    if (part === "..") parts.pop();
    else if (part !== "" && part !== ".") parts.push(part);
  }
  return parts.join("/") || ".";
}

/**
 * authoredIn is airframe.yaml and what is under the content root, but the
 * outputs, its generated folder and files known by name only. Gantry's
 * rulings and a platform's code, which Airframe reads too, are other
 * programs' to keep.
 */
export function authoredIn(files: Files, outputs: ReadonlySet<string>, listedOnly: ReadonlySet<string>): Files {
  const content = contentOf(files[CONFIG_FILE] ?? "");
  const under = content === "." ? "" : `${content}/`;
  const isAuthored = (path: string) =>
    path === CONFIG_FILE ||
    (path.startsWith(under) && !path.startsWith(".airframe/") && !path.startsWith(`${under}generated/`) && !outputs.has(path) && !listedOnly.has(path));
  return Object.fromEntries(Object.entries(files).filter(([path]) => isAuthored(path)));
}

/** historyFiles is the open project's files History keeps. */
export function historyFiles(): Files {
  return authoredIn(app.files.value, app.outputs.value, app.host.value?.listedOnly?.() ?? new Set());
}

/** The record showing and the files it is in, or null when none is; kept by followRecord. */
export const recordShowing = signal<{ name: string; files: string[] } | null>(null);

/** fileOf is the file of files that holds what r names, or null. */
async function fileOf(r: Route, files: Files): Promise<string | null> {
  const record = recordOf(r);
  if (!record) return null;
  const core = getCore();
  const { kind, id } = record;
  if (kind === "token") return (await core.values(files, { contexts: [{}] })).tokens.find((t) => t.name === id || t.path.join(".") === id)?.file ?? null;
  if (kind === "component") return (await core.components(files)).components.find((c) => c.id === id)?.file ?? null;
  return (await core.contrastRules(files)).find((rule) => rule.id === id)?.file ?? null;
}

/** followRecord keeps recordShowing as the route and the files change, for the desktop app's History. It returns its stop. */
export function followRecord(): () => void {
  return effect(() => {
    const r = route.value;
    const files = app.files.value;
    if (app.host.value === null) {
      recordShowing.value = null;
      return;
    }
    let live = true;
    const named = r.name === "modes" ? { name: "Modes", file: CONFIG_FILE } : null;
    const name = named?.name ?? recordOf(r)?.id;
    const found = named ? Promise.resolve(named.file) : fileOf(r, files);
    found.then(
      (file) => {
        if (live) recordShowing.value = file !== null && name !== undefined && Object.hasOwn(files, file) ? { name, files: [file] } : null;
      },
      () => {
        if (live) recordShowing.value = null; // Problems says why the files cannot be read
      },
    );
    return () => { live = false; };
  });
}
