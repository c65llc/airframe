// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The Gantry rulings a component answers to: what each rules on, its
// reference as a way to it in Gantry, and its status. One the ledger does
// not hold is marked where it stands, with the closest name there is.

import type { Ruling } from "@c65llc/airframe-core";

import { demoName } from "../demo.ts";
import { inDesktop } from "../host/desktop-messages.ts";
import { hasSuiteRecord, jumpToSuiteRecord } from "../shell-adapter.ts";
import { app } from "../store.ts";
import { ExternalLink } from "./ExternalLink.tsx";
import "./ruling-refs.css";

const PREFIX = "@ruling:";

/** Statuses of a reference no record answers: there is nothing in Gantry to open. */
const WITHOUT_RECORD = ["missing", "malformed", "unreadable"];

/** hrefInGantry is ruling id's page in Gantry on the web, in the demo open here if one is. */
function hrefInGantry(id: string): string {
  const demo = demoName(location.search);
  return `https://gantry.uijig.com/app/${demo ? `?demo=${encodeURIComponent(demo)}` : ""}#/ruling/${encodeURIComponent(id)}`;
}

function Reference({ ruling }: { ruling: Ruling }) {
  const id = ruling.ref.startsWith(PREFIX) ? ruling.ref.slice(PREFIX.length) : "";
  const text = <code>{ruling.ref}</code>;
  if (id !== "" && hasSuiteRecord("gantry", "ruling", id)) {
    return (
      <button type="button" class="button" aria-label={`Open ruling ${id} in Gantry`} onClick={() => {
        jumpToSuiteRecord("gantry", "ruling", id);
      }}>{text}</button>
    );
  }
  // The desktop window and an editor's panel have no Gantry on the web beside them that holds this project.
  if (id === "" || WITHOUT_RECORD.includes(ruling.status) || inDesktop() || app.host.value?.kind === "vscode") return text;
  return (
    <ExternalLink href={hrefInGantry(id)} newTab>
      {text}<span class="visually-hidden"> (open in Gantry, in a new tab)</span>
    </ExternalLink>
  );
}

export function RulingRefs({ rulings, status }: { rulings: Ruling[]; status: string }) {
  if (rulings.length === 0) {
    return (
      <>
        <span class="inventory__sub">no ref</span> <span class="inventory__status">{status}</span>
      </>
    );
  }
  return (
    <>
      {rulings.map((ruling, i) => (
        <span key={ruling.ref}>
          {i > 0 ? ", " : null}
          {ruling.noun ? `${ruling.noun} ` : null}
          <Reference ruling={ruling} />{" "}
          <span class={ruling.status === "missing" ? "inventory__status ruling-ref--missing" : "inventory__status"}>
            {ruling.status === "missing" ? "not found in Gantry" : ruling.status}
          </span>
          {ruling.supersededBy ? <span class="inventory__sub"> superseded by {ruling.supersededBy}</span> : null}
          {ruling.nearest ? <span class="inventory__sub"> nearest name: <code>{ruling.nearest}</code></span> : null}
        </span>
      ))}
    </>
  );
}
