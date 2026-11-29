// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The app-level error boundary: a view that throws while rendering shows
// what went wrong and the ways on, instead of leaving a blank page. App
// keys it by route, so the next view starts afresh.

import { Component } from "preact";
import type { ComponentChildren } from "preact";

import { hrefFor, routeAvailable } from "../router.ts";

interface Props {
  /** The view's route name, for the message. */
  name: string;
  children?: ComponentChildren;
}

interface State {
  error: Error | null;
}

export class ViewBoundary extends Component<Props, State> {
  override state: State = { error: null };

  static override getDerivedStateFromError(error: unknown): State {
    return { error: error instanceof Error ? error : new Error(String(error)) };
  }

  override componentDidCatch(error: unknown): void {
    console.error(`the ${this.props.name} view stopped`, error);
  }

  override render() {
    const { error } = this.state;
    if (!error) return this.props.children;
    return (
      <main id="main" class="view">
        <h1>Something went wrong</h1>
        <p class="alert" role="alert">
          This view stopped: {error.message || String(error)}
        </p>
        <p class="view__note">
          Your project is still open and nothing was written. {routeAvailable("lint") ? (
            <>
              <a href={hrefFor({ name: "lint" })}>See the lint findings</a>,{" "}
              <a href={hrefFor({ name: "tokens" })}>go to the tokens</a>, or <a href={hrefFor({ name: "open" })}>open another project</a>.
            </>
          ) : (
            <>
              <a href={hrefFor({ name: "tokens" })}>Go to the tokens</a>.
            </>
          )}
        </p>
      </main>
    );
  }
}
