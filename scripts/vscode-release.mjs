// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

const versionPattern = /^v?((?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))(-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?$/;

/** Marketplace consumes a numeric version and a separate preview flag. */
export function parseReleaseVersion(tag) {
  const match = typeof tag === "string" && versionPattern.exec(tag);
  if (!match || match[0] !== tag) throw new Error("Invalid release version; use vX.Y.Z or vX.Y.Z-pre.");
  return { version: match[1], preview: match[2] !== undefined };
}

/** Reserve each numeric version for one full release tag. */
export function requireDistinctVersion(tag, tags) {
  const { version } = parseReleaseVersion(tag);
  for (const other of tags) {
    if (other === tag || !other.startsWith("v") || !versionPattern.test(other)) continue;
    if (parseReleaseVersion(other).version === version) {
      throw new Error(`Marketplace version ${version} is already reserved by ${other}. Choose a different numeric release tag.`);
    }
  }
}

/** Confirm both VSIX manifests name the release's extension and channel. */
export function checkManifest(tag, manifest, vsixManifest) {
  const { version, preview } = parseReleaseVersion(tag);
  if (manifest.publisher !== "c65llc" || manifest.name !== "airframe-vscode") {
    throw new Error("VSIX publisher or extension name is incorrect; use the Airframe release archive.");
  }
  if (manifest.version !== version) throw new Error(`VSIX version must be ${version}; package the release tag again.`);
  const identity = /<Identity\b[^>]*\/?>/.exec(vsixManifest)?.[0] ?? "";
  const attributes = new Map([...identity.matchAll(/\s([A-Za-z]+)="([^"]*)"/g)].map((match) => [match[1], match[2]]));
  if (attributes.get("Id") !== "airframe-vscode" || attributes.get("Publisher") !== "c65llc" || attributes.get("Version") !== version) {
    throw new Error("VSIX identity does not match the release; use the verified Airframe extension package.");
  }
  const previewProperty = /<Property\b[^>]*Id="Microsoft\.VisualStudio\.Code\.PreRelease"[^>]*Value="true"[^>]*\/>/.test(vsixManifest);
  if (previewProperty !== preview) throw new Error("VSIX preview channel does not match the release tag; package the release again.");
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) {
  try {
    const [, , operation, tag, jsonPath, xmlPath] = process.argv;
    switch (operation) {
      case "version":
        process.stdout.write(`${parseReleaseVersion(tag).version}\n`);
        break;
      case "check-tags":
        requireDistinctVersion(tag, readFileSync(0, "utf8").split(/\r?\n/));
        break;
      case "check-manifest":
        checkManifest(tag, JSON.parse(readFileSync(jsonPath, "utf8")), readFileSync(xmlPath, "utf8"));
        break;
      default:
        throw new Error("Use version, check-tags or check-manifest with a release tag.");
    }
  } catch (error) {
    process.stderr.write(`vscode-release: ${error.message}\n`);
    process.exitCode = 1;
  }
}
