// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useState } from "preact/hooks";
import type { Files, ValuesAxis, ValuesToken } from "@c65llc/airframe-core";
import { getCore } from "../core.ts";
import { draftOf, editDraftKey, keepDraft } from "../drafts.ts";
import { app } from "../store.ts";
import { useCoreCall } from "../use-core.ts";
import { EditPage } from "./EditPage.tsx";
import type { HeadingLevel } from "./EditPage.tsx";
import { fieldContext, tokenChoices, tokenFields } from "./form.ts";
import { ModeVariation } from "./ModeVariation.tsx";
import { TokenContrast } from "./TokenContrast.tsx";
import "../views/inventory.css";

/** One typed property editor, shared by token and component authoring. */
export function TokenProperties({ token, axes, tokens = [], studio = false, headings = "h3" }: { token: ValuesToken; axes: ValuesAxis[]; tokens?: readonly ValuesToken[]; studio?: boolean; /** The level under the page's own heading. */ headings?: HeadingLevel }) {
  const [added, setAdded] = useState<string[]>([]);
  const [{ proposed, isRefused }, setProposed] = useState<{ proposed: Files | null; isRefused: boolean }>({ proposed: null, isRefused: false });
  const [contrast, setContrast] = useState<string | null>(null);
  const files = app.files.value;
  const what = `token ${token.name}`;
  const texts = draftOf<Record<string, string>>(editDraftKey(what)) ?? {};
  // A variation typed into before the page was left is still there on return.
  const modes = [...new Set([...added, ...Object.keys(texts).filter((key) => key.startsWith("modes.")).map((key) => key.slice("modes.".length))])];

  // What each token resolves to where each value field applies, so an alias shows the colour it gives there.
  const choices = tokenChoices(token, tokens);
  const keys = tokenFields(token, axes, modes, choices).filter((field) => field.valueType !== undefined).map((field) => field.key);
  const { value } = useCoreCall(() => getCore().values(files, { contexts: keys.map(fieldContext) }), [files, keys.join("\n")]);
  const at = (list: readonly ValuesToken[] | undefined, path: string) => list?.find((candidate) => candidate.path.join(".") === path);
  const css = (path: string, key: string): string | undefined => (at(value?.tokens, path)?.values[keys.indexOf(key)] ?? at(tokens, path)?.values[0])?.value;
  const isSpring = (path: string, key: string): boolean => at(value?.tokens, path)?.springs?.[keys.indexOf(key)] === true;
  return <EditPage key={token.name} what={what} studio={studio} headings={headings} fields={tokenFields(token, axes, modes, choices, css, isSpring)} source={token.file}
      onProposed={(next, refused) => setProposed({ proposed: next, isRefused: refused })}
      pickerNote={contrast === null ? null : <span class="picker__contrast">Contrast: {contrast}</span>}
      below={{
        ...(axes.length > 0 ? { modes: <ModeVariation axes={axes} token={token.name} proposed={proposed} add={(key) => setAdded((previous) => [...new Set([...previous, key])])} /> } : {}),
        ...(token.type === "color" ? { value: <TokenContrast headings={headings} token={token.name} tier={token.tier} proposed={proposed} isInvalid={isRefused} onMeasured={setContrast} use={(modeKey, text) =>
          keepDraft(editDraftKey(what), { ...texts, [modeKey === "" ? "$value" : `modes.${modeKey}`]: text })} /> } : {}),
      }}
      run={(at, set) => getCore().tokenSet(at, { name: token.name, set })} />;
}
