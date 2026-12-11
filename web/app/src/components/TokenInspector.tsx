// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The tier browser's inspector (its side-panel pattern after Starboard's
// Inspector): one token as the core's show reports it, each mode key with
// its alias chain (and, for a derived colour, its relative colour syntax)
// and resolved value, the names each emitter writes for
// it, and the ways on: its usages and its edit page (none for a base
// token, which is read-only). Every string here is the project's and is
// rendered as text.

import { useEffect, useRef, useState } from "preact/hooks";
import type { ShownToken, ValuesToken } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { hrefFor, routeAvailable } from "../router.ts";
import { app } from "../store.ts";

interface Props {
  token: ValuesToken;
  close(): void;
}

function variantLabel(key: string): string {
  return key === "" ? "base" : key;
}

export function TokenInspector({ token, close }: Props) {
  const [shown, setShown] = useState<ShownToken | null>(null);
  const [error, setError] = useState<string | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const files = app.files.value;
  const showUsages = app.host.value?.showUsages?.bind(app.host.value);

  // Focus moves within the page, never into it: the effect runs after the
  // inspector paints, and by then the person may be elsewhere. In the VS
  // Code panel, focus taken into the webview makes it the active editor,
  // so a page that loaded (or followed the editor back to this token)
  // while they typed would take the editor from under them.
  useEffect(() => {
    if (document.hasFocus()) heading.current?.focus();
  }, [token.name]);

  useEffect(() => {
    let live = true;
    setShown(null);
    setError(null);
    getCore()
      .show(files, token.name)
      .then(
        (s) => {
          if (live) setShown(s as ShownToken);
        },
        (err: unknown) => {
          if (live) setError(err instanceof Error ? err.message : String(err));
        },
      );
    return () => {
      live = false;
    };
  }, [files, token.name]);

  const titleId = "inspector-title";
  return (
    <aside
      class="token-inspector"
      aria-labelledby={titleId}
      onKeyDown={(e) => {
        if (e.key === "Escape") close();
      }}
    >
      <div class="token-inspector__head">
        <h2 id={titleId} class="token-inspector__title" tabIndex={-1} ref={heading}>
          <code>{token.name}</code>
        </h2>
        <button type="button" class="button button--small" onClick={close}>
          Close<span class="visually-hidden"> the inspector</span>
        </button>
      </div>
      {token.description ? <p class="token-inspector__description">{token.description}</p> : null}
      <dl class="token-inspector__facts">
        <dt>Type</dt>
        <dd>{token.type || "—"}</dd>
        <dt>Tier</dt>
        <dd>{token.tier || "untiered"}</dd>
        {token.component ? (
          <>
            <dt>Component</dt>
            <dd>
              {routeAvailable("components") ? (
                <a href={hrefFor({ name: "components", component: token.component })}>{token.component}</a>
              ) : (
                token.component
              )}
            </dd>
          </>
        ) : null}
        {token.retired ? (
          <>
            <dt>Retired</dt>
            <dd>yes</dd>
          </>
        ) : null}
        {token.layer ? (
          <>
            <dt>Base</dt>
            <dd>{token.layer} (read-only)</dd>
          </>
        ) : null}
      </dl>
      {token.layer ? (
        <p class="token-inspector__note">
          This token is the base {token.layer}&rsquo;s, which this project extends. Change it in the base&rsquo;s repository,
          then move the pin with <code>airframe extends update</code>.
        </p>
      ) : null}
      <div class="token-inspector__actions">
        {token.layer ? null : (
          <a class="button button--small button--primary" href={hrefFor({ name: "tokenEdit", token: token.name })}>
            Edit<span class="visually-hidden"> {token.name}</span>
          </a>
        )}
        {routeAvailable("usages") ? (
          <a class="button button--small" href={hrefFor({ name: "usages", token: token.name })}>
            Usages<span class="visually-hidden"> of {token.name}</span>
          </a>
        ) : showUsages ? (
          // Where the usages page is not, the host's editor shows them.
          <button type="button" class="button button--small" onClick={() => showUsages(token.name)}>
            Usages<span class="visually-hidden"> of {token.name}</span>
          </button>
        ) : null}
      </div>

      <h3 class="token-inspector__subtitle">Mode keys</h3>
      {error ? (
        <p class="token-inspector__note" role="alert">
          {error}
        </p>
      ) : !shown ? (
        <p class="token-inspector__note">Reading…</p>
      ) : (
        <table class="token-inspector__table">
          <caption class="visually-hidden">The value of {token.name} under each mode key</caption>
          <thead>
            <tr>
              <th scope="col">Key</th>
              <th scope="col">Alias chain</th>
              <th scope="col">Resolved</th>
            </tr>
          </thead>
          <tbody>
            {shown.values.map((v) => (
              <tr key={v.key}>
                <th scope="row">
                  <code>{v.key}</code>
                </th>
                <td>
                  <code>{v.chain.join(" → ")}</code>
                  {v.value.startsWith("oklch(from ") ? (
                    <>
                      <br />
                      <span class="token-inspector__note">derived: </span>
                      <code>{v.value}</code>
                    </>
                  ) : null}
                </td>
                <td>{v.problem ? <span class="value--error">{v.problem}</span> : <code>{v.resolved ?? v.value}</code>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      <h3 class="token-inspector__subtitle">Emitted names</h3>
      {token.names.length === 0 ? (
        <p class="token-inspector__note">No platform emits a name for it.</p>
      ) : (
        <table class="token-inspector__table">
          <caption class="visually-hidden">The names each platform's emitter writes for {token.name}</caption>
          <thead>
            <tr>
              <th scope="col">Platform</th>
              <th scope="col">Variant</th>
              <th scope="col">Name</th>
            </tr>
          </thead>
          <tbody>
            {token.names.map((n) => (
              <tr key={`${n.platform}:${n.format}:${n.key}:${n.name}`}>
                <td>
                  {n.platform} <span class="token-inspector__format">{n.format}</span>
                </td>
                <td>
                  <code>{variantLabel(n.key)}</code>
                </td>
                <td>
                  <code>{n.name}</code>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </aside>
  );
}
