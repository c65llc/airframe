// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Where opening a project lands. A link followed here with no project open,
// such as the ones in Starboard's and Gantry's panes, names what it wants to
// show; the project that is opened next shows it.

import type { AirframeCore, Files } from "@c65llc/airframe-core";

import type { Route } from "./router.ts";

type Records = Pick<AirframeCore, "values" | "components" | "contrastRules">;

/** recordOf is the record route names, or null when it names none. */
export function recordOf(route: Route): { kind: "token" | "component" | "contrast rule"; id: string } | null {
  switch (route.name) {
    case "tokens":
      return route.token === undefined ? null : { kind: "token", id: route.token };
    case "tokenEdit":
    case "usages":
      return { kind: "token", id: route.token };
    case "components":
      return route.component === undefined ? null : { kind: "component", id: route.component };
    case "componentEdit":
      return { kind: "component", id: route.component };
    case "contrastEdit":
      return route.rule === undefined ? null : { kind: "contrast rule", id: route.rule };
    default:
      return null;
  }
}

/** has reports whether files hold what route names. */
async function has(route: Route, core: Records, files: Files): Promise<boolean> {
  const record = recordOf(route);
  if (record === null) return true;
  const { kind, id } = record;
  if (kind === "token") return (await core.values(files, { contexts: [{}] })).tokens.some((t) => t.name === id || t.path.join(".") === id);
  if (kind === "component") return (await core.components(files)).components.some((c) => c.id === id);
  return (await core.contrastRules(files)).some((rule) => rule.id === id);
}

/**
 * arrivalFor is where a project of files opens for a link to wanted, and
 * what to say when it has no such record: its tokens, then. A project that
 * cannot be read keeps the link, whose view says what is wrong.
 */
export async function arrivalFor(wanted: Route, core: Records, files: Files): Promise<{ to: Route; notice?: string }> {
  const home: Route = { name: "tokens" };
  if (wanted.name === "open" || wanted.name === "notFound") return { to: home };
  const record = recordOf(wanted);
  const isThere = await has(wanted, core, files).catch(() => true);
  if (record && !isThere) return { to: home, notice: `This project does not have the ${record.kind} ${record.id}, so these are its tokens.` };
  return { to: wanted };
}
