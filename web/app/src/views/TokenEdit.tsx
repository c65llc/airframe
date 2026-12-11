// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Edit one token (#/tokens/<name>/edit): its value, type, description,
// tier, component, emit, retired, a dimension's xaml, density values and
// mode values, through the core's tokenSet. The form starts from the token as values reports it.
// A base token is read-only: the page says so and offers no form.

import { useState } from "preact/hooks";
import { ModeVariation } from "../edit/ModeVariation.tsx";

import { getCore } from "../core.ts";
import { EditPage } from "../edit/EditPage.tsx";
import { tokenFields } from "../edit/form.ts";
import { hrefFor } from "../router.ts";
import type { Route } from "../router.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";

export function TokenEdit({ route }: { route: Route }) {
  const files = app.files.value;
  const [added, setAdded] = useState<{ name: string; keys: string[] }>({ name: "", keys: [] });
  const name = route.name === "tokenEdit" ? route.token : "";
  // The base context alone: the colour picker starts from a token's base value.
  const { value, error } = useCoreCall(() => getCore().values(files, { contexts: [{}] }), [files]);
  const token = value?.tokens.find((t) => t.name === name || t.path.join(".") === name);
  return (
    <main id="main" class="view edit" aria-labelledby="edit-title">
      <h1 id="edit-title">
        Edit token <code>{name}</code>
      </h1>
      <p class="view__note">
        <a href={hrefFor({ name: "tokens", token: name })}>Back to the token</a>
      </p>
      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : !value ? (
        <p class="view__note">Reading…</p>
      ) : !token ? (
        <p class="alert" role="alert">
          There is no token {name} in this project.
        </p>
      ) : token.layer ? (
        <p class="alert" role="alert">
          {token.name} belongs to the base {token.layer}, which this project extends, so it is read-only here. Change it in the
          base&rsquo;s repository, then move the pin with <code>airframe extends update</code>.
        </p>
      ) : (
        <>
        <ModeVariation axes={value.axes} token={token.name} add={(key) => {
          setAdded((previous) => ({ name: token.name, keys: [...new Set([...(previous.name === token.name ? previous.keys : []), key])] }));
        }} />
        <EditPage
          key={token.name}
          what={`token ${token.name}`}
          fields={tokenFields(token, value.axes, added.name === token.name ? added.keys : [])}
          source={token.file}
          run={(f, set) => getCore().tokenSet(f, { name: token.name, set })}
        />
        </>
      )}
    </main>
  );
}
