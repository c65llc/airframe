// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The page: the window's chrome (AppShell) around the current route's view,
// and the toasts, ported from Starboard's. Without an open project every
// route shows the start screen (Open).

import type { ComponentType } from "preact";
import { useEffect } from "preact/hooks";

import { AppShell } from "./components/AppShell.tsx";
import { CliRun } from "./components/CliRun.tsx";
import { NewProject, NewProjectStartAction } from "./components/NewProject.tsx";
import { DeclareWidget } from "./components/DeclareWidget.tsx";
import { ExtractPatterns } from "./components/ExtractPatterns.tsx";
import { RetireTreatment } from "./components/RetireTreatment.tsx";
import { ImportCSS } from "./components/ImportCSS.tsx";
import { Toasts } from "./components/Toasts.tsx";
import { ViewBoundary } from "./components/ViewBoundary.tsx";
import { hrefFor, route, routeAvailable } from "./router.ts";
import type { Route, RouteName } from "./router.ts";
import { app } from "./store.ts";
import { hasDrafts } from "./drafts.ts";
import { listenUndo } from "./undo.ts";
import { LintPanel } from "./views/LintPanel.tsx";
import { NotFound } from "./views/NotFound.tsx";
import { ComponentEdit } from "./views/ComponentEdit.tsx";
import { Components } from "./views/Components.tsx";
import { Contrast } from "./views/Contrast.tsx";
import { ContrastEdit } from "./views/ContrastEdit.tsx";
import { Diff } from "./views/Diff.tsx";
import { Open } from "./views/Open.tsx";
import { Specimen } from "./views/Specimen.tsx";
import { TokenEdit } from "./views/TokenEdit.tsx";
import { Modes } from "./views/Modes.tsx";
import { Tokens } from "./views/Tokens.tsx";
import { Usages } from "./views/Usages.tsx";

/** The view for each route inside a project. */
const views: Record<Exclude<RouteName, "open">, ComponentType<{ route: Route }>> = {
  tokens: Tokens,
  tokenEdit: TokenEdit,
  modes: Modes,
  contrast: Contrast,
  contrastEdit: ContrastEdit,
  components: Components,
  componentEdit: ComponentEdit,
  usages: Usages,
  diff: Diff,
  specimen: Specimen,
  lint: LintPanel,
  notFound: NotFound,
};

export function App() {
  const r = route.value;
  const inProject = app.host.value !== null && r.name !== "open";
  useEffect(() => inProject ? listenUndo(document) : undefined, [inProject]);
  // Leaving the page would lose what is typed and not saved: the browser asks first.
  const unsaved = hasDrafts();
  useEffect(() => {
    if (!unsaved) return;
    const ask = (event: BeforeUnloadEvent) => event.preventDefault();
    window.addEventListener("beforeunload", ask);
    return () => window.removeEventListener("beforeunload", ask);
  }, [unsaved]);
  // A route this build cannot show is as unknown as a mistyped one.
  const View = inProject ? (routeAvailable(r.name) ? views[r.name as Exclude<RouteName, "open">] : NotFound) : undefined;
  return (
    <>
      <AppShell inProject={inProject}>
        {View ? (
          <ViewBoundary key={r.name === "tokens" ? "tokens" : hrefFor(r)} name={r.name}>
            <View route={r} />
          </ViewBoundary>
        ) : (
          <Open />
        )}
      </AppShell>
      {inProject ? null : <NewProjectStartAction />}
      <NewProject />
      {app.host.value !== null ? <DeclareWidget /> : null}
      {app.host.value !== null ? <ExtractPatterns /> : null}
      {app.host.value?.kind === "desktop" ? <CliRun /> : null}
      {app.host.value !== null ? <RetireTreatment /> : null}
      {app.host.value !== null ? <ImportCSS /> : null}
      <Toasts />
    </>
  );
}
