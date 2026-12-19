// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from "node:assert/strict";
import test from "node:test";
import { parseReleaseVersion, requireDistinctVersion, checkManifest } from "./vscode-release.mjs";

test("preview and stable tags reserve their numeric Marketplace version", () => {
  assert.deepEqual(parseReleaseVersion("v0.28.0-pre"), { version: "0.28.0", preview: true });
  assert.deepEqual(parseReleaseVersion("0.28.1"), { version: "0.28.1", preview: false });
  assert.throws(() => parseReleaseVersion("v0.28.0-"), /version/);
  assert.throws(() => parseReleaseVersion("v0.028.0"), /version/);
  assert.throws(() => requireDistinctVersion("v0.28.0", ["v0.28.0-pre", "v0.28.0"]), /v0\.28\.0-pre/);
  assert.throws(() => requireDistinctVersion("v0.28.0-pre.2", ["v0.28.0-pre.1"]), /v0\.28\.0-pre\.1/);
  assert.doesNotThrow(() => requireDistinctVersion("v0.28.1", ["v0", "v0.28", "v0.28.0-pre", "v0.28.1"]));
});

test("the attached VSIX has the expected publisher, extension name, version and preview channel", () => {
  const manifest = { name: "airframe-vscode", publisher: "c65llc", version: "0.28.0" };
  const identity = '<Identity Id="airframe-vscode" Version="0.28.0" Publisher="c65llc" />';
  assert.doesNotThrow(() => checkManifest("v0.28.0", manifest, identity));
  const preview = identity + '<Property Id="Microsoft.VisualStudio.Code.PreRelease" Value="true" />';
  assert.doesNotThrow(() => checkManifest("v0.28.0-pre", manifest, preview));
  assert.throws(() => checkManifest("v0.28.0-pre", manifest, identity), /preview/);
  assert.throws(() => checkManifest("v0.28.0", manifest, preview), /preview/);
  assert.throws(() => checkManifest("v0.28.0", { ...manifest, publisher: "other" }, identity), /publisher/);
  assert.throws(() => checkManifest("v0.28.1", manifest, identity), /version/);
  assert.throws(() => checkManifest("v0.28.0", manifest, identity.replace('Publisher="c65llc"', 'Publisher="other"')), /identity/);
});
