#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# Checks that a desktop bundle carries the airframe CLI (bundle.externalBin)
# where File → Install Command Line Tools… looks for it, beside the app's
# own executable, and, where the runner can run it, that it runs and
# reports VERSION.
# Usage: scripts/check-desktop-cli.sh VERSION KIND BUNDLE
# KIND is dmg (mounted; the CLI must be Apple silicon's), exe
# (the NSIS setup, listed with 7-Zip) or appimage (extracted).
set -eu

if [ "$#" -ne 3 ]; then
  echo "usage: $0 VERSION dmg|exe|appimage BUNDLE" >&2
  exit 2
fi
version=$1
kind=$2
bundle=$3
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

runs() { # runs CLI: it reports the version
  got=$("$1" version)
  if [ "$got" != "airframe $version" ]; then
    echo "check-desktop-cli: $1 version said '$got', not 'airframe $version'" >&2
    exit 1
  fi
}

case $kind in
  dmg)
    hdiutil attach -nobrowse -readonly -mountpoint "$work/mnt" "$bundle" > /dev/null
    status=0
    cli="$work/mnt/Airframe.app/Contents/MacOS/airframe"
    if [ ! -x "$cli" ]; then
      echo "check-desktop-cli: no executable Airframe.app/Contents/MacOS/airframe in $bundle" >&2
      status=1
    else
      archs=$(lipo -archs "$cli")
      case " $archs " in
        *" arm64 "*) ;;
        *)
          echo "check-desktop-cli: the CLI holds '$archs', not arm64" >&2
          status=1
          ;;
      esac
      [ "$status" -ne 0 ] || (runs "$cli") || status=1
    fi
    hdiutil detach "$work/mnt" > /dev/null
    [ "$status" -eq 0 ] || exit 1
    ;;
  exe)
    if ! 7z l "$bundle" | tr -d '\r' | grep -Eq '(^|[ /\\])airframe\.exe$'; then
      echo "check-desktop-cli: $bundle installs no airframe.exe" >&2
      7z l "$bundle" >&2 || true
      exit 1
    fi
    7z e -y -o"$work" "$bundle" -r airframe.exe > /dev/null
    runs "$work/airframe.exe"
    ;;
  appimage)
    abs=$(cd "$(dirname "$bundle")" && pwd)/$(basename "$bundle")
    (cd "$work" && "$abs" --appimage-extract usr/bin/airframe > /dev/null)
    cli="$work/squashfs-root/usr/bin/airframe"
    if [ ! -x "$cli" ]; then
      echo "check-desktop-cli: no executable usr/bin/airframe in $bundle" >&2
      exit 1
    fi
    runs "$cli"
    ;;
  *)
    echo "check-desktop-cli: unknown kind '$kind'" >&2
    exit 2
    ;;
esac
echo "check-desktop-cli: $kind carries airframe $version"
