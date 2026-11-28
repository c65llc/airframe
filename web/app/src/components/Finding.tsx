// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// One lint finding, as the lint panel lists it: its severity, rule,
// message and place, a link to the component or token it is about when
// the core names one, and its rule's page on the website (plain text in
// the desktop app: ExternalLink).

import type { Diagnostic } from "@c65llc/airframe-core";

import { ruleUrl, subjectOf, where } from "../findings.ts";
import { hrefFor } from "../router.ts";
import { ExternalLink } from "./ExternalLink.tsx";

export function Finding({ d }: { d: Diagnostic }) {
  const subject = subjectOf(d);
  return (
    <li class="finding">
      <div class="finding__row">
        <span class={`finding__severity finding__severity--${d.severity}`}>{d.severity === "warn" ? "warning" : d.severity}</span>{" "}
        <code class="finding__rule">{d.rule}</code> <span class="finding__message">{d.message}</span>{" "}
        {d.file ? <code class="finding__where">{where(d)}</code> : null}
      </div>
      {subject ? (
        <a class="finding__docs" href={hrefFor(subject.route)}>
          {subject.label}
        </a>
      ) : null}
      <ExternalLink class="finding__docs" href={ruleUrl(d)} newTab>
        Rule<span class="visually-hidden"> {d.rule}</span>
      </ExternalLink>
    </li>
  );
}
