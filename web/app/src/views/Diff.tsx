// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The diff (#/diff): how the open project's tokens differ from another
// version's. The other version is a second folder the user opens (read
// view-only, through the same scope logic as any opened folder), compared
// by the core's diff; or an `airframe diff --format json` file the CLI
// wrote, shown as it is. Added, removed, possibly renamed and changed
// tokens, each changed value with its before and after swatch in its
// context. A browser cannot read git: comparing with a ref is the CLI's.

import { useEffect, useRef, useState } from "preact/hooks";
import type { DiffChange, DiffReport, DiffToken } from "@c65llc/airframe-core";

import { ValueCell } from "../components/ValueCell.tsx";
import { getCore } from "../core.ts";
import { contextLabel, parseImported, sideLabel } from "../diff/report.ts";
import { fromDirectoryInput } from "../host/readonly.ts";
import { hrefFor } from "../router.ts";
import { app } from "../store.ts";
import "../edit/edit.css";
import "./inventory.css";
import "./tier-browser.css";

/** Makes a file input pick a folder, from its first render (webkitdirectory is not in Preact's JSX types). */
const DIRECTORY = { webkitdirectory: true } as Record<string, unknown>;

/** Where the shown report came from. */
type Source = { kind: "folder"; name: string } | { kind: "import"; name: string };

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

