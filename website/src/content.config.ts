// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The docs collection: Starlight's pages, synced from the repository by
// scripts/sync-content.sh. A rule page also carries its severity, the
// release it came in and, once retired, the release that retired it.

import { defineCollection, z } from "astro:content";
import { docsLoader } from "@astrojs/starlight/loaders";
import { docsSchema } from "@astrojs/starlight/schema";

const release = z.string().regex(/^v\d+\.\d+\.\d+$/);

export const collections = {
  docs: defineCollection({
    loader: docsLoader(),
    schema: docsSchema({
      extend: z.object({
        severity: z.enum(["error", "warn"]).optional(),
        since: release.optional(),
        retired: release.optional(),
      }),
    }),
  }),
};
