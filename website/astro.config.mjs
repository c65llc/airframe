// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// airframe.uijig.com: the landing page (src/pages/index.astro), the docs
// (Starlight, from the repository's docs/ and README by
// scripts/sync-content.sh), the rule pages, the JSON schemas, the blog
// (website/blog/, at /blog/ with its feed), the release history (/releases/
// and its feed) and, under /app/, the PWA.

import { defineConfig } from 'astro/config';
import { fileURLToPath } from 'node:url';

import starlight from '@sagegrouse/docs';
import { agentHead, socialCardHead } from '@uijig/site-kit/head';
import { discovery } from '@uijig/site-kit/integration';
import { agentMarkdown } from '@sagegrouse/astro/agent-markdown';
import starlightBlog from 'starlight-blog';

import { blogSidebar } from './scripts/blog-sidebar.mjs';
import { releases, releasesMarkdown } from './scripts/releases.mjs';
import { landingMarkdown, readLanding } from './scripts/landing-markdown.mjs';
import { keyboardCodeBlocks } from './scripts/keyboard-code.mjs';
import docsSidebar from './src/generated/docs-sidebar.json' with { type: 'json' };

const site = 'https://airframe.uijig.com';
const github = 'https://github.com/c65llc/airframe';

export default defineConfig({
  site,
  trailingSlash: 'always',
  build: {
    // Never inline CSS into <style> tags: every stylesheet ships as a file
    // served from 'self', so the CSP style-src needs no per-build hashes.
    inlineStylesheets: 'never',
  },
  // No asset becomes a data: URL (Vite inlines small ones by default): the
  // CSP's font-src 'self' would refuse a font inlined that way.
  vite: { build: { assetsInlineLimit: 0 } },
  integrations: [
    // The sitemap (with /llms.txt), robots.txt and the discovery check, which
    // fails the build if the /llms.txt links or the JSON-LD graph drift
    // (ui-jig packages/site-kit). Before the docs theme, which then keeps
    // this sitemap instead of adding its own.
    discovery('airframe'),
    starlight({
      expressiveCode: { plugins: [keyboardCodeBlocks()] },
      plugins: [
        starlightBlog({
          title: 'Airframe blog',
          navigation: 'none',
          authors: {
            c65: { name: 'C65 LLC', url: 'https://github.com/c65llc' },
          },
        }),
      ],
      title: 'Airframe',
      description: 'Design tokens with structure: a Go CLI for defining, checking and building design tokens from a typed source.',
      logo: { dark: './src/assets/airframe-logo.svg', light: './src/assets/airframe-logo-light.svg', alt: 'Airframe', replacesTitle: true },
      favicon: '/favicon.svg',
      // The default footer and, under it, the C65 credit (src/components/C65Credit.astro).
      // PageTitle: a page's header art above its title (art front matter).
      components: { Footer: './src/components/Footer.astro', PageTitle: '@uijig/site-kit/components/ArtPageTitle.astro' },
      // og:image and twitter:image from a page's art card.
      routeMiddleware: './src/route-middleware.ts',
      social: [
        { icon: 'github', label: 'GitHub', href: github },
        { icon: 'rss', label: 'RSS feed', href: `${site}/blog/rss.xml` },
      ],
      // Every page is synced from the repository, and sync-content.sh gives
      // each one an editUrl of its own (or none, for the generated pages).
      editLink: { baseUrl: `${github}/edit/main/website/` },
      lastUpdated: false,
      defaultLocale: 'root',
      locales: { root: { label: 'English', lang: 'en' } },
      customCss: [
        '@fontsource-variable/inter/wght.css',
        '@fontsource-variable/jetbrains-mono/wght.css',
        // The shared uijig docs theme reads the site tokens, which
        // website/airframe.yaml builds with Airframe's ember accent.
        './src/styles/generated/tokens.css',
        '@uijig/site-kit/styles/docs-theme.css',
        './src/styles/starlight.css',
      ],
      sidebar: [
        // The README's install, quick start and GitHub Action.
        { label: 'Start', items: ['start'] },
        // Using Airframe with coding agents (docs/agents/), in sidebar.order.
        { label: 'Use with agents', items: docsSidebar.agents },
        // One tutorial per feature of the app (docs/tutorials/), each with
        // screenshots replayed by scripts/tutorial-tours.mjs.
        { label: 'Tutorials', items: docsSidebar.tutorials },
        { label: 'Guides', items: docsSidebar.guides },
        { label: 'Rules', collapsed: true, items: docsSidebar.rules },
        { label: 'Reference', items: [{ label: 'Design spec', slug: 'spec' }, 'schemas'] },
        // Every post under website/blog/, newest first.
        { label: 'Blog', items: blogSidebar(fileURLToPath(new URL('./blog/', import.meta.url))) },
        // The release history (src/pages/releases/) is read from GitHub at build time.
        {
          label: 'Project',
          items: [{ label: 'Release history', link: '/releases/' }, { label: 'Web app', link: '/app/' }, 'releasing', 'license'],
        },
      ],
      head: [
        // The social card (ruling site-social-card); sync-content.sh copies it from the site kit.
        ...socialCardHead(site, 'Airframe'),
        // The /llms.txt link, so crawlers and agents find it from every page.
        ...agentHead(),
        { tag: 'link', attrs: { rel: 'alternate', type: 'application/rss+xml', title: 'Airframe releases', href: `${site}/releases/rss.xml` } },
      ],
    }),
    // Every page is also written as markdown for agents, beside its HTML
    // (page/index.md). The `airframe` Worker (scripts/agent-worker.mjs,
    // deploy/wrangler.jsonc) answers a page's own URL with that copy when
    // the request prefers text/markdown. The docs come from
    // their markdown source; the landing page and the release history
    // are generated from the data they render. The build fails if a page has none
    // (ruling site-agent-markdown, from ui-jig's site-design).
    agentMarkdown({
      collections: [{ base: 'src/content/docs', layout: 'files', route: (slug) => (slug ? `/${slug}/` : '/') }],
      generate: async () => [
        { route: '/', markdown: landingMarkdown(readLanding(fileURLToPath(new URL('./content/site/landing/index.md', import.meta.url)))) },
        { route: '/releases/', markdown: releasesMarkdown(await releases()) },
      ],
      // The PWA, and the blog's listing pages, which only list posts that
      // each have their own markdown.
      exclude: ['/404', /^\/app(\/|$)/, /^\/blog(\/(tags|authors)\/.*|\/\d+)?$/],
    }),
  ],
});
