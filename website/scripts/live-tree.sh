#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# live-tree.sh — assemble the tree the `live` branch holds: a complete
# Wrangler project that Cloudflare Workers Builds deploys to the `airframe`
# Worker (docs/releasing.md, "Publishing the website"), as Starboard's and
# Gantry's `live` branches are:
#
#   wrangler.jsonc, package.json,      website/deploy/ (wrangler, pinned by
#   pnpm-lock.yaml, pnpm-workspace.yaml  its lockfile, and the Worker's config)
#   .nvmrc                             website/.nvmrc (the Node Cloudflare installs)
#   public/                            the built site (website/dist), _headers
#                                      and 404.html included
#   worker/                            the agent-markdown script
#                                      (website/dist-worker, scripts/agent-worker.mjs)
#   README.md                          says the branch is generated
#
# Nothing else: no website/ path, no .git* path in any case, no symlink, no
# unrendered CSP placeholder, no npm script in package.json (Workers Builds
# runs `pnpm install` there), no Pages-only _worker.js or _routes.json.
#
#   live-tree.sh <website> <out>        assemble into <out> (absent or empty)
#   live-tree.sh --dry-run <website>    assemble into a temporary directory,
#                                       list the tree and remove it
#
# <website> is the website/ directory after `pnpm build`. LIVE_VERSION and
# LIVE_SOURCE (the release and the commit it was built from) go into
# README.md; publish.yml sets them. site.yml runs this, in the read-only
# build, and uploads <out>; publish.yml's publish job checks the tree again
# before it pushes it, and its dry-run job lists it.
set -euo pipefail

fail() {
	echo "live-tree: $1" >&2
	exit 1
}

dry_run=false
if [ "${1:-}" = --dry-run ]; then
	dry_run=true
	shift
	[ $# -eq 1 ] || fail "usage: live-tree.sh --dry-run <website>"
	website="$1"
	tmp="$(mktemp -d "${TMPDIR:-/tmp}/live-tree.XXXXXX")"
	trap 'rm -rf "$tmp"' EXIT
	out="$tmp/live"
else
	[ $# -eq 2 ] || fail "usage: live-tree.sh <website> <out> | --dry-run <website>"
	website="$1"
	out="$2"
fi

dist="$website/dist"
worker="$website/dist-worker"
deploy="$website/deploy"
[ -d "$dist" ] || fail "$dist is not a directory: build the site first (cd website && pnpm build)"
[ -d "$worker" ] || fail "$worker is not a directory: pnpm build's postbuild (scripts/agent-worker.mjs) writes it"
if [ -e "$out" ] && [ -n "$(ls -A "$out")" ]; then fail "$out is not empty"; fi

# What the site cannot be without.
for f in index.html 404.html _headers app/index.html app/sw.js app/core/airframe.wasm rules/index.html schema/v1/config.json; do
	[ -f "$dist/$f" ] || fail "the site has no $f"
done
# The Pages-era advanced-mode worker would be uploaded as public assets.
for f in _worker.js _routes.json; do
	[ ! -e "$dist/$f" ] || fail "the site holds $f, which only a Pages project reads (the Worker is worker/)"
done
# Only header lines count: the file's own comments name the placeholders.
if grep -v '^[[:space:]]*#' "$dist/_headers" | grep -q '__CSP_'; then
	fail "_headers still holds a __CSP_ placeholder (did csp-postbuild run?)"
fi
[ -f "$worker/index.js" ] || fail "the Worker has no index.js"
n="$(find "$worker" -type f ! -name '*.js' | wc -l | tr -d ' ')"
[ "$n" -eq 0 ] || fail "the Worker holds $n file(s) that are not .js"
for f in wrangler.jsonc package.json pnpm-lock.yaml pnpm-workspace.yaml; do
	[ -f "$deploy/$f" ] || fail "website/deploy has no $f"
done
[ -f "$website/.nvmrc" ] || fail "website has no .nvmrc"
grep -q '"directory": "./public"' "$deploy/wrangler.jsonc" || fail "wrangler.jsonc does not serve ./public"
grep -q '"main": "./worker/index.js"' "$deploy/wrangler.jsonc" || fail "wrangler.jsonc's main is not ./worker/index.js"
! grep -q '"scripts"' "$deploy/package.json" || fail "website/deploy/package.json declares scripts, which Workers Builds would run"
for d in "$dist" "$worker"; do
	n="$(find "$d" -iname '.git*' | wc -l | tr -d ' ')"
	[ "$n" -eq 0 ] || fail "$d holds $n .git* path(s)"
	n="$(find "$d" -type l | wc -l | tr -d ' ')"
	[ "$n" -eq 0 ] || fail "$d holds $n symlink(s)"
done
[ ! -e "$dist/website" ] || fail "the site holds a website/ path"

mkdir -p "$out/public" "$out/worker"
cp -R "$dist"/. "$out/public"/
cp -R "$worker"/. "$out/worker"/
for f in wrangler.jsonc package.json pnpm-lock.yaml pnpm-workspace.yaml; do
	cp "$deploy/$f" "$out/$f"
done
cp "$website/.nvmrc" "$out/.nvmrc"
{
	echo "# live: the built airframe.uijig.com"
	echo
	echo "This branch is generated. Do not edit it or push to it."
	echo
	echo "It holds one commit: the website built from the c65llc/airframe repository"
	echo "by the Publish site workflow (.github/workflows/publish.yml on main), with"
	echo "every check passed. Cloudflare Workers Builds deploys it to the airframe"
	echo "Worker: public/ is the site, worker/ the script in front of it, and"
	echo "wrangler.jsonc the Worker's configuration. The procedure is"
	echo "docs/releasing.md, \"Publishing the website\"."
	if [ -n "${LIVE_VERSION:-}" ]; then
		echo
		echo "Version: ${LIVE_VERSION}"
	fi
	if [ -n "${LIVE_SOURCE:-}" ]; then
		echo "Built from: ${LIVE_SOURCE}"
	fi
} > "$out/README.md"

if [ "$dry_run" = true ]; then
	echo "live-tree: the tree live would hold ($(find "$out" -type f | wc -l | tr -d ' ') files), top level:"
	(cd "$out" && find . -mindepth 1 -maxdepth 1 | sed 's#^\./##' | LC_ALL=C sort)
else
	echo "live-tree: assembled $(find "$out" -type f | wc -l | tr -d ' ') files in $out"
fi
