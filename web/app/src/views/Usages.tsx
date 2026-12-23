// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// One token's usages (#/usages/<token>), from the core's usages: every
// consumer read, by platform, at file:line:col with its raw text, how it
// reached the token (directly or through a declared wrapper) and, for a
// component's token, whether the reader owns it; then the tokens that alias
// it. An unknown token shows the core's own message.

import { TokenGroupNav } from "../components/TokenGroupNav.tsx";
import { getCore } from "../core.ts";
import { useState } from "preact/hooks";
import { contextLabel } from "../edit/form.ts";
import { hrefFor } from "../router.ts";
import type { Route } from "../router.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import { byPlatform, readerLabel, viaLabel } from "../usages/group.ts";
import "./inventory.css";

export function Usages({ route }: { route: Route }) {
  const files = app.files.value;
  const token = route.name === "usages" ? route.token : "";
  const [transitive, setTransitive] = useState(false);
  const { value: u, error } = useCoreCall(() => getCore().usages(files, token, undefined, { transitive }), [files, token, transitive]);
  const all = useCoreCall(() => getCore().values(files, { contexts: [{}] }), [files]);
  const record = all.value?.tokens.find((t) => t.name === token || t.path.join(".") === token);
  const groups = u ? byPlatform(u.references) : [];
  return (
    <main id="main" class="view inventory" aria-labelledby="usages-title">
      <h1 id="usages-title">
        Usages of <code>{token}</code>
      </h1>
      {record && all.value ? <TokenGroupNav token={record} tokens={all.value.tokens} to="usages" /> : null}
      <label class="radio">
        <input type="checkbox" checked={transitive} onChange={(event) => setTransitive(event.currentTarget.checked)} /> Show downstream impact
      </label>
      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : !u ? (
        <p class="view__note">Scanning…</p>
      ) : (
        <>
          <p class="view__note">
            <a href={hrefFor({ name: "tokens", token: u.name })}>Inspect {u.name}</a> · tier {u.tier || "none"}
            {u.component ? (
              <>
                {" "}
                · component <a href={hrefFor({ name: "components", component: u.component })}>{u.component}</a>
              </>
            ) : null}{" "}
            · {u.references.length} {u.references.length === 1 ? "read" : "reads"}
          </p>
          {groups.length === 0 ? <p class="view__note">No consumer file reads it.</p> : null}
          {groups.map((g) => (
            <section key={g.platform} aria-labelledby={`usages-${g.platform}`}>
              <h2 id={`usages-${g.platform}`}>
                {g.platform}{" "}
                <span class="inventory__sub">
                  {g.refs.length} {g.refs.length === 1 ? "read" : "reads"}
                </span>
              </h2>
              <div class="inventory__scroll" tabIndex={0} role="group" aria-label={`Reads on ${g.platform}`}>
                <table class="inventory__table">
                  <caption class="visually-hidden">
                    Reads of {u.name} on {g.platform}
                  </caption>
                  <thead>
                    <tr>
                      <th scope="col">Where</th>
                      <th scope="col">Text</th>
                      <th scope="col">Route</th>
                      <th scope="col">Reader</th>
                    </tr>
                  </thead>
                  <tbody>
                    {g.refs.map((r) => {
                      const reader = readerLabel(r);
                      return (
                        <tr key={`${r.file}:${r.line}:${r.col}`}>
                          <th scope="row">
                            <code>
                              {r.file}:{r.line}:{r.col}
                            </code>
                          </th>
                          <td>
                            <code>{r.raw}</code>
                          </td>
                          <td>{viaLabel(r.via)}</td>
                          <td class={reader === "not owner" ? "usages__reader usages__reader--not" : "usages__reader"}>
                            {reader || "—"}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </section>
          ))}
          <section aria-labelledby="aliased-title">
            <h2 id="aliased-title">Aliased by</h2>
            {u.aliasedBy.length === 0 ? (
              <p class="view__note">No token aliases it.</p>
            ) : (
              <ul class="inventory__list">
                {u.aliasedBy.map((a) => (
                  <li key={`${a.name}:${a.key}:${a.part ?? ""}`}>
                    <a href={hrefFor({ name: "usages", token: a.name })}>
                      <code>{a.name}</code>
                    </a>{" "}
                    <span class="inventory__sub">
                      {a.key.includes(":") ? `${contextLabel(a.key)} value` : "its value"}
                      {a.part ? ` · ${a.part}` : ""} · {a.file}:{a.line}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </section>
          {transitive && u.impact ? (
            <section aria-labelledby="impact-title">
              <h2 id="impact-title">Downstream impact</h2>
              <p class="view__note">These tokens depend on {u.name} in each context. Their values may change when it changes.</p>
              {u.impact.map((context) => (
                <section key={context.context}>
                  <h3>{context.context ? contextLabel(context.context) : "Base values"}</h3>
                  {context.tokens.length === 0 ? <p class="view__note">No downstream tokens in this context.</p> : (
                    <ul class="inventory__list">
                      {context.tokens.map((dependent) => (
                        <li key={dependent.name}>
                          <a href={hrefFor({ name: "usages", token: dependent.name })}><code>{dependent.chain.join(" → ")}</code></a>
                          {dependent.component ? <span class="inventory__sub"> · component {dependent.component}</span> : null}
                          {dependent.references.length === 0 ? <p class="view__note">No direct consumer reads.</p> : (
                            <ul>
                              {dependent.references.map((reference) => (
                                <li key={`${reference.platform}:${reference.file}:${reference.line}:${reference.col}`}>
                                  <code>{reference.platform} · {reference.file}:{reference.line}:{reference.col}</code>
                                  {" · "}{viaLabel(reference.via)}{readerLabel(reference) ? ` · ${readerLabel(reference)}` : ""}
                                </li>
                              ))}
                            </ul>
                          )}
                        </li>
                      ))}
                    </ul>
                  )}
                </section>
              ))}
            </section>
          ) : null}
        </>
      )}
    </main>
  );
}
