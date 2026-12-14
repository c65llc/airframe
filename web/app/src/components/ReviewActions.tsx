// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useEffect, useRef, useState } from "preact/hooks";
import type { DiffReport } from "@c65llc/airframe-core";
import { agentDraft, agentOpen, usingLocal } from "../agent/store.ts";
import { getCore } from "../core.ts";
import { reviewNotes, reviewRequest } from "../diff/review.ts";
import type { ReviewSource } from "../diff/review.ts";
import { app } from "../store.ts";
import { paneOpen } from "../shell.ts";

function downloadNotes(text: string): void {
  const url = URL.createObjectURL(new Blob([text], { type: "text/markdown;charset=utf-8" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = "airframe-review.md";
  link.hidden = true;
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

/** Review a comparison using fresh lint, discarding results for older files or projects. */
export function ReviewActions({ report, source, disabled }: { report: DiffReport; source: ReviewSource; disabled: boolean }) {
  const host = app.host.value;
  const files = app.files.value;
  const sequence = useRef(0);
  const [preparing, setPreparing] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const canPrepare = host?.kind === "desktop" && usingLocal();
  useEffect(() => {
    sequence.current++;
    setPreparing(false);
    setProblem(null);
    return () => { sequence.current++; };
  }, [host, files, report, source, disabled]);

  async function prepare(kind: "notes" | "agent") {
    if (!host || disabled || preparing) return;
    const request = ++sequence.current;
    const current = () => request === sequence.current && app.host.peek() === host && app.files.peek() === files;
    setPreparing(true);
    setProblem(null);
    try {
      const lint = await getCore().lint(files);
      if (!current()) return;
      const evidence = { project: host.name, source, comparison: report, lint };
      if (kind === "agent") {
        if (host.kind !== "desktop" || !usingLocal()) {
          setProblem("The local agent is no longer selected. Select it in Agent settings and retry.");
          return;
        }
        agentDraft.request(host, reviewRequest(evidence));
        paneOpen.value = true;
        agentOpen.value = true;
        app.notice.value = "Review request added to the agent draft. Check it, then Send.";
      } else {
        downloadNotes(reviewNotes(evidence));
        app.notice.value = "Downloaded airframe-review.md with comparison evidence and current project lint.";
      }
    } catch (error) {
      if (current()) setProblem(`Review preparation failed: ${error instanceof Error ? error.message : String(error)}. Retry after checking the project files.`);
    } finally {
      if (current()) setPreparing(false);
    }
  }

  return <section aria-labelledby="review-title">
    <h2 id="review-title">Review</h2>
    <p class="view__note">Download comparison evidence and current project lint for your review.</p>
    <div class="diff__sources">
      <button type="button" class="button" disabled={!host || disabled || preparing} onClick={() => void prepare("notes")}>Download review notes</button>
      {canPrepare ? <button type="button" class="button" disabled={disabled || preparing} onClick={() => void prepare("agent")}>Prepare PR request</button> : null}
    </div>
    {canPrepare ? <p class="view__note">Prepare PR request adds an unsent request to your local agent. Review it before Send.</p> : null}
    {preparing ? <p role="status" class="view__note">Preparing review evidence…</p> : null}
    {problem ? <p role="alert" class="alert">{problem}</p> : null}
  </section>;
}
