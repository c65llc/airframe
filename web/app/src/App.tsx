// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The shell, ported from Starboard's: header, the current route's view,
// footer and toasts. Without an open project every route shows Open.

import type { ComponentType } from "preact";

import { OpenHeader, ProjectHeader } from "./components/AppHeader.tsx";
import { Toasts } from "./components/Toasts.tsx";
import { ViewBoundary } from "./components/ViewBoundary.tsx";
import { hrefFor, route } from "./router.ts";
import type { Route, RouteName } from "./router.ts";
import { app } from "./store.ts";
import { LintPanel } from "./views/LintPanel.tsx";
import { NotFound } from "./views/NotFound.tsx";
import { ComponentEdit } from "./views/ComponentEdit.tsx";
import { Components } from "./views/Components.tsx";
import { Contrast } from "./views/Contrast.tsx";
import { Diff } from "./views/Diff.tsx";
import { Open } from "./views/Open.tsx";
import { Specimen } from "./views/Specimen.tsx";
import { TokenEdit } from "./views/TokenEdit.tsx";
import { Tokens } from "./views/Tokens.tsx";
import { Usages } from "./views/Usages.tsx";

/** The view for each route inside a project. */
const views: Record<Exclude<RouteName, "open">, ComponentType<{ route: Route }>> = {
  tokens: Tokens,
  tokenEdit: TokenEdit,
  contrast: Contrast,
  components: Components,
  componentEdit: ComponentEdit,
  usages: Usages,
  diff: Diff,
  specimen: Specimen,
  lint: LintPanel,
  notFound: NotFound,
};

function Footer() {
  return (
    <footer class="app-footer">
      {/* The guide on GitHub until airframe.c65llc.com is hosted (c65llc/airframe#33). */}
      <a href="https://github.com/c65llc/airframe/blob/main/docs/guides/app.md">Docs</a>
      <a href="https://github.com/c65llc/airframe">Source (AGPL-3.0)</a>
      <span>No account, no server, no telemetry.</span>
    </footer>
  );
}

export function App() {
  const r = route.value;
  const inProject = app.host.value !== null && r.name !== "open";
  const View = inProject ? views[r.name as Exclude<RouteName, "open">] : undefined;
  return (
    <>
      <a class="skip-link" href="#main">
        Skip to content
      </a>
      {View ? <ProjectHeader /> : <OpenHeader />}
      {View ? (
        <ViewBoundary key={r.name === "tokens" ? "tokens" : hrefFor(r)} name={r.name}>
          <View route={r} />
        </ViewBoundary>
      ) : (
        <Open />
      )}
      <Footer />
      <Toasts />
    </>
  );
}
