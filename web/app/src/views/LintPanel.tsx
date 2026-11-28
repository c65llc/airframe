// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The project's lint findings (#/lint), ported from Starboard's lint
// panel: the core's report, errors first. Each finding links to its rule's
// page on the website (https://airframe.c65llc.com/rules/<id>/) and, when
// it names one, to the component or the token it is about. Long lists show
// their first rows until asked for the rest, so a large project's findings
// stay quick.

import { useState } from "preact/hooks";
import type { Diagnostic } from "@c65llc/airframe-core";

import { ruleUrl, subjectOf, where } from "../findings.ts";
import { hrefFor } from "../router.ts";
import { app } from "../store.ts";
import "./lint-panel.css";

const FIRST = 50;

function Finding({ d }: { d: Diagnostic }) {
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
      <a class="finding__docs" href={ruleUrl(d)} target="_blank" rel="noopener noreferrer">
        Rule<span class="visually-hidden"> {d.rule}</span>
      </a>
    </li>
  );
}

export function LintPanel() {
  const [all, setAll] = useState(false);
  const lint = app.lint.value;
  const diagnostics = lint ? [...lint.errors, ...lint.warnings] : [];
  const shown = all ? diagnostics : diagnostics.slice(0, FIRST);
  return (
    <main id="main" class="view lint-panel" aria-labelledby="lint-title">
      <div class="lint-panel__head">
        <h1 id="lint-title" class="lint-panel__title">
          Lint findings
        </h1>
      </div>
      {!lint ? (
        <p class="lint-panel__note">Linting…</p>
      ) : diagnostics.length === 0 ? (
        <p class="lint-panel__note">No findings: the project lints clean.</p>
      ) : (
        <ul class="lint-panel__list">
          {shown.map((d, i) => (
            <Finding key={`${d.file}:${d.line ?? 0}:${d.rule}:${i}`} d={d} />
          ))}
        </ul>
      )}
      {!all && diagnostics.length > FIRST ? (
        <button type="button" class="link-button lint-panel__more" onClick={() => setAll(true)}>
          Show all {diagnostics.length} findings
        </button>
      ) : null}
    </main>
  );
}
