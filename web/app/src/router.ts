// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Hash routes, ported from Starboard's, so the app works from any static
// host and offline:
//   #/                   Open a project
//   #/tokens[/<name>]    The tier browser, with a token's inspector open;
//                        ?in=<tier>/<group> narrows it to one group
//   #/tokens/<name>/edit Edit one token
//   #/contrast           The contrast matrix
//   #/components[/<id>]  The component inventory, or one component
//   #/components/<id>/edit Edit one component
//   #/usages/<token>     A token's usages
//   #/diff               Compare with another checkout
//   #/lint               The lint findings
//   #/specimen           The specimen sheets

import { signal } from "@preact/signals";

export type Route =
  | { name: "open" }
  | { name: "tokens"; token?: string; /** The tier, or the group of one, the tables are narrowed to. */ within?: { tier: string; group?: string } }
  | { name: "tokenEdit"; token: string }
  | { name: "contrast" }
  | { name: "contrastEdit"; rule?: string }
  | { name: "modes" }
  | { name: "components"; component?: string }
  | { name: "componentEdit"; component: string }
  | { name: "usages"; token: string }
  | { name: "diff" }
  | { name: "lint" }
  | { name: "specimen" }
  | { name: "notFound" };

export type RouteName = Route["name"];

/**
 * The routes this build can show: null for all of them (the PWA), a set
 * where only some views are reachable (the VS Code panel's). A link to
 * a route outside it is not drawn.
 */
export const availableRoutes = signal<ReadonlySet<RouteName> | null>(null);

/** routeAvailable reports whether this build can show the route name. */
export function routeAvailable(name: RouteName): boolean {
  const set = availableRoutes.value;
  return set === null || set.has(name);
}

/** The routes whose page is one word, with nothing after it. */
const plain = ["contrast", "diff", "lint", "specimen", "modes"] as const;

/** parseWithin reads the tier browser's query, "in=<tier>" or "in=<tier>/<group>"; null for any other. */
function parseWithin(query: string): { tier: string; group?: string } | null {
  if (!query.startsWith("in=")) return null;
  try {
    const [tier = "", group, ...rest] = query.slice("in=".length).split("/").map(decodeURIComponent);
    return rest.length > 0 ? null : group === undefined ? { tier } : { tier, group };
  } catch {
    return null;
  }
}

/** parseRoute reads a location hash such as "#/components/button". */
export function parseRoute(hash: string): Route {
  const [path = "", query, ...more] = hash.replace(/^#/, "").replace(/^\/+|\/+$/g, "").split("?");
  if (query !== undefined) {
    // Only the tier browser takes one, and only this one.
    const to = parseRoute(path);
    const within = more.length === 0 ? parseWithin(query) : null;
    return to.name === "tokens" && within !== null ? { ...to, within } : { name: "notFound" };
  }
  let parts: string[];
  try {
    parts = path === "" ? [] : path.split("/").map(decodeURIComponent);
  } catch {
    return { name: "notFound" };
  }
  const [head, id, ...rest] = parts;
  const edit = id !== undefined && id !== "" && rest.length === 1 && rest[0] === "edit";
  if (head === "contrast" && edit) return { name: "contrastEdit", rule: id };
  if (head === "contrast" && id === "new" && rest.length === 0) return { name: "contrastEdit" };
  if (head === "tokens" && edit) return { name: "tokenEdit", token: id };
  if (head === "components" && edit) return { name: "componentEdit", component: id };
  if (rest.length > 0) return { name: "notFound" };
  if (head === undefined) return { name: "open" };
  if ((plain as readonly string[]).includes(head)) {
    return id === undefined ? { name: head as (typeof plain)[number] } : { name: "notFound" };
  }
  if (head === "tokens") return id === undefined || id === "" ? { name: "tokens" } : { name: "tokens", token: id };
  if (head === "components") return id === undefined ? { name: "components" } : { name: "components", component: id };
  if (head === "usages" && id !== undefined && id !== "") return { name: "usages", token: id };
  return { name: "notFound" };
}

/** hrefFor is the hash of route. */
export function hrefFor(route: Route): string {
  const e = encodeURIComponent;
  switch (route.name) {
    case "open":
    case "notFound":
      return "#/";
    case "components":
      return route.component === undefined ? "#/components" : `#/components/${e(route.component)}`;
    case "usages":
      return `#/usages/${e(route.token)}`;
    case "tokenEdit":
      return `#/tokens/${e(route.token)}/edit`;
    case "tokens": {
      const { token, within } = route;
      const query = within === undefined ? "" : `?in=${e(within.tier)}${within.group === undefined ? "" : `/${e(within.group)}`}`;
      return `#/tokens${token === undefined ? "" : `/${e(token)}`}${query}`;
    }
    case "contrastEdit":
      return route.rule === undefined ? "#/contrast/new" : `#/contrast/${e(route.rule)}/edit`;
    case "componentEdit":
      return `#/components/${e(route.component)}/edit`;
    default:
      return `#/${route.name}`;
  }
}

/** The current route: set by navigate and replaceRoute as they change the hash, and by startRouter on any other hash change (Back, Forward, a typed address). */
export const route = signal<Route>({ name: "open" });

/**
 * navigate goes to r, adding a history entry. The route is set here as well
 * as on the hashchange that follows a task later, so what renders next
 * already sees r.
 */
export function navigate(r: Route): void {
  location.hash = hrefFor(r);
  route.value = parseRoute(location.hash);
}

/** replaceRoute goes to r in place of the current history entry; replaceState fires no hashchange, so the route is set here. */
export function replaceRoute(r: Route): void {
  history.replaceState(history.state, "", hrefFor(r));
  route.value = parseRoute(location.hash);
}

/** startRouter follows hashchange; it returns a function that stops it. */
export function startRouter(): () => void {
  const sync = () => {
    route.value = parseRoute(location.hash);
  };
  sync();
  addEventListener("hashchange", sync);
  return () => removeEventListener("hashchange", sync);
}
