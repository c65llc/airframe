// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// What a lint finding links to: its rule's page on the website, and the
// component or token it names, if any.

import type { Diagnostic } from "@c65llc/airframe-core";

import type { Route } from "./router.ts";

/** The site's rule pages. */
const RULES = "https://airframe.c65llc.com/rules/";

/** ruleUrl is the page of d's rule: its docs link when the core set one, else the rule's page by ID. */
export function ruleUrl(d: Diagnostic): string {
  return d.docs?.startsWith(RULES) ? d.docs : `${RULES}${encodeURIComponent(d.rule)}/`;
}

/** where is a finding's file and line. */
export function where(d: Diagnostic): string {
  return d.line ? `${d.file}:${d.line}` : d.file;
}

/**
 * subjectOf is the record a finding is about, as the core names it on the
 * finding (component or token): a component's page, or the token in the
 * tier browser's inspector. Nothing is read from the file or the path.
 */
export function subjectOf(d: Diagnostic): { label: string; route: Route } | null {
  if (d.component) return { label: `Component ${d.component}`, route: { name: "components", component: d.component } };
  if (d.token) return { label: `Token ${d.token}`, route: { name: "tokens", token: d.token } };
  return null;
}
