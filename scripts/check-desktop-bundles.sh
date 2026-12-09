#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# Checks the desktop app (ported from Gantry's script), in two ways.
#
#   scripts/check-desktop-bundles.sh VERSION DIR [KIND...]
#     The bundles for one version: each expected file exists and is not
#     empty. VERSION is the bare version (0.13.0, no v). KIND is dmg, exe,
#     appimage or app (the updater's macOS bundle: the .app as a tarball)
#     and names the bundles one build leg makes; with none, all four are
#     expected, with the updater's signatures of app, exe and appimage
#     (<bundle>.sig), and DIR must hold nothing else named Airframe_* (a
#     stray file would be attached to the release by its glob). The macOS
#     bundle is aarch64 only: GitHub retired its Intel macOS runners.
#
#   scripts/check-desktop-bundles.sh --app DIR
#     The page every bundle embeds (web/app/dist-desktop, which Tauri
#     compiles into the app): it holds the app and the wasm core, and no
#     source map, build manifest, service worker or e2e hook.
#
#   scripts/check-desktop-bundles.sh --exe FILE
#     The app every bundle wraps (target/release/airframe-desktop[.exe]),
#     as it was built: Tauri embeds each page file under its path, which
#     the binary holds as plain text, so it names the page and the wasm
#     core and no source map, build manifest, service worker or e2e hook.
set -eu

usage() {
  echo "usage: $0 VERSION DIR [dmg|exe|appimage|app ...]" >&2
  echo "       $0 --app DIR" >&2
  echo "       $0 --exe FILE" >&2
  exit 2
}

if [ "${1:-}" = "--exe" ]; then
  [ "$#" -eq 2 ] || usage
  exe=$2
  if [ ! -s "$exe" ]; then
    echo "check-desktop-bundles: $exe is missing or empty" >&2
    exit 1
  fi
  status=0
  for want in /index.html /core/airframe.wasm /core/wasm_exec.js; do
    if ! LC_ALL=C grep -a -q -F "$want" "$exe"; then
      echo "check-desktop-bundles: $exe embeds no $want" >&2
      status=1
    fi
  done
  if ! LC_ALL=C grep -a -q -E '/assets/index-[A-Za-z0-9_-]+\.js' "$exe"; then
    echo "check-desktop-bundles: $exe embeds no /assets/index-*.js, the app" >&2
    status=1
  fi
  stray=$(LC_ALL=C grep -a -o -E '/(assets|core)/[A-Za-z0-9_.-]+\.map|/\.vite/[A-Za-z0-9_./-]+|/sw\.js|/workbox-[A-Za-z0-9_-]+\.js|/assets/e2e-[A-Za-z0-9_-]+\.js' "$exe" | sort -u || true)
  if [ -n "$stray" ]; then
    echo "check-desktop-bundles: $exe embeds what a release does not ship:" >&2
    printf '%s\n' "$stray" | sed 's/^/  /' >&2
    status=1
  fi
  if [ "$status" -eq 0 ]; then
    echo "check-desktop-bundles: $exe ok: it embeds the app and the core, nothing else"
  fi
  exit "$status"
fi

if [ "${1:-}" = "--app" ]; then
  [ "$#" -eq 2 ] || usage
  app=$2
  if [ ! -d "$app" ]; then
    echo "check-desktop-bundles: $app is not a directory" >&2
    exit 1
  fi
  status=0
  for want in index.html core/airframe.wasm core/wasm_exec.js; do
    if [ ! -s "$app/$want" ]; then
      echo "check-desktop-bundles: $app/$want is missing or empty" >&2
      status=1
    fi
  done
  if ! find "$app/assets" -name 'index-*.js' -type f 2>/dev/null | grep -q .; then
    echo "check-desktop-bundles: $app/assets holds no index-*.js, the app" >&2
    status=1
  fi
  # What only a web deployment, the budget test or the e2e tests use.
  stray=$(find "$app" \( -name '*.map' -o -name '.vite' -o -name 'sw.js' -o -name 'workbox-*' \
    -o -name 'manifest.webmanifest' -o -name 'e2e-*' -o -name '*.test.*' -o -name '*.spec.*' \) -print)
  if [ -n "$stray" ]; then
    echo "check-desktop-bundles: $app holds what a release does not ship:" >&2
    printf '  %s\n' $stray >&2
    status=1
  fi
  if grep -rlq 'sourceMappingURL=' "$app" 2>/dev/null; then
    echo "check-desktop-bundles: a file in $app names a source map:" >&2
    grep -rl 'sourceMappingURL=' "$app" | sed 's/^/  /' >&2
    status=1
  fi
  if [ "$status" -eq 0 ]; then
    echo "check-desktop-bundles: $app ok: the app and the core, nothing else"
  fi
  exit "$status"
fi

[ "$#" -ge 2 ] || usage
version=$1
dir=$2
shift 2

all=0
if [ "$#" -eq 0 ]; then
  all=1
  set -- dmg exe appimage app
fi

if [ ! -d "$dir" ]; then
  echo "check-desktop-bundles: $dir is not a directory" >&2
  exit 1
fi

status=0
expected=""
for kind in "$@"; do
  case $kind in
    dmg) name="Airframe_${version}_aarch64.dmg" ;;
    exe) name="Airframe_${version}_x64-setup.exe" ;;
    appimage) name="Airframe_${version}_amd64.AppImage" ;;
    app) name="Airframe_${version}_aarch64.app.tar.gz" ;;
    *)
      echo "check-desktop-bundles: unknown kind '$kind'" >&2
      exit 2
      ;;
  esac
  expected="$expected $name"
  if [ ! -f "$dir/$name" ]; then
    echo "check-desktop-bundles: $dir/$name is missing" >&2
    status=1
  elif [ ! -s "$dir/$name" ]; then
    echo "check-desktop-bundles: $dir/$name is empty" >&2
    status=1
  fi
  # The updater's signature: expected beside each bundle it installs.
  if [ "$all" -eq 1 ] && [ "$kind" != dmg ]; then
    expected="$expected $name.sig"
    if [ ! -s "$dir/$name.sig" ]; then
      echo "check-desktop-bundles: $dir/$name.sig is missing or empty" >&2
      status=1
    fi
  fi
done

if [ "$all" -eq 1 ]; then
  for f in "$dir"/Airframe_*; do
    [ -e "$f" ] || continue
    base=${f##*/}
    case " $expected " in
      *" $base "*) ;;
      *)
        echo "check-desktop-bundles: unexpected $base in $dir" >&2
        status=1
        ;;
    esac
  done
fi

if [ "$status" -eq 0 ]; then
  echo "check-desktop-bundles: $version ok:$expected"
fi
exit "$status"
