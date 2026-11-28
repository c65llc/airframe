// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Hash routes, ported from Starboard's, so the app works from any static
// host and offline:
//   #/                   Open a project
//   #/tokens             The tier browser
//   #/tokens/<name>/edit Edit one token
//   #/contrast           The contrast matrix
//   #/components[/<id>]  The component inventory, or one component
//   #/usages/<token>     A token's usages
//   #/diff               Compare with another checkout
//   #/lint               The lint findings
//   #/specimen           The specimen sheets

import { signal } from "@preact/signals";

export type Route =
  | { name: "open" }
  | { name: "tokens" }
  | { name: "tokenEdit"; token: string }
  | { name: "contrast" }
  | { name: "components"; component?: string }
  | { name: "usages"; token: string }
  | { name: "diff" }
  | { name: "lint" }
  | { name: "specimen" }
  | { name: "notFound" };

export type RouteName = Route["name"];

/** The routes whose page is one word, with nothing after it. */
const plain = ["tokens", "contrast", "diff", "lint", "specimen"] as const;

/** parseRoute reads a location hash such as "#/components/button". */
export function parseRoute(hash: string): Route {
  const path = hash.replace(/^#/, "").replace(/^\/+|\/+$/g, "");
  if (path.includes("?")) return { name: "notFound" };
  let parts: string[];
  try {
    parts = path === "" ? [] : path.split("/").map(decodeURIComponent);
  } catch {
    return { name: "notFound" };
  }
  const [head, id, ...rest] = parts;
  if (head === "tokens" && id !== undefined && id !== "" && rest.length === 1 && rest[0] === "edit") {
    return { name: "tokenEdit", token: id };
  }
  if (rest.length > 0) return { name: "notFound" };
  if (head === undefined) return { name: "open" };
  if ((plain as readonly string[]).includes(head)) {
    return id === undefined ? { name: head as (typeof plain)[number] } : { name: "notFound" };
  }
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
