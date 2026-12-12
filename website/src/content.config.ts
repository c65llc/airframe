// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The docs collection: Starlight's pages, synced from the repository by
// scripts/sync-content.sh. A rule page also carries its severity, the
// release it came in and, once retired, the release that retired it; a blog
// post (website/blog/, synced to docs/blog/) starlight-blog's front matter.

import { defineCollection, z } from "astro:content";
import { glob } from "astro/loaders";
import { docsLoader } from "@astrojs/starlight/loaders";
import { docsSchema } from "@astrojs/starlight/schema";
import { blogSchema } from "starlight-blog/schema";

import { landingLocation, landingSchema } from "../sagegrouse.config";

const release = z.string().regex(/^v\d+\.\d+\.\d+$/);

export const collections = {
  site: defineCollection({
    loader: glob({ base: landingLocation, pattern: "*/index.md" }),
    // Astro generates schemas with Zod 4. Sagegrouse 0.1 uses Zod 3.
    schema: z.unknown().transform((value, context) => {
      const result = landingSchema.safeParse(value);
      if (result.success) return result.data;
      for (const { message, path } of result.error.issues) {
        context.addIssue({ code: "custom", message, path });
      }
      return z.NEVER;
    }),
  }),
  docs: defineCollection({
    loader: docsLoader(),
    schema: docsSchema({
      extend: (context) =>
        blogSchema(context).extend({
          severity: z.enum(["error", "warn"]).optional(),
          since: release.optional(),
          retired: release.optional(),
        }),
    }),
  }),
};
