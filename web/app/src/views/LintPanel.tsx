// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The project's lint findings (#/lint), ported from Starboard's lint
// panel: the core's report, errors first. Each finding (Finding.tsx) links
// to its rule's page on the website (https://airframe.c65llc.com/rules/<id>/;
// its URL as text in the desktop app) and, when
// it names one, to the component or the token it is about. Long lists show
// their first rows until asked for the rest, so a large project's findings
// stay quick.

import { useState } from "preact/hooks";

import { Finding } from "../components/Finding.tsx";
import { app } from "../store.ts";
import "./lint-panel.css";

const FIRST = 50;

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
