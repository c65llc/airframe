// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useState } from "preact/hooks";
import type { ValuesAxis, ValuesToken } from "@c65llc/airframe-core";
import { getCore } from "../core.ts";
import { EditPage } from "./EditPage.tsx";
import { tokenChoices, tokenFields } from "./form.ts";
import { ModeVariation } from "./ModeVariation.tsx";

/** One typed property editor, shared by token and component authoring. */
export function TokenProperties({ token, axes, tokens = [], studio = false }: { token: ValuesToken; axes: ValuesAxis[]; tokens?: readonly ValuesToken[]; studio?: boolean }) {
  const [added, setAdded] = useState<string[]>([]);
  return <>
    <ModeVariation axes={axes} token={token.name} add={(key) => setAdded((previous) => [...new Set([...previous, key])])} />
    <EditPage key={token.name} what={`token ${token.name}`} studio={studio} fields={tokenFields(token, axes, added, tokenChoices(token, tokens))} source={token.file}
      run={(files, set) => getCore().tokenSet(files, { name: token.name, set })} />
  </>;
}
