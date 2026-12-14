#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# live-tree.sh — assemble the tree the `live` branch holds: what the
# Cloudflare Pages project `airframe` serves with no build command and the
# output directory `/` (docs/releasing.md, "Publishing the website"). That is
# the built site (website/dist) at the root, _headers and 404.html included,
# plus a README.md saying the branch is generated. Nothing else: no
# website/ path, no .git* path in any case, no symlink, no unrendered CSP
# placeholder.
#
#   live-tree.sh <dist> <out>        assemble into <out> (absent or empty)
#   live-tree.sh --dry-run <dist>    assemble into a temporary directory,
#                                    list the tree and remove it
#
# LIVE_VERSION and LIVE_SOURCE (the release and the commit it was built
# from) go into README.md; publish.yml sets them. site.yml runs this, in the
# read-only build, and uploads <out>; publish.yml's publish job checks the
# tree again before it pushes it, and its dry-run job lists it.
set -euo pipefail

fail() {
	echo "live-tree: $1" >&2
	exit 1
}

dry_run=false
if [ "${1:-}" = --dry-run ]; then
	dry_run=true
	shift
	[ $# -eq 1 ] || fail "usage: live-tree.sh --dry-run <dist>"
	dist="$1"
	tmp="$(mktemp -d "${TMPDIR:-/tmp}/live-tree.XXXXXX")"
	trap 'rm -rf "$tmp"' EXIT
	out="$tmp/live"
else
	[ $# -eq 2 ] || fail "usage: live-tree.sh <dist> <out> | --dry-run <dist>"
	dist="$1"
	out="$2"
fi

[ -d "$dist" ] || fail "$dist is not a directory: build the site first (cd website && pnpm build)"
if [ -e "$out" ] && [ -n "$(ls -A "$out")" ]; then fail "$out is not empty"; fi

# What Pages needs at the root, and what the site cannot be without.
for f in index.html 404.html _headers _routes.json _worker.js/index.js _worker.js/sagegrouse/worker.js app/index.html app/sw.js app/core/airframe.wasm rules/index.html schema/v1/config.json; do
	[ -f "$dist/$f" ] || fail "the site has no $f"
done
# Only header lines count: the file's own comments name the placeholders.
if grep -v '^[[:space:]]*#' "$dist/_headers" | grep -q '__CSP_'; then
	fail "_headers still holds a __CSP_ placeholder (did csp-postbuild run?)"
fi
n="$(find "$dist" -iname '.git*' | wc -l | tr -d ' ')"
[ "$n" -eq 0 ] || fail "the site holds $n .git* path(s)"
n="$(find "$dist" -type l | wc -l | tr -d ' ')"
[ "$n" -eq 0 ] || fail "the site holds $n symlink(s)"
[ ! -e "$dist/README.md" ] || fail "the site has its own README.md, which the live README would replace"
[ ! -e "$dist/website" ] || fail "the site holds a website/ path: live holds the built site at its root, not the source"

mkdir -p "$out"
cp -R "$dist"/. "$out"/
{
	echo "# live: the built airframe.uijig.com"
	echo
	echo "This branch is generated. Do not edit it or push to it."
	echo
	echo "It holds one commit: the website built from the c65llc/airframe repository"
	echo "by the Publish site workflow (.github/workflows/publish.yml on main), with"
	echo "every check passed. The Cloudflare Pages project airframe serves it as it"
	echo "is, with no build command and the output directory /. The procedure is"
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
