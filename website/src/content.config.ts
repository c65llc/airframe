// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The docs collection: Starlight's pages, synced from the repository by
// scripts/sync-content.sh. A rule page also carries its severity, the
// release it came in and, once retired, the release that retired it; a blog
// post (website/blog/, synced to docs/blog/) starlight-blog's front matter.
// A tutorial, guide or post may also name its `art`.

import { defineCollection, z } from "astro:content";
import { glob } from "astro/loaders";
import { docsLoader } from "@sagegrouse/docs/loaders";
import { docsSchema } from "@sagegrouse/docs/schema";
import { blogSchema } from "starlight-blog/schema";
import { artSchema } from "@uijig/site-kit/docs-art";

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
          // The screenshot a page's header, thumbnail and link card are drawn
          // from (@uijig/site-kit/docs-art; scripts/content-art.mjs draws them).
          art: artSchema(z).optional(),
        }),
    }),
  }),
};
