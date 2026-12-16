// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useState } from "preact/hooks";
import type { ShownToken } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import type { DesktopHost } from "../host/desktop.ts";
import { hrefFor } from "../router.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";

/** Inspect the token at an existing Git ref using the desktop host's confined read path. */
export function TokenHistory({ token }: { token: string }) {
  const host = app.host.value;
  const git = host?.kind === "desktop" ? host as DesktopHost : null;
  const [ref, setRef] = useState("");
  const refs = useCoreCall(() => git ? git.gitRefs() : Promise.resolve(null), [git]);
  const snapshot = useCoreCall(async () => {
    if (!git || !ref) return null;
    const files = await git.readRef(ref);
    if (!("airframe.yaml" in files)) throw new Error("Airframe was not configured at this revision");
    return { ref, shown: await getCore().show(files, token) as ShownToken };
  }, [git, ref, token]);

  if (!git) return <p>This example has no Git revisions. Open a local repository to inspect its token history.</p>;
  if (refs.error) return <p role="alert">Could not load Git revisions. {refs.error}. Open a local Git repository and try again.</p>;
  if (!refs.value) return <p role="status">Reading Git revisions…</p>;
  const options = [...refs.value.branches, ...refs.value.tags];
  if (!options.length) return <p>This repository has no branches or tags to inspect. Commit the project first.</p>;

  return <section aria-label="Token revision history">
    <label class="field"><span>Git revision</span>
      <select value={ref} onChange={(event) => setRef(event.currentTarget.value)}>
        <option value="">Choose a branch or tag</option>
        {options.map((item) => <option key={item.name} value={item.name}>{item.short}</option>)}
      </select>
    </label>
    {ref && (snapshot.error ? <p role="alert">{snapshot.error}. Choose another revision or open the project diff.</p>
      : snapshot.value?.ref === ref ? <dl>
        {snapshot.value.shown.values.map((value) => <div key={value.key}>
          <dt>{value.key}</dt><dd><code>{value.resolved ?? value.value}</code></dd>
        </div>)}
      </dl> : <p role="status">Reading token at this revision…</p>)}
    <a href={hrefFor({ name: "diff" })}>Compare Git refs</a>
  </section>;
}
