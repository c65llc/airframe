// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The embed build's entry (vite.config.embed.ts): tokens, components, Contrast
// and their edit views in a VS Code webview. The header keeps the project's
// name and the views' tabs; there is no Open screen, footer, lint pill,
// version or download, as the editor already has the project and its files.
// The panel's page says which project and view in a JSON script tag before
// this loads. The project is read and written through the extension
// (host/vscode.ts), and the extension says when it changed.

import { signal } from "@preact/signals";
import { render } from "preact";
import type { ComponentType } from "preact";
import { useEffect } from "preact/hooks";

import "./generated/chrome.css";
import "./app.css";
import { Toasts } from "./components/Toasts.tsx";
import { ViewBoundary } from "./components/ViewBoundary.tsx";
import { getChannel } from "./embed/channel.ts";
import { startTestHook } from "./embed/test-hook.ts";
import { VscodeHost } from "./host/vscode.ts";
import { checkEmbedConfig } from "./host/vscode-messages.ts";
import type { EmbedConfig } from "./host/vscode-messages.ts";
import { availableRoutes, hrefFor, parseRoute, route, routeAvailable, startRouter } from "./router.ts";
import type { Route, RouteName } from "./router.ts";
import { checkFailedNotice } from "./state.ts";
import { app } from "./store.ts";
import { Components } from "./views/Components.tsx";
import { ComponentEdit } from "./views/ComponentEdit.tsx";
import { Contrast } from "./views/Contrast.tsx";
import { ContrastEdit } from "./views/ContrastEdit.tsx";
import { NotFound } from "./views/NotFound.tsx";
import { TokenEdit } from "./views/TokenEdit.tsx";
import { Tokens } from "./views/Tokens.tsx";

/** The routes the panel can show, and no others. */
const ROUTES: ReadonlySet<RouteName> = new Set<RouteName>(["tokens", "tokenEdit", "contrast", "contrastEdit", "components", "componentEdit"]);

const views: Partial<Record<RouteName, ComponentType<{ route: Route }>>> = {
  tokens: Tokens,
  tokenEdit: TokenEdit,
  contrast: Contrast,
  contrastEdit: ContrastEdit,
  components: Components,
  componentEdit: ComponentEdit,
};

const tabs: { label: string; to: Route; match: RouteName[] }[] = [
  { label: "Tokens", to: { name: "tokens" }, match: ["tokens", "tokenEdit"] },
  { label: "Components", to: { name: "components" }, match: ["components", "componentEdit"] },
  { label: "Contrast", to: { name: "contrast" }, match: ["contrast", "contrastEdit"] },
];

/** The project's name: the host's at the start, then whatever the extension says. */
const projectName = signal("");
const projectRevision = signal(0);
const projectFailure = signal<string | null>(null);

function openProject(name: string): void {
  const revision = ++projectRevision.value;
  projectName.value = name;
  projectFailure.value = null;
  // A new project owns a fresh form even when its name, route and files match.
  app.host.value = null;
  app.open(new VscodeHost(getChannel(), name)).catch((err: unknown) => {
    if (projectRevision.value !== revision) return;
    projectFailure.value = `Airframe could not read the project: ${err instanceof Error ? err.message : String(err)}. Reopen the token panel to try again.`;
  });
}

/** readConfig is the panel page's JSON script tag, checked, or null when it is not an EmbedConfig. */
export function readConfig(text: string | null | undefined): EmbedConfig | null {
  try {
    return checkEmbedConfig(JSON.parse(text ?? ""));
  } catch {
    return null;
  }
}

/**
 * themeOf is the app's theme for the classes VS Code puts on the webview's
 * body: its high-contrast themes are dark unless they say light.
 */
export function themeOf(classes: DOMTokenList): "light" | "dark" {
  if (classes.contains("vscode-light") || classes.contains("vscode-high-contrast-light")) return "light";
  return "dark";
}

/** followTheme keeps the page's data-theme (which vite.config.embed.ts's stylesheet reads) the editor's. */
function followTheme(): void {
  const set = () => {
    document.documentElement.dataset["theme"] = themeOf(document.body.classList);
  };
  set();
  // The editor changes the class on the same body when the user changes theme.
  new MutationObserver(set).observe(document.body, { attributes: true, attributeFilter: ["class"] });
}

function Header() {
  const current = route.value.name;
  return (
    <header class="app-header">
      <div class="app-header__start">
        <span class="app-header__project">{projectName.value}</span>
        <nav class="segmented segmented--small" aria-label="Project">
          {tabs.map((t) => (
            <a key={t.label} href={hrefFor(t.to)} aria-current={t.match.includes(current) ? "page" : undefined}>
              {t.label}
            </a>
          ))}
        </nav>
      </div>
    </header>
  );
}

function Embed() {
  const r = route.value;
  const View = app.host.value ? (routeAvailable(r.name) ? views[r.name] : NotFound) : undefined;
  return (
    <>
      <Header />
      {View ? (
        <ViewBoundary key={`${projectRevision.value}:${r.name === "tokens" ? "tokens" : hrefFor(r)}`} name={r.name}>
          <View route={r} />
        </ViewBoundary>
      ) : (
        <main id="main" tabIndex={-1} class="view">
          <p>{projectFailure.value ?? "Reading the project…"}</p>
        </main>
      )}
      <Toasts />
    </>
  );
}

function Root({ config, ready }: { config: EmbedConfig; ready: () => void }) {
  useEffect(() => {
    openProject(config.project);
    // The message listeners are in place and the view is mounted: the extension may send.
    ready();
  }, []);
  return <Embed />;
}

function start(): void {
  const root = document.getElementById("app");
  const config = readConfig(document.getElementById("airframe-embed")?.textContent);
  if (!root || !config) return;
  const channel = getChannel();
  projectName.value = config.project;
  availableRoutes.value = ROUTES;
  // The view the panel opens; a route the panel cannot show opens the tokens.
  const wanted = parseRoute(`#/${config.route}`);
  location.hash = hrefFor(ROUTES.has(wanted.name) ? wanted : { name: "tokens" });
  startRouter();
  followTheme();
  // Under the integration tests alone: the page reports what it shows and
  // lets the extension drive the edit form (embed/test-hook.ts).
  if (config.test === true) startTestHook(channel, projectName, projectRevision);
  channel.on("reload", () => {
    const revision = projectRevision.value;
    app.reload().catch((err: unknown) => {
      if (projectRevision.value === revision) app.notice.value = checkFailedNotice(err);
    });
  });
  channel.on("project", (msg) => {
    if (msg.type !== "project") return;
    openProject(msg.name);
  });
  render(<Root config={config} ready={() => channel.post({ type: "ready" })} />, root);
}

start();
