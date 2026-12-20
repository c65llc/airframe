// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The token editor's sidebar: the other tokens of its tier and group (the
// first segment of its path), so the sidebar keeps its place while one
// token is open, and the next one is a click away.

import type { ValuesToken } from "@c65llc/airframe-core";

import { hrefFor } from "../router.ts";
import { SectionNav } from "./SectionNav.tsx";

/** TokenGroupNav lists token's group, each row linking to its editor (a base token's says it is read-only). */
export function TokenGroupNav({ token, tokens }: { token: ValuesToken; tokens: readonly ValuesToken[] }) {
  const group = token.path[0] ?? token.name;
  const members = tokens.filter((t) => t.tier === token.tier && (t.path[0] ?? t.name) === group);
  return (
    <SectionNav label={`${group} tokens`} back={{ text: "All tokens", href: hrefFor({ name: "tokens" }) }}
      items={members.map((t) => ({
        key: t.name, label: t.name, current: t.name === token.name,
        href: hrefFor({ name: "tokenEdit", token: t.name }),
      }))} />
  );
}
