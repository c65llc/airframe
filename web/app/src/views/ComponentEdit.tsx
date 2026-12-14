// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Edit one component (#/components/<id>/edit): every field of its
// <content>/components/<id>.yaml, through the core's componentSet. The
// form starts from the component as components reports it.

import { useState } from "preact/hooks";
import { TokenProperties } from "../edit/TokenProperties.tsx";

import { getCore } from "../core.ts";
import { EditPage } from "../edit/EditPage.tsx";
import { componentFields } from "../edit/form.ts";
import { hrefFor } from "../router.ts";
import type { Route } from "../router.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";

export function ComponentEdit({ route }: { route: Route }) {
  const files = app.files.value;
  const id = route.name === "componentEdit" ? route.component : "";
  const { value, error } = useCoreCall(() => getCore().components(files), [files]);
  const [property, setProperty] = useState("");
  const properties = useCoreCall(() => getCore().values(files, { contexts: [{}] }), [files]);
  const c = value?.components.find((x) => x.id === id);
  const token = properties.value?.tokens.find((candidate) => candidate.name === property && c?.tokens.some((owned) => owned.name === candidate.name));
  const source = c?.inherited ? null : c?.file ?? Object.keys(files).find((p) => p.endsWith(`/components/${id}.yaml`)) ?? null;
  return (
    <main id="main" class="view edit" aria-labelledby="edit-title">
      <h1 id="edit-title">
        Edit component <code>{id}</code>
      </h1>
      <p class="view__note">
        <a href={hrefFor({ name: "components", component: id })}>Back to the component</a>
      </p>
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
        <section aria-label="Component token properties">
          <h2>Component properties</h2>
          <p class="view__note">Edit the typed tokens this component owns, including shared values and platform/environment variations. Runtime properties, state presets and event payloads are declared below; native input and document commands remain in their hosts.</p>
          {properties.error ? <p role="alert">{properties.error}</p> : null}
          <label class="field"><span>Property token</span><select value={property} onChange={(event) => setProperty(event.currentTarget.value)}>
            <option value="">Choose a property</option>
            {c.tokens.map((owned) => <option key={owned.name} value={owned.name}>{owned.name}</option>)}
          </select></label>
          {token && properties.value ? <TokenProperties key={token.name} token={token} axes={properties.value.axes} /> : null}
        </section>
        <h2>Component inventory</h2>
        {c.contractInheritedFrom ? <p class="view__note">{c.contractIsOverride
          ? `Runtime contract overrides ${c.contractInheritedFrom}. Reset restores shared properties, states and events.`
          : `Runtime contract inherited from ${c.contractInheritedFrom}. Changes create a local override.`}</p> : null}
        {c.variantsInheritedFrom ? <p class="view__note">{c.variantsIsOverride
          ? `Variants override ${c.variantsInheritedFrom}. Reset restores the shared list.`
          : `Variants inherited from ${c.variantsInheritedFrom}. Changes replace the shared list.`}</p> : null}
        <EditPage
          key={c.id}
          what={`component ${c.id}`}
          fields={componentFields(c, value.platforms)}
          source={source}
          run={(f, set) => {
            const reset = set["_resetContract"] === true;
            const resetVariants = set["_resetVariants"] === true;
            const changes = Object.fromEntries(Object.entries(set).filter(([key]) => key !== "_resetContract" && key !== "_resetVariants" && (!reset || !key.startsWith("contract.")) && (!resetVariants || key !== "variants")));
            if (reset) changes["contract"] = null;
            if (resetVariants) changes["variants"] = null;
            return getCore().componentSet(f, { id: c.id, set: changes, ...(c.inherited ? { create: true } : {}) });
          }}
        />
        </>
      )}
    </main>
  );
}
