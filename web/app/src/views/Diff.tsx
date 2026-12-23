// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The diff (#/diff): how the open project's tokens differ from another
// version's. The other version is a second folder the user opens (read
// view-only, through the same scope logic as any opened folder), compared
// by the core's diff; or an `airframe diff --format json` file the CLI
// wrote, shown as it is. Added, removed, possibly renamed and changed
// tokens, each changed value with its before and after swatch in its
// context. A browser cannot read git: comparing with a ref is the CLI's,
// and the desktop app's, whose Rust side reads a branch or tag's files
// (scoped by core.scope, as any read is) for core.diff: "Compare git refs".

import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { DiffChange, DiffChanged, DiffReport, DiffToken } from "@c65llc/airframe-core";

import { SectionNav } from "../components/SectionNav.tsx";
import { ReviewActions } from "../components/ReviewActions.tsx";
import type { ReviewSource } from "../diff/review.ts";
import { ValueCell } from "../components/ValueCell.tsx";
import { getCore } from "../core.ts";
import { contextLabel, parseImported, sideLabel } from "../diff/report.ts";
import type { DesktopHost } from "../host/desktop.ts";
import type { GitRefs } from "../host/desktop-messages.ts";
import { fromDirectoryInput } from "../host/readonly.ts";
import { hrefFor } from "../router.ts";
import { app, desktop, openDesktopFolder } from "../store.ts";
import "../edit/edit.css";
import "./inventory.css";
import "./tier-browser.css";

/** Makes a file input pick a folder, from its first render (webkitdirectory is not in Preact's JSX types). */
const DIRECTORY = { webkitdirectory: true } as Record<string, unknown>;

/** Where the shown report came from. */
type Source = ReviewSource;

/** The working tree, as a side of "Compare git refs": the project as the app has it. */
const WORKING_TREE = "";

/** sideName is a side of "Compare git refs" as shown: a ref's short name, or the working tree. */
function sideName(refs: GitRefs, name: string): string {
  if (name === WORKING_TREE) return "the working tree";
  return [...refs.branches, ...refs.tags].find((r) => r.name === name)?.short ?? name;
}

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
        <div class="inventory__scroll" tabIndex={0} role="group" aria-label={title}>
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

function ChangedTokens({ changes, groupAliases }: { changes: DiffChanged[]; groupAliases: boolean }) {
  const nodes = new Map(changes.map((change) => [change.name, change]));
  const parents = new Map<string, string>();
  if (groupAliases) {
    for (const token of changes) {
      const path = new Set([token.name]);
      let next = token.propagatedFrom;
      while (next && nodes.has(next) && !path.has(next)) {
        path.add(next);
        next = nodes.get(next)?.propagatedFrom;
      }
      if (token.propagatedFrom && nodes.has(token.propagatedFrom) && (!next || !path.has(next))) {
        parents.set(token.name, token.propagatedFrom);
      }
    }
  }
  const children = new Map<string, DiffChanged[]>();
  for (const token of changes) {
    const parent = parents.get(token.name);
    if (!parent) continue;
    const items = children.get(parent) ?? [];
    items.push(token);
    children.set(parent, items);
  }
  const renderToken = (token: DiffChanged) => (
    <section key={token.name} aria-labelledby={`changed-${token.name}`} class="diff__change">
      <h3 id={`changed-${token.name}`} tabIndex={-1}><code>{token.name}</code></h3>
      {parents.has(token.name) && <p class="inventory__sub">Propagated via alias · {parents.get(token.name)}</p>}
      <div class="inventory__scroll" tabIndex={0} role="group" aria-label={`How ${token.name} changed`}>
        <table class="inventory__table">
          <caption class="visually-hidden">How {token.name} changed</caption>
          <thead><tr><th scope="col">Change</th><th scope="col">Before</th><th scope="col">After</th></tr></thead>
          <tbody>{token.changes.map((change, index) => <Change key={index} c={change} />)}</tbody>
        </table>
      </div>
      {(children.get(token.name) ?? []).map(renderToken)}
    </section>
  );
  return <>{changes.filter((token) => !parents.has(token.name)).map(renderToken)}</>;
}

function Report({ report, source, busy, studio }: { report: DiffReport; source: Source; busy: boolean; studio: boolean }) {
  const empty = report.added.length + report.removed.length + report.changed.length === 0;
  return (
    <>
      <p class="view__note" role="status">
        {source.kind === "folder" ? (
          <>
            From the folder <code>{source.name}</code> to this project:
          </>
        ) : source.kind === "refs" ? (
          <>
            From <code>{source.base}</code> to <code>{source.head}</code>:
          </>
        ) : (
          <>
            Imported <code>{source.name}</code>: from {sideLabel(report.from)} to {sideLabel(report.to)}:
          </>
        )}{" "}
        {report.added.length} added, {report.removed.length} removed, {report.renamed.length} possibly renamed, {report.changed.length}{" "}
        changed.
      </p>
      <ReviewActions report={report} source={source} disabled={busy} />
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
        <ChangedTokens changes={report.changed} groupAliases={studio} />
      </section>
    </>
  );
}

