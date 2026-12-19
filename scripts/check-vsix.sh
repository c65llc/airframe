#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# Checks a packaged VS Code extension (ported from Gantry's): the bundle,
# airframe.wasm and its worker, the token panel's page (dist-embed/), and
# the license are inside, and nothing
# that should stay out is (node_modules, source maps, the TypeScript
# sources and tests). Usage: scripts/check-vsix.sh [file.vsix]
# With no argument it checks web/vscode/airframe-vscode-*.vsix, which must
# be exactly one file. Needs unzip.
set -eu

if [ "$#" -gt 1 ]; then
  echo "usage: $0 [file.vsix]" >&2
  exit 2
fi

if [ "$#" -eq 1 ]; then
  vsix=$1
else
  set -- web/vscode/airframe-vscode-*.vsix
  if [ "$#" -ne 1 ] || [ ! -f "$1" ]; then
    echo "check-vsix: want exactly one web/vscode/airframe-vscode-*.vsix, found: $*" >&2
    exit 1
  fi
  vsix=$1
fi

if [ ! -f "$vsix" ]; then
  echo "check-vsix: $vsix does not exist" >&2
  exit 1
fi

list=$(unzip -Z1 "$vsix")
status=0

require() {
  if ! printf '%s\n' "$list" | grep -q -E "$1"; then
    echo "check-vsix: $vsix lacks $2" >&2
    status=1
  fi
}

forbid() {
  found=$(printf '%s\n' "$list" | grep -E "$1" || true)
  if [ -n "$found" ]; then
    echo "check-vsix: $vsix holds $2:" >&2
    printf '%s\n' "$found" | head -5 >&2
    status=1
  fi
}

require '^extension/dist/extension\.js$' 'extension/dist/extension.js'
require '^extension/dist/worker\.js$' 'extension/dist/worker.js (the core'"'"'s worker thread)'
require '^extension/dist/airframe\.wasm$' 'extension/dist/airframe.wasm'
require '^extension/dist/wasm_exec\.js$' 'extension/dist/wasm_exec.js'
require '^extension/dist-embed/embed\.js$' 'extension/dist-embed/embed.js (the token panel'"'"'s page)'
require '^extension/dist-embed/embed\.css$' 'extension/dist-embed/embed.css'
require '^extension/package\.json$' 'extension/package.json'
require '^extension\.vsixmanifest$' 'extension.vsixmanifest'
require '^extension/(README|readme)\.md$' 'extension/readme.md'
require '^extension/LICENSE(\.txt)?$' 'extension/LICENSE'
forbid '(^|/)node_modules/' 'node_modules'
forbid '\.map$' 'source maps'
forbid '^extension/src/' 'the extension sources (src/)'
forbid '^extension/(test|dist-test)/' 'the tests'
forbid '^extension/\.vscode-test/' 'the downloaded VS Code'

if [ "$status" -eq 0 ]; then
  name=$(basename "$vsix")
  version=${name#airframe-vscode-}
  version=${version%.vsix}
  scratch=$(mktemp -d)
  trap 'rm -rf "$scratch"' EXIT HUP INT TERM
  unzip -p "$vsix" extension/package.json > "$scratch/package.json"
  unzip -p "$vsix" extension.vsixmanifest > "$scratch/extension.vsixmanifest"
  script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
  node "$script_dir/vscode-release.mjs" check-manifest "$version" "$scratch/package.json" "$scratch/extension.vsixmanifest"
  echo "check-vsix: $vsix ok"
fi
exit "$status"
