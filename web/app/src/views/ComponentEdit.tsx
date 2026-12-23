// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Edit one component (#/components/<id>/edit): every field of its
// <content>/components/<id>.yaml, through the core's componentSet. The
// form starts from the component as components reports it.

import { useState } from "preact/hooks";
import { SectionNav } from "../components/SectionNav.tsx";
import { ValueCell } from "../components/ValueCell.tsx";
import { TokenProperties } from "../edit/TokenProperties.tsx";

import { getCore } from "../core.ts";
import { EditPage } from "../edit/EditPage.tsx";
import { componentFields } from "../edit/form.ts";
import { draftField, draftOf, editDraftKey, isUnsaved } from "../drafts.ts";
import { hrefFor } from "../router.ts";
import type { Route } from "../router.ts";
import { app, desktop } from "../store.ts";
import { useCoreCall } from "../use-core.ts";

export function ComponentEdit({ route }: { route: Route }) {
  const files = app.files.value;
  const studio = desktop || app.host.value?.kind === "desktop";
  const id = route.name === "componentEdit" ? route.component : "";
  const { value, error } = useCoreCall(() => getCore().components(files), [files]);
  const [property, setProperty] = useState("");
  const [tab, setTab] = useState<"properties" | "inventory" | "runtime">("properties");
  const properties = useCoreCall(() => getCore().values(files, { contexts: [{}] }), [files]);
  const c = value?.components.find((x) => x.id === id);
  // Its tokens as the draft has them: the list here is where one is added or taken away.
  const saved = c?.tokens.map((t) => t.name).join(", ") ?? "";
  const text = draftOf<Record<string, string>>(editDraftKey(`component ${id}`))?.["tokens"] ?? saved;
  const owned = text.split(",").map((name) => name.trim()).filter((name) => name !== "");
  const own = (names: readonly string[]) => draftField(`component ${id}`, "tokens", names.join(", "), saved);
  const others = (properties.value?.tokens ?? []).map((t) => t.name).filter((name) => !owned.includes(name)).sort();
  const token = properties.value?.tokens.find((candidate) => candidate.name === property && owned.includes(candidate.name));
  const source = c?.inherited ? null : c?.file ?? Object.keys(files).find((p) => p.endsWith(`/components/${id}.yaml`)) ?? null;
  return (
    <main id="main" class="view edit" aria-labelledby="edit-title">
      <h1 id="edit-title">
        Edit component <code>{id}</code>
      </h1>
      <p class="view__note">
        <a href={hrefFor({ name: "components", component: id })}>Back to the component</a>
      </p>
      {value ? <SectionNav label="Components" back={{ text: "All components", href: hrefFor({ name: "components" }) }}
        items={[...value.components].sort((a, b) => a.id.localeCompare(b.id)).map((x) => ({
          key: x.id, label: x.id, current: x.id === id, unsaved: isUnsaved(`component ${x.id}`), href: hrefFor({ name: "componentEdit", component: x.id }),
        }))} /> : null}
      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : !value ? (
        <p class="view__note">Reading…</p>
      ) : !c ? (
        <p class="alert" role="alert">
          There is no component {id} in this project.
        </p>
      ) : (
        <>
        {studio && <div class="component-edit__tabs" role="group" aria-label="Component editor sections">
          <button type="button" class="button" aria-pressed={tab === "properties"} onClick={() => setTab("properties")}>Properties</button>
          <button type="button" class="button" aria-pressed={tab === "inventory"} onClick={() => setTab("inventory")}>Inventory &amp; Ownership</button>
          <button type="button" class="button" aria-pressed={tab === "runtime"} onClick={() => setTab("runtime")}>Runtime Contract</button>
        </div>}
        <section aria-label="Component token properties" hidden={studio && tab !== "properties"}>
          <h2>Its tokens</h2>
          <p class="view__note">The tokens this component owns. Choose one to change its value{studio ? "" : ", or add and remove them; Save below writes the list"}.</p>
          {properties.error ? <p role="alert">{properties.error}</p> : null}
          <ul class="component-edit__owned" aria-label="Owned tokens">
            {owned.map((name) => {
              const value = properties.value?.tokens.find((candidate) => candidate.name === name)?.values[0];
              return <li key={name}>
                <button type="button" class="link-button" aria-pressed={name === property} onClick={() => setProperty(name === property ? "" : name)}>{name}</button>
                {value ? <ValueCell value={value} /> : null}
                {studio ? null : <button type="button" class="button button--small" aria-label={`Remove ${name}`} onClick={() => {
                  own(owned.filter((other) => other !== name));
                  document.getElementById("add-owned-token")?.focus();
                }}>Remove</button>}
              </li>;
            })}
          </ul>
          {studio ? null : <label class="field" for="add-owned-token"><span>Add a token</span>
            <select id="add-owned-token" value="" onChange={(event) => {
              const name = event.currentTarget.value;
              event.currentTarget.value = "";
              if (name !== "") own([...owned, name]);
            }}>
              <option value="">Choose one to add</option>
              {others.map((name) => <option key={name} value={name}>{name}</option>)}
            </select>
          </label>}
          {token ? <h3 class="component-edit__token">Edit <code>{token.name}</code></h3> : null}
          {token && properties.value ? <TokenProperties key={token.name} token={token} axes={properties.value.axes} tokens={properties.value.tokens} studio={studio} /> : null}
        </section>
        <div hidden={studio && tab === "properties"}>
        <h2>{studio && tab === "runtime" ? "Runtime contract" : "About the component"}</h2>
        {studio && tab === "inventory" && <div class="component-edit__metadata">
          {c.rulings.map((ruling) => <span key={ruling.ref} class="component-edit__badge">{ruling.ref} · {ruling.status}</span>)}
          {c.owners.map((owner) => <code key={owner} class="component-edit__badge">{owner}</code>)}
          {Object.entries(c.implementations).filter(([, implementation]) => /^n\/a:.*(native|system)/i.test(implementation))
            .map(([platform, implementation]) => <span key={platform} class="component-edit__badge" title={implementation}>{platform} · Native System Adaptation</span>)}
        </div>}
        {c.contractInheritedFrom ? <p class="view__note">{c.contractIsOverride
          ? `Runtime contract overrides ${c.contractInheritedFrom}. Reset restores shared properties, states and events.`
          : `Runtime contract inherited from ${c.contractInheritedFrom}. Changes create a local override.`}</p> : null}
        {c.variantsInheritedFrom ? <p class="view__note">{c.variantsIsOverride
          ? `Variants override ${c.variantsInheritedFrom}. Reset restores the shared list.`
          : `Variants inherited from ${c.variantsInheritedFrom}. Changes replace the shared list.`}</p> : null}
        <EditPage
          key={c.id}
          what={`component ${c.id}`}
          fields={componentFields(c, value.platforms, properties.value?.tokens.map((t) => t.name), value.components.map((other) => other.id))}
          source={source}
          studio={studio}
          visibleFields={studio ? componentFields(c, value.platforms).filter((field) => {
            const runtime = field.key.startsWith("contract.") || field.key === "_resetContract";
            return tab === "runtime" ? runtime : !runtime;
          }).map((field) => field.key) : componentFields(c, value.platforms).map((field) => field.key).filter((key) => key !== "tokens")}
          run={(f, set) => {
            const reset = set["_resetContract"] === true;
            const resetVariants = set["_resetVariants"] === true;
            const changes = Object.fromEntries(Object.entries(set).filter(([key]) => key !== "_resetContract" && key !== "_resetVariants" && (!reset || !key.startsWith("contract.")) && (!resetVariants || key !== "variants")));
            if (reset) changes["contract"] = null;
            if (resetVariants) changes["variants"] = null;
            return getCore().componentSet(f, { id: c.id, set: changes, ...(c.inherited ? { create: true } : {}) });
          }}
        />
        </div>
        </>
      )}
    </main>
  );
}