function TokenList({ title, list }: { title: string; list: DiffToken[] }) {
  return (
    <section aria-labelledby={`diff-${title}`}>
      <h2 id={`diff-${title}`}>
        {title} <span class="inventory__sub">{list.length}</span>
      </h2>
      {list.length === 0 ? (
        <p class="view__note">None.</p>
      ) : (
        <div class="inventory__scroll">
          <table class="inventory__table">
            <caption class="visually-hidden">{title} tokens with their base value</caption>
            <thead>
              <tr>
                <th scope="col">Token</th>
                <th scope="col">Type</th>
                <th scope="col">Tier</th>
                <th scope="col">Base value</th>
              </tr>
            </thead>
            <tbody>
              {list.map((t) => (
                <tr key={t.name}>
                  <th scope="row">
                    <code>{t.name}</code>
                  </th>
                  <td>{t.type}</td>
                  <td>{t.tier ?? "—"}</td>
                  <td>
                    <ValueCell value={t.value} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}

function Change({ c }: { c: DiffChange }) {
  if (c.kind === "value") {
    return (
      <tr>
        <th scope="row">value at {contextLabel(c.context)}</th>
        <td>
          <ValueCell value={c.before} />
        </td>
        <td>
          <ValueCell value={c.after} />
        </td>
      </tr>
    );
  }
  return (
    <tr>
      <th scope="row">{c.kind}</th>
      <td>{String(c.before)}</td>
      <td>{String(c.after)}</td>
    </tr>
  );
}

function Report({ report, source }: { report: DiffReport; source: Source }) {
  const empty = report.added.length + report.removed.length + report.changed.length === 0;
  return (
    <>
      <p class="view__note" role="status">
        {source.kind === "folder" ? (
          <>
            From the folder <code>{source.name}</code> to this project:
          </>
        ) : (
          <>
            Imported <code>{source.name}</code>: from {sideLabel(report.from)} to {sideLabel(report.to)}:
          </>
        )}{" "}
        {report.added.length} added, {report.removed.length} removed, {report.renamed.length} possibly renamed, {report.changed.length}{" "}
        changed.
      </p>
      {empty ? <p class="view__note">The tokens are the same.</p> : null}
      <TokenList title="Added" list={report.added} />
      <TokenList title="Removed" list={report.removed} />
      <section aria-labelledby="diff-renamed">
        <h2 id="diff-renamed">
          Possibly renamed <span class="inventory__sub">{report.renamed.length}</span>
        </h2>
        {report.renamed.length === 0 ? (
          <p class="view__note">None.</p>
        ) : (
          <ul class="inventory__list">
            {report.renamed.map((r) => (
              <li key={`${r.from}:${r.to}`}>
                <code>{r.from}</code>
                <span class="diff__arrow" aria-hidden="true">
                  →
                </span>
                <span class="visually-hidden"> may be </span>
                <code>{r.to}</code>
              </li>
            ))}
          </ul>
        )}
      </section>
      <section aria-labelledby="diff-changed">
        <h2 id="diff-changed">
          Changed <span class="inventory__sub">{report.changed.length}</span>
        </h2>
        {report.changed.length === 0 ? <p class="view__note">None.</p> : null}
        {report.changed.map((t) => (
          <section key={t.name} aria-labelledby={`changed-${t.name}`}>
            <h3 id={`changed-${t.name}`}>
              <code>{t.name}</code>
            </h3>
            <div class="inventory__scroll">
              <table class="inventory__table">
                <caption class="visually-hidden">How {t.name} changed</caption>
                <thead>
                  <tr>
                    <th scope="col">Change</th>
                    <th scope="col">Before</th>
                    <th scope="col">After</th>
                  </tr>
                </thead>
                <tbody>
                  {t.changes.map((c, i) => (
                    <Change key={i} c={c} />
                  ))}
                </tbody>
              </table>
            </div>
          </section>
        ))}
      </section>
    </>
  );
}

export function Diff() {
  const files = app.files.value;
  const folderInput = useRef<HTMLInputElement>(null);
  const [base, setBase] = useState<{ name: string; files: Record<string, string> } | null>(null);
  const [shown, setShown] = useState<{ report: DiffReport; source: Source } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  // A folder's diff follows the project as it changes.
  useEffect(() => {
    if (!base) return;
    let live = true;
    setBusy(true);
    getCore()
      .diff(base.files, files)
      .then(
        (report) => {
          if (!live) return;
          setShown({ report, source: { kind: "folder", name: base.name } });
          setError(null);
        },
        (err: unknown) => live && setError(message(err)),
      )
      .finally(() => live && setBusy(false));
    return () => {
      live = false;
    };
  }, [base, files]);

  async function openFolder(list: FileList) {
    setError(null);
    try {
      const host = await fromDirectoryInput(list, { scope: (f) => getCore().scope(f) });
      setBase({ name: host.name, files: await host.readAll() });
    } catch (err) {
      setError(message(err));
    }
  }

  async function importReport(file: File) {
    setError(null);
    setBase(null);
    const got = parseImported(await file.text());
    if ("problem" in got) {
      setShown(null);
      setError(got.problem);
      return;
    }
    setShown({ report: got.report, source: { kind: "import", name: file.name } });
  }

  return (
    <main id="main" class="view inventory" aria-labelledby="diff-title">
      <h1 id="diff-title">Diff</h1>
      <p class="view__note">
        Compare this project with another version of it: open a second folder (a checkout of another branch or tag), read
        view-only, or import what <code>airframe diff --format json</code> printed. A browser cannot read git, so comparing
        with a git ref is the CLI's: <code>airframe diff main</code>.
      </p>
      <div class="diff__sources">
        <button type="button" class="button" disabled={busy} onClick={() => folderInput.current?.click()}>
          Compare with a folder…
        </button>
        <label class="button">
          Import a diff JSON…
          <input
            type="file"
            accept=".json,application/json"
            class="visually-hidden"
            onChange={(e) => {
              const f = e.currentTarget.files?.[0];
              if (f) void importReport(f);
              e.currentTarget.value = "";
            }}
          />
        </label>
        <input
          ref={folderInput}
          type="file"
          hidden
          {...DIRECTORY}
          aria-label="The folder to compare with"
          onChange={(e) => {
            const list = e.currentTarget.files;
            if (list && list.length > 0) void openFolder(list);
          }}
        />
      </div>
      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : null}
      {shown ? <Report report={shown.report} source={shown.source} /> : null}
      {!shown && !error ? (
        <p class="view__note">
          Nothing compared yet. The <a href={hrefFor({ name: "tokens" })}>tokens</a> show this project as it is.
        </p>
      ) : null}
    </main>
  );
}
