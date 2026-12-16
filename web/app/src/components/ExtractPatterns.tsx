// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Extract Patterns… dialog (pattern-extract.ts): pick one of the HTML
// boards the comps globs match and see the patterns `airframe extract`
// finds in it. Read only: nothing is written.

import { useEffect, useRef, useState } from "preact/hooks";
import type { ExtractReport } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { app } from "../store.ts";
import { describePattern, extractOpen, propReads } from "../pattern-extract.ts";

const message = (err: unknown) => (err instanceof Error && err.message ? err.message : String(err));

type Boards = { boards: string[] } | { error: string };
type Shown = { board: string; report: ExtractReport } | { board: string; error: string };

export function ExtractPatterns() {
  const isOpen = extractOpen.value;
  const dialog = useRef<HTMLDialogElement>(null);
  const [boards, setBoards] = useState<Boards | null>(null);
  const [board, setBoard] = useState("");
  const [shown, setShown] = useState<Shown | null>(null);
  const files = app.files.value;

  useEffect(() => {
    const d = dialog.current;
    if (!d) return;
    if (isOpen && !d.open) d.showModal();
    if (!isOpen && d.open) d.close();
  }, [isOpen]);

  // Another project opened while the dialog was open: its boards were the
  // old project's, so the dialog closes rather than show them.
  const openHost = app.host.value;
  useEffect(() => {
    extractOpen.value = false;
  }, [openHost]);

  // The boards, again whenever the files change (a comps glob edited, a
  // board added), keeping the pick while it is still a board.
  useEffect(() => {
    if (!isOpen) return;
    let live = true;
    getCore()
      .extract(files)
      .then(
        (r) => {
          if (!live) return;
          setBoards({ boards: r.boards });
          setBoard((was) => (r.boards.includes(was) ? was : (r.boards[0] ?? "")));
        },
        (err: unknown) => live && setBoards({ error: message(err) }),
      );
    return () => {
      live = false;
    };
  }, [isOpen, files]);

  useEffect(() => {
    if (!isOpen || board === "") return;
    let live = true;
    getCore()
      .extract(files, board)
      .then(
        (r) => live && r.report && setShown({ board, report: r.report }),
        (err: unknown) => live && setShown({ board, error: message(err) }),
      );
    return () => {
      live = false;
    };
  }, [isOpen, board, files]);

  useEffect(() => {
    if (isOpen) return;
    setBoards(null);
    setBoard("");
    setShown(null);
  }, [isOpen]);

  const current = shown && shown.board === board ? shown : null;
  const list = boards && "boards" in boards ? boards.boards : null;
  return (
    <dialog ref={dialog} class="extract-patterns" aria-labelledby="extract-patterns-title" onClose={() => (extractOpen.value = false)}>
      <h2 id="extract-patterns-title">Extract Patterns</h2>
      {boards === null ? <p role="status">Finding the comps boards…</p> : null}
      {boards && "error" in boards ? <p role="alert">Could not read the project: {boards.error}. Fix it, then open Extract Patterns again.</p> : null}
      {list && list.length === 0 ? (
        <p role="status">
          No HTML board to read: add <code>comps:</code> globs that match your exported HTML comps to <code>airframe.yaml</code>, as <code>airframe extract</code> reads.
        </p>
      ) : null}
      {list && list.length > 0 ? (
        <>
          <label class="extract-patterns__field">
            <span>Board</span>
            <select value={board} onChange={(e) => setBoard(e.currentTarget.value)}>
              {list.map((b) => (
                <option key={b} value={b}>
                  {b}
                </option>
              ))}
            </select>
          </label>
          {current === null ? <p role="status">Reading the board…</p> : null}
          {current && "error" in current ? <p role="alert">Could not read {current.board}: {current.error}</p> : null}
          {current && "report" in current ? <Report report={current.report} /> : null}
        </>
      ) : null}
      <div class="extract-patterns__actions">
        <button type="button" class="button button--primary" onClick={() => (extractOpen.value = false)}>
          Done
        </button>
      </div>
    </dialog>
  );
}

function Report({ report }: { report: ExtractReport }) {
  return (
    <div class="extract-patterns__report" role="region" aria-label={`Patterns in ${report.board}`}>
      {report.problems.map((p) => (
        <p key={p} class="extract-patterns__problem">
          {p}
        </p>
      ))}
      {report.patterns.length === 0 ? <p role="status">{report.board} repeats no styled class.</p> : null}
      {report.patterns.map((pt) => (
        <section key={pt.class} class="extract-patterns__pattern">
          <h3>
            <code>.{pt.class}</code> <span>{describePattern(pt)}</span>
          </h3>
          <table>
            <thead>
              <tr>
                <th scope="col">Property</th>
                <th scope="col">Value</th>
                <th scope="col">Reads</th>
              </tr>
            </thead>
            <tbody>
              {pt.props.map((pr) => (
                <tr key={pr.name}>
                  <td>
                    <code>{pr.name}</code>
                  </td>
                  <td>
                    <code>{pr.value}</code>
                  </td>
                  <td>{propReads(pr)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      ))}
    </div>
  );
}
