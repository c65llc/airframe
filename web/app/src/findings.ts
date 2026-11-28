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
 * subjectOf is the record a finding is about, when it names one: a
 * component, by its file <content>/components/<id>.yaml, or a token, by
 * the DTCG path the core puts in a token file's finding.
 */
export function subjectOf(d: Diagnostic): { label: string; route: Route } | null {
  const component = /(?:^|\/)components\/([a-z0-9]+(?:-[a-z0-9]+)*)\.yaml$/.exec(d.file);
  if (component?.[1]) return { label: `Component ${component[1]}`, route: { name: "components", component: component[1] } };
  if (d.file.endsWith(".tokens.json") && d.path !== "") {
    return { label: `Token ${d.path}`, route: { name: "usages", token: d.path } };
  }
  return null;
}
