// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The component inventory (#/components) and one component
// (#/components/<id>), from the core's components: each component's noun,
// rulings and their status, and per platform its implementation, its n/a reason,
// or missing, in words. The detail page adds its description and variants,
// lists the tokens it owns (each opening the token inspector), its owners,
// hosts, and the consumer files
// per platform with their read counts. Every string is the project's and
// is rendered as text.

import type { Component } from "@c65llc/airframe-core";

import { SectionNav } from "../components/SectionNav.tsx";
import { getCore } from "../core.ts";
import { coverage } from "../inventory/coverage.ts";
import type { Coverage } from "../inventory/coverage.ts";
import { isUnsaved } from "../drafts.ts";
import { hrefFor } from "../router.ts";
import type { Route } from "../router.ts";
import { hasSuiteRecord, jumpToSuiteRecord } from "../shell-adapter.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import "./inventory.css";

/** The components and the configured platforms, which the coverage columns follow: one call. */
function useInventory() {
  const files = app.files.value;
  return useCoreCall(() => getCore().components(files), [files]);
}

function CoverageCell({ c }: { c: Coverage }) {
  if (c.kind === "missing") {
    return (
      <td class="coverage coverage--missing">
        <strong>missing</strong>
      </td>
    );
  }
  // An n/a reason is prose; an implementation is a path.
  if (c.kind === "na") return <td class="coverage coverage--na">{c.text}</td>;
  return (
    <td class="coverage">
      <code>{c.text}</code>
    </td>
  );
}

function RulingText({ c }: { c: Component }) {
  if (c.rulings.length === 0) {
    return (
      <>
        <span class="inventory__sub">no ref</span> <span class="inventory__status">{c.ruling.status}</span>
      </>
    );
  }
  return (
    <>
      {c.rulings.map((r, i) => {
        const prefix = "@ruling:";
        const id = r.ref.startsWith(prefix) ? r.ref.slice(prefix.length) : "";
        const linked = id !== "" && hasSuiteRecord("gantry", "ruling", id);
        return (
          <span key={r.ref}>
            {i > 0 ? ", " : null}
            {linked ? (
              <button type="button" class="button" aria-label={`Open ruling ${id} in Gantry`}
                onClick={() => { jumpToSuiteRecord("gantry", "ruling", id); }}><code>{r.ref}</code></button>
            ) : <code>{r.ref}</code>} <span class="inventory__status">{r.status}</span>
            {r.supersededBy ? <span class="inventory__sub"> superseded by {r.supersededBy}</span> : null}
          </span>
        );
      })}
    </>
  );
}

