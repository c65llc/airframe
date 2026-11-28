// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The hover latency budget, on a generated project of about 600 tokens and
// 2,000 consumer files (fixtures.ts builds it at test time): once the
// project has loaded (its first lint done, the file open and its model
// and references read), a hover answers in under 300 ms. The numbers are
// printed for the record, with those of the steps before: the first lint,
// and a hover in a file opened and hovered at once (no warm-up).

import * as assert from "node:assert/strict";

import * as vscode from "vscode";

import { PERF_FILE } from "../../fixtures/fixtures.ts";
import { api, fileIn, hoverMarkdown } from "./helpers.ts";

const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";
const BUDGET_MS = 300;

/** timed is how long f takes, in ms. */
async function timed<T>(f: () => Promise<T>): Promise<[T, number]> {
  const start = performance.now();
  const value = await f();
  return [value, Math.round(performance.now() - start)];
}

/** positions is a position inside each var(--…) reference of doc. */
function positions(doc: vscode.TextDocument): vscode.Position[] {
  return [...doc.getText().matchAll(/var\(--/g)].map((m) => doc.positionAt((m.index ?? 0) + 6));
}

describe("hover latency on 600 tokens and 2,000 files", () => {
  it("answers in under 300 ms once the project has loaded", async () => {
    const [airframe, activateMs] = await timed(() => api());
    const p = airframe.projects.all()[0];
    assert.ok(p);
    const files = Object.keys(await airframe.projects.files(p));
    console.log(`      project: ${files.length} files read; activation and first lint ${activateMs} ms`);

    let invalidations = 0;
    airframe.projects.onDidInvalidate(() => invalidations++);
    const [, modelMs] = await timed(() => airframe.projects.model(p));
    console.log(`      the model (values twice, components): ${modelMs} ms`);

    // Cold: a file opened and hovered at once, its references not yet read.
    const cold = await vscode.workspace.openTextDocument(fileIn(workspace, "web/src/f1500.css"));
    await vscode.window.showTextDocument(cold);
    const [coldMd, coldMs] = await timed(() => hoverMarkdown(cold.uri, positions(cold)[0] ?? new vscode.Position(0, 0)));
    assert.ok(coldMd.some((m) => m.value.includes("Airframe token")));
    console.log(`      cold hover (file just opened, references read on demand): ${coldMs} ms`);

    // Loaded: the file open, its references and the model read.
    const doc = await vscode.workspace.openTextDocument(fileIn(workspace, PERF_FILE));
    await vscode.window.showTextDocument(doc);
    const [, loadMs] = await timed(async () => {
      await airframe.providers.refs(doc);
      await airframe.projects.model(p);
    });
    console.log(`      loading the file's references and the model: ${loadMs} ms (project invalidated ${invalidations} times so far)`);

    const times: number[] = [];
    for (let round = 0; round < 3; round++) {
      for (const pos of positions(doc)) {
        const [md, ms] = await timed(() => hoverMarkdown(doc.uri, pos));
        assert.ok(md.some((m) => m.value.includes("Airframe token")), `a card at ${pos.line}:${pos.character}`);
        times.push(ms);
      }
    }
    const sorted = [...times].sort((a, b) => a - b);
    const pct = (q: number) => sorted[Math.min(sorted.length - 1, Math.floor(q * sorted.length))];
    console.log(
      `      loaded hover: ${times.length} hovers, median ${pct(0.5)} ms, p95 ${pct(0.95)} ms, max ${sorted.at(-1)} ms (budget ${BUDGET_MS} ms)`,
    );
    assert.ok((sorted.at(-1) ?? Infinity) < BUDGET_MS, `every loaded hover under ${BUDGET_MS} ms: ${times.join(", ")}`);
  });
});