/** A select of the sides "Compare git refs" offers: the working tree, the branches and the tags. */
function RefSelect({ id, label, refs, value, set }: { id: string; label: string; refs: GitRefs; value: string; set(v: string): void }) {
  return (
    <div class="field">
      <label for={id}>{label}</label>
      <select id={id} value={value} onChange={(e) => set(e.currentTarget.value)}>
        <option value={WORKING_TREE}>Working tree</option>
        {refs.branches.length > 0 ? (
          <optgroup label="Branches">
            {refs.branches.map((r) => (
              <option key={r.name} value={r.name}>
                {r.short}
              </option>
            ))}
          </optgroup>
        ) : null}
        {refs.tags.length > 0 ? (
          <optgroup label="Tags">
            {refs.tags.map((r) => (
              <option key={r.name} value={r.name}>
                {r.short}
              </option>
            ))}
          </optgroup>
        ) : null}
      </select>
    </div>
  );
}

/**
 * GitRefs is the desktop app's "Compare git refs": a base and a head, each
 * a branch, a tag or the working tree. compare reads each ref's files
 * through Rust (null for the working tree, which follows the project).
 */
function CompareRefs({ host, busy, compare }: { host: DesktopHost; busy: boolean; compare(base: string, head: string, refs: GitRefs): void }) {
  const [refs, setRefs] = useState<GitRefs | null>(null);
  const [problem, setProblem] = useState<string | null>(null);
  const [base, setBaseRef] = useState<string>(WORKING_TREE);
  const [head, setHeadRef] = useState<string>(WORKING_TREE);
  useEffect(() => {
    let live = true;
    host.gitRefs().then(
      (got) => {
        if (!live) return;
        setRefs(got);
        setBaseRef(got.current ?? got.branches[0]?.name ?? got.tags[0]?.name ?? WORKING_TREE);
      },
      (err: unknown) => live && setProblem(message(err)),
    );
    return () => {
      live = false;
    };
  }, [host]);
  return (
    <fieldset class="diff__refs">
      <legend>Compare git refs</legend>
      {problem ? (
        <p class="view__note">{problem}</p>
      ) : !refs ? (
        <p class="view__note">Reading the branches and tags…</p>
      ) : (
        <form
          class="diff__refs-form"
          aria-label="Compare git refs"
          onSubmit={(e) => {
            e.preventDefault();
            compare(base, head, refs);
          }}
        >
          <RefSelect id="diff-base" label="Base" refs={refs} value={base} set={setBaseRef} />
          <RefSelect id="diff-head" label="Head" refs={refs} value={head} set={setHeadRef} />
          <button type="submit" class="button" disabled={busy || base === head}>
            Compare
          </button>
        </form>
      )}
    </fieldset>
  );
}

