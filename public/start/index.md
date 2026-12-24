---
title: "Start"
description: "Install Airframe, start a project, check it and build it, and run it in CI with the GitHub Action."
---

# Start

Airframe turns a design system into a tool: design tokens as typed source files (DTCG JSON) with tiers, ownership and mode axes, a linter that enforces them, and generated outputs for each platform.

## Install

Download the archive for your platform from the repository's Releases page and put `airframe` on your `PATH`, or build it with Go:

```sh
go install github.com/c65llc/airframe/cmd/airframe@latest
```

`go install` checks every module it downloads against Go's checksum database. For a few hours after a release, that database may not have the new version yet: `go install …@<version>` then fails with `verifying module: … 404 Not Found` before Airframe runs. Don't work around this by turning checksum checks off (`GOSUMDB=off`, or a `GONOSUMDB` or `GOPRIVATE` that matches Airframe). Build the same commit from source instead. The repository's `go.sum` still checks every dependency:

```sh
git clone https://github.com/c65llc/airframe.git
cd airframe
git checkout --detach <full commit SHA>
git rev-parse HEAD                    # must print the SHA you pinned
go build -mod=readonly -o <destination>/airframe ./cmd/airframe
```

Pin the full 40-character SHA, not a tag or a short SHA. A tag can be moved, and a short SHA can match more than one commit.

## Quick start

```sh
airframe init      # write a starter project (airframe.yaml + design-system/) and build it; --profile base for a project apps extend
airframe lint      # check it; exit 1 on findings
airframe build     # regenerate the CSS and JSON outputs
airframe fmt       # rewrite the sources in canonical form
airframe import css theme.css   # adopt an existing stylesheet's custom properties as tokens
```

`airframe help` lists every command. Exit status is 0 when clean, 1 on findings or drift, 2 on a usage or I/O error.

### Mode axes and the base value

Every axis in `airframe.yaml` has one **base** value: the one a token's `$value` is, rendered when no attribute is set. It is the value whose only web selector is bare `:root`, else the axis's `base:`:

```yaml
modes:
  appearance: { values: [light, dark], web: { light: ":root", dark: ":root[data-theme='dark']" } }
  density:    { values: [compact, standard, relaxed], base: standard, web: { attr: data-density } }
```

A mode key never names a base value (`mode-base-value`), and lint checks the base context, the render with no attribute set, like every other.

## GitHub Action

```yaml
- uses: c65llc/airframe@v0
  with:
    version: v0.29.0   # the exact release to download: see github.com/c65llc/airframe/releases/latest
    args: lint --format gate
```

The action downloads that release's binary for the runner, verifies it against the release checksums and runs it. Its other inputs are `working-directory` and `diff-base`: set `diff-base: origin/${{ github.base_ref }}` and, on pull requests, it also writes `airframe diff --format md` to the job summary, so reviewers see what the pull request does to the tokens (see [the reference commands](/guides/reference/#in-ci-a-job-summary-on-every-pull-request)).

## Docs

The website publishes the docs with each release, built from [docs/](https://github.com/c65llc/airframe/tree/main/docs) and this README:

- [Start](https://airframe.uijig.com/start/): install, the quick start and the GitHub Action.
- [Guides](https://airframe.uijig.com/guides/apple/): [the project format](https://airframe.uijig.com/guides/project-format/), the platforms ([Apple](https://airframe.uijig.com/guides/apple/), [Android](https://airframe.uijig.com/guides/android/), [Windows](https://airframe.uijig.com/guides/windows/)), [consumers](https://airframe.uijig.com/guides/consumers/), [components and retired treatments](https://airframe.uijig.com/guides/components/), [importing CSS](https://airframe.uijig.com/guides/importing/), [the reference commands](https://airframe.uijig.com/guides/reference/), [coding agents](https://airframe.uijig.com/guides/agents/), [the web app](https://airframe.uijig.com/guides/app/), [VS Code](https://airframe.uijig.com/guides/vscode/), [the desktop app](https://airframe.uijig.com/guides/desktop/), [extending a base project](https://airframe.uijig.com/guides/extends/) and [colours: hex input and relative colours](https://airframe.uijig.com/guides/colors/).
- [Rules](https://airframe.uijig.com/rules/): one page per rule, the page every finding links to.
- [The design spec](https://airframe.uijig.com/spec/) and [the JSON Schemas](https://airframe.uijig.com/schemas/).
- [The web app](https://airframe.uijig.com/app/), which runs in the browser and works offline.

