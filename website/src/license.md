---
title: License
editUrl: false
description: Airframe is free software under the GNU Affero General Public License v3.0 only. What that means for the design systems you use it on, with the full license text.
---

Airframe is free software: Copyright © 2026 C65 LLC, licensed under the
[GNU Affero General Public License, version 3 only](#the-license-text)
(`AGPL-3.0-only`). Everything in the
[repository](https://github.com/c65llc/airframe) is under it: the
`airframe` command, the WebAssembly core, the web app at [/app/](/app/),
the GitHub Action and the agent skills.

The AGPL is about Airframe itself: what you may do when you copy, change or
pass on Airframe, or offer a changed version of it to people over a
network. It puts no condition on running Airframe on your own project.

This page is a plain-language summary, not legal advice. The license text
below is what counts; for a question about your own situation, ask your
counsel.

## Questions and answers

### Can I use Airframe on a closed-source product?

Yes. Running Airframe, on your machine, in CI or through the GitHub Action,
is use, and section 2 of the license affirms your "unlimited permission to
run the unmodified Program". Your product's code does not become AGPL
because a tool checked its tokens or built its stylesheets.

### Are my token files and the outputs `airframe build` writes covered by the AGPL?

The files you write (`airframe.yaml`, your token files, components and
invariants) are yours, under whatever terms you choose. Section 2 also says
the output of running Airframe is covered by the license only if that
output, given its content, is itself a covered work. The CSS, JSON, Swift,
asset catalogs, Kotlin and XAML that `airframe build` writes, and the
specimen sheets, are drawn from your tokens and contain no part of
Airframe's program.

### What about the agent skills that `airframe skills install` writes?

The skills are Airframe's own text, under the same license.
`airframe skills install` copies them into your repository, adapting only
their front matter for each agent. Keeping them beside your code does not
change your code's license. If you change the skills and pass them on, the
changed skills stay under the AGPL.

### I changed Airframe. What do I have to do?

Nothing, if you only run the changed version yourselves. If you give it to
anyone else, you pass it on under the AGPL, with its source. If you change
Airframe and let people use it over a network, for example a hosted copy of
the web app, section 13 asks you to offer those users the source of your
changed version.

### Can I contribute?

Yes: open an issue or a pull request on the
[repository](https://github.com/c65llc/airframe). Every contribution, once
accepted, is licensed under the same terms, `AGPL-3.0-only`.