export function Diff() {
  const files = app.files.value;
  const host = app.host.value;
  const studio = desktop || host?.kind === "desktop";
  const request = useRef(0);
  const [pair, setPair] = useState<{ owner: typeof host; base: Record<string, string> | null; head: Record<string, string> | null; source: Source } | null>(null);
  const folderInput = useRef<HTMLInputElement>(null);
  const [base, setBase] = useState<{ owner: typeof host; name: string; files: Record<string, string> } | null>(null);
  const [shown, setShown] = useState<{ owner: typeof host; report: DiffReport; source: Source } | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  // Reset synchronously so a first interaction cannot be cleared by a delayed mount effect.
  useLayoutEffect(() => {
    request.current++;
    setPair(null); setBase(null); setShown(null); setError(null); setBusy(false);
  }, [host]);

  // A refs comparison's working-tree side follows the project as it changes.
  useEffect(() => {
    if (!pair || pair.owner !== host) return;
    let live = true;
    const sequence = request.current;
    const current = () => live && sequence === request.current && app.host.peek() === host && app.files.peek() === files;
    setShown(null);
    setBusy(true);
    getCore()
      .diff(pair.base ?? files, pair.head ?? files, studio)
      .then(
        (report) => {
          if (!current()) return;
          setShown({ owner: host, report, source: pair.source });
          setError(null);
        },
        (err: unknown) => current() && setError(`Comparison failed: ${message(err)}. Check these versions and retry.`),
      )
      .finally(() => current() && setBusy(false));
    return () => {
      live = false;
    };
  }, [pair, files, studio]);

  async function compareRefs(h: DesktopHost, base: string, head: string, refs: GitRefs) {
    const sequence = ++request.current;
    const current = () => sequence === request.current && app.host.peek() === host;
    setError(null); setShown(null); setPair(null);
    setBase(null);
    setBusy(true);
    try {
      const read = (name: string) => (name === WORKING_TREE ? Promise.resolve(null) : h.readRef(name));
      const [b, hd] = await Promise.all([read(base), read(head)]);
      if (!current()) return;
      setPair({ owner: host, base: b, head: hd, source: { kind: "refs", base: sideName(refs, base), head: sideName(refs, head) } });
    } catch (err) {
      if (current()) { setError(message(err)); setBusy(false); }
    }
  }

  // A folder's diff follows the project as it changes.
  useEffect(() => {
    if (!base || base.owner !== host) return;
    let live = true;
    const sequence = request.current;
    const current = () => live && sequence === request.current && app.host.peek() === host && app.files.peek() === files;
    setShown(null);
    setBusy(true);
    getCore()
      .diff(base.files, files, studio)
      .then(
        (report) => {
          if (!current()) return;
          setShown({ owner: host, report, source: { kind: "folder", name: base.name } });
          setError(null);
        },
        (err: unknown) => current() && setError(`Comparison failed: ${message(err)}. Check these versions and retry.`),
      )
      .finally(() => current() && setBusy(false));
    return () => {
      live = false;
    };
  }, [base, files]);

  async function openFolder(list: FileList) {
    const sequence = ++request.current;
    const owner = host;
    const current = () => sequence === request.current && app.host.peek() === owner;
    setError(null); setShown(null); setPair(null); setBase(null); setBusy(true);
    try {
      const opened = await fromDirectoryInput(list, { scope: (f) => getCore().scope(f) });
      const read = await opened.readAll();
      if (current()) setBase({ owner, name: opened.name, files: read });
    } catch (err) {
      if (current()) { setError(message(err)); setBusy(false); }
    }
  }

  async function importReport(file: File) {
    const sequence = ++request.current;
    const owner = host;
    const current = () => sequence === request.current && app.host.peek() === owner;
    setError(null); setShown(null); setBase(null); setPair(null); setBusy(true);
    try {
      const text = await file.text();
      if (!current()) return;
      const got = parseImported(text);
      if ("problem" in got) setError(got.problem);
      else setShown({ owner, report: got.report, source: { kind: "import", name: file.name } });
    } catch (err) {
      if (current()) setError(`Could not read the diff report: ${message(err)}. Choose the file again and retry.`);
    } finally {
      if (current()) setBusy(false);
    }
  }

  const report = shown && shown.owner === host ? shown.report : null;
  return (
    <main id="main" class="view inventory" aria-labelledby="diff-title">
      <h1 id="diff-title">Diff</h1>
      <SectionNav label="Changed tokens" back={{ text: "All tokens", href: hrefFor({ name: "tokens" }) }}
        empty={report ? "No token changed." : "Listed here once two versions are compared."}
        items={(report?.changed ?? []).map((token) => ({ key: token.name, label: token.name, current: false, onSelect: () => {
          const heading = document.getElementById(`changed-${token.name}`);
          heading?.scrollIntoView({ block: "start" });
          heading?.focus({ preventScroll: true });
        } }))} />
      {host?.kind === "desktop" ? (
        <>
          <p class="view__note">
            Compare two versions of this project: any two of its branches, tags and the working tree, read from git without
            checking either out. Or compare with a second folder, such as a checkout of another branch, or import a saved
            diff report.
          </p>
          <CompareRefs
            host={host as DesktopHost}
            busy={busy}
            compare={(b, h, refs) => void compareRefs(host as DesktopHost, b, h, refs)}
          />
        </>
      ) : studio ? (
        <>
          <p class="view__note">This example is held in memory. Open a local Git repository to compare branches, tags, or your working tree.</p>
          <button type="button" class="button button--primary" onClick={() => void openDesktopFolder()}>Open Git Repository…</button>
        </>
      ) : (
        <p class="view__note">
          Compare this project with another version of it: open a second folder (a checkout of another branch or tag), read
          view-only, or import what <code>airframe diff --format json</code> printed. A browser cannot read git, so comparing
          with a git ref is the CLI's, or the desktop app's: <code>airframe diff main</code>.
        </p>
      )}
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
      {busy ? <p role="status" class="view__note">Comparing…</p> : null}
      {shown && shown.owner === host ? <Report report={shown.report} source={shown.source} busy={busy} studio={studio} /> : null}
      {!shown && !error && !busy ? (
        <p class="view__note">
          Nothing compared yet. The <a href={hrefFor({ name: "tokens" })}>tokens</a> show this project as it is.
        </p>
      ) : null}
    </main>
  );
}
