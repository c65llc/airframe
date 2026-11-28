// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Edit one component (#/components/<id>/edit): every field of its
// <content>/components/<id>.yaml, through the core's componentSet. The
// form starts from the component as components reports it.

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
  const c = value?.components.find((x) => x.id === id);
  const source = Object.keys(files).find((p) => p.endsWith(`/components/${id}.yaml`)) ?? null;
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
        <EditPage
          key={c.id}
          what={`component ${c.id}`}
          fields={componentFields(c, value.platforms)}
          source={source}
          run={(f, set) => getCore().componentSet(f, { id: c.id, set })}
        />
      )}
    </main>
  );
}
