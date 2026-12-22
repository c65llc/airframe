// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token editor's sidebar: the other tokens of its tier and group (the
// first segment of its path), or its whole tier when it is alone there, so the sidebar keeps its place while one
// token is open, and the next one is a click away.

import type { ValuesToken } from "@c65llc/airframe-core";

import { isUnsaved } from "../drafts.ts";
import { hrefFor } from "../router.ts";
import { tierTitle } from "../tokens/browse.ts";
import { SectionNav } from "./SectionNav.tsx";

/** TokenGroupNav lists token's group, each row linking to its editor (a base token's says it is read-only) or to the page to says. */
export function TokenGroupNav({ token, tokens, to = "tokenEdit" }: { token: ValuesToken; tokens: readonly ValuesToken[]; to?: "tokenEdit" | "usages" }) {
  const group = token.path[0] ?? token.name;
  const inTier = tokens.filter((t) => t.tier === token.tier);
  const inGroup = inTier.filter((t) => (t.path[0] ?? t.name) === group);
  // A token alone in its group has its whole tier for neighbours: a list of one leads nowhere.
  const members = inGroup.length > 1 ? inGroup : inTier;
  return (
    <SectionNav label={inGroup.length > 1 ? `${group} tokens` : `${tierTitle(token.tier)} tokens`} back={{ text: "All tokens", href: hrefFor({ name: "tokens" }) }}
      items={members.map((t) => ({
        key: t.name, label: t.name, current: t.name === token.name, unsaved: isUnsaved(`token ${t.name}`),
        href: hrefFor({ name: to, token: t.name }),
      }))} />
  );
}