function Inventory({ components, platforms }: { components: Component[]; platforms: string[] }) {
  if (components.length === 0) {
    return (
      <p class="view__note">
        The project has no components. A component is a file in <code>&lt;content&gt;/components</code>.
      </p>
    );
  }
  return (
    <div class="inventory__scroll">
      <table class="inventory__table">
        <caption class="visually-hidden">Each component, its ruling, and its implementation on each platform</caption>
        <thead>
          <tr>
            <th scope="col">Component</th>
            <th scope="col">Noun</th>
            <th scope="col">Ruling</th>
            {platforms.map((p) => (
              <th key={p} scope="col">
                {p}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {components.map((c) => (
            <tr key={c.id}>
              <th scope="row">
                <a href={hrefFor({ name: "components", component: c.id })}>
                  <code>{c.id}</code>
                </a>
              </th>
              <td>{c.noun || <span class="inventory__sub">none</span>}</td>
              <td>
                <RulingText c={c} />
              </td>
              {coverage(c, platforms).map((cv) => (
                <CoverageCell key={cv.platform} c={cv} />
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Detail({ c, platforms }: { c: Component; platforms: string[] }) {
  const consumers = Object.entries(c.consumers);
  return (
    <>
      <div class="inventory__actions">
        <a class="button button--small button--primary" href={hrefFor({ name: "componentEdit", component: c.id })}>
          Edit<span class="visually-hidden"> {c.id}</span>
        </a>
        <a class="button button--small" href={hrefFor({ name: "components" })}>
          All components
        </a>
      </div>
      <dl class="inventory__facts">
        <dt>Noun</dt>
        <dd>{c.noun || "none"}</dd>
        {c.description ? (
          <>
            <dt>Description</dt>
            <dd>{c.description}</dd>
          </>
        ) : null}
        <dt>{c.rulings.length > 1 ? "Rulings" : "Ruling"}</dt>
        <dd>
          <RulingText c={c} />
        </dd>
        <dt>Who may read its tokens</dt>
        <dd>{c.shared ? "Any file in the project (shared)" : "Only the files that own it"}</dd>
        {c.hostedBy ? (
          <>
            <dt>Hosted by</dt>
            <dd>
              <a href={hrefFor({ name: "components", component: c.hostedBy })}>{c.hostedBy}</a>
            </dd>
          </>
        ) : null}
        <dt>Components it hosts</dt>
        <dd>
          {c.hosts.length === 0
            ? "None: no component names it as its host"
            : c.hosts.map((h, i) => (
                <span key={h}>
                  {i > 0 ? ", " : null}
                  <a href={hrefFor({ name: "components", component: h })}>{h}</a>
                </span>
              ))}
        </dd>
      </dl>

      <section aria-labelledby="owned-title">
        <h2 id="owned-title">Owned tokens</h2>
        {c.tokens.length === 0 ? (
          <p class="view__note">It owns no tokens.</p>
        ) : (
          <ul class="inventory__list">
            {c.tokens.map((t) => (
              <li key={t.name}>
                <a href={hrefFor({ name: "tokens", token: t.name })}>
                  <code>{t.name}</code>
                </a>{" "}
                <span class="inventory__sub">{t.tier || "untiered"}</span>
              </li>
            ))}
          </ul>
        )}
      </section>

      {c.variants.length > 0 ? (
        <section aria-labelledby="variants-title">
          <h2 id="variants-title">Variants</h2>
          <ul class="inventory__list">
            {c.variants.map((v) => (
              <li key={v.id}>
                <code>{v.id}</code>
                {v.description ? <> {v.description}</> : null}
                {v.tokens.length > 0 ? (
                  <span class="inventory__sub">
                    {" "}
                    reads{" "}
                    {v.tokens.map((t, i) => (
                      <span key={t}>
                        {i > 0 ? ", " : null}
                        <a href={hrefFor({ name: "tokens", token: t })}>
                          <code>{t}</code>
                        </a>
                      </span>
                    ))}
                  </span>
                ) : null}
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      <section aria-labelledby="owners-title">
        <h2 id="owners-title">Owners</h2>
        {c.owners.length === 0 ? (
          <p class="view__note">None: it is shared.</p>
        ) : (
          <ul class="inventory__list">
            {c.owners.map((o) => (
              <li key={o}>
                <code>{o}</code>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section aria-labelledby="coverage-title">
        <h2 id="coverage-title">Implementations</h2>
        <div class="inventory__scroll">
          <table class="inventory__table">
            <caption class="visually-hidden">The implementation of {c.id} on each platform</caption>
            <thead>
              <tr>
                <th scope="col">Platform</th>
                <th scope="col">Implementation</th>
              </tr>
            </thead>
            <tbody>
              {coverage(c, platforms).map((cv) => (
                <tr key={cv.platform}>
                  <th scope="row">{cv.platform}</th>
                  <CoverageCell c={cv} />
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section aria-labelledby="consumers-title">
        <h2 id="consumers-title">Consumers</h2>
        {consumers.length === 0 ? (
          <p class="view__note">No consumer file reads its tokens.</p>
        ) : (
          consumers.map(([platform, list]) => (
            <section key={platform} aria-labelledby={`consumers-${platform}`} class="inventory__platform">
              <h3 id={`consumers-${platform}`}>
                {platform}{" "}
                <span class="inventory__sub">
                  {list.length} {list.length === 1 ? "file" : "files"}
                </span>
              </h3>
              <ul class="inventory__list">
                {list.map((f) => (
                  <li key={f.file}>
                    <code>{f.file}</code>{" "}
                    <span class="inventory__sub">
                      {f.references} {f.references === 1 ? "read" : "reads"}
                    </span>
                  </li>
                ))}
              </ul>
            </section>
          ))
        )}
      </section>
    </>
  );
}

export function Components({ route }: { route: Route }) {
  const { value, error } = useInventory();
  const id = route.name === "components" ? route.component : undefined;
  const c = id === undefined ? undefined : value?.components.find((x) => x.id === id);
  return (
    <main id="main" class="view inventory" aria-labelledby="components-title">
      <h1 id="components-title">{id === undefined ? "Components" : `Component ${id}`}</h1>
      {value ? <SectionNav label="Components" back={id === undefined ? undefined : { text: "All components", href: hrefFor({ name: "components" }) }} empty="No components yet."
        items={[...value.components].sort((a, b) => a.id.localeCompare(b.id)).map((x) => ({
          key: x.id, label: x.id, ...(x.noun ? { sub: x.noun } : {}), current: x.id === id, unsaved: isUnsaved(`component ${x.id}`),
          href: hrefFor({ name: "components", component: x.id }),
        }))} /> : null}
      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : !value ? (
        <p class="view__note">Reading…</p>
      ) : id === undefined ? (
        <Inventory components={value.components} platforms={value.platforms} />
      ) : c ? (
        <Detail c={c} platforms={value.platforms} />
      ) : (
        <p class="alert" role="alert">
          There is no component {id}. <a href={hrefFor({ name: "components" })}>See every component</a>.
        </p>
      )}
    </main>
  );
}
