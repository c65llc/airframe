---
title: "Install and use the skills"
description: "Install Airframe's four agent skills for Claude Code, Codex, Cursor, Copilot, Gemini or Aider, check every agent edit with fmt, build and lint, and use each skill with prompts that work."
---

# Install and use the skills

A skill is a short runbook that teaches a coding agent one job: which files
to read, what to change, which commands to run afterwards and how to fix what
they report. Airframe ships four, and each release of the `airframe` binary
carries the versions that match its own commands and rules. This page
installs them, adds the check that runs after every edit, and then uses each
skill.

It assumes `airframe` is installed ([the command line for agents](/agents/command-line/))
and that you are in a project with an `airframe.yaml`. To follow along in an
empty folder, run `airframe init` first.

## The four skills

```console
$ airframe skills list
airframe            Use before styling anything in a project with an airframe.yaml, to find the token for the role, check the file may read it, and keep every token edit formatted, built and lint-clean.
airframe-add-token  Use when adding a design token or changing one's value, tier, modes or outputs, to put it in the right tier with every density and mode value it needs, and leave the project built and lint-clean.
airframe-adopt      Use when bringing Airframe into an existing app, to import its CSS theme as tokens with an equivalence check, then declare its platforms, consumers, wrappers and components and gate it in CI, keeping airframe lint passing at every commit.
airframe-component  Use when adding a component to the design system or changing one, to write its inventory entry with owned tokens, owners, implementations per platform and the ruling it answers to, and keep lint passing.
```

The line after each name is what the agent reads to decide when to use it,
so you rarely have to name a skill: ask for the job, and the agent picks the
skill that fits. You can still name one ("use airframe-add-token") when you
want to be sure.

## Install them

```console
$ airframe skills install
agents: claude-code (detected)
wrote .claude/skills/airframe-add-token/SKILL.md
wrote .claude/skills/airframe-adopt/SKILL.md
wrote .claude/skills/airframe-component/SKILL.md
wrote .claude/skills/airframe/SKILL.md
4 written, 0 unchanged, 0 staged
```

Airframe decided which agents to install for from what is at the project
root. This folder has a `.claude/` directory, so it installed for Claude
Code. Each agent looks for its instructions in a different place:

| Agent | Detected from | The skills go to |
| --- | --- | --- |
| Claude Code (`claude-code`) | `.claude/` | `.claude/skills/<name>/SKILL.md`, one per skill |
| Cursor (`cursor`) | `.cursor/` | `.cursor/commands/<name>.md`, one per skill |
| GitHub Copilot (`copilot`) | `.github/copilot-instructions.md` or `.github/prompts/` | `.github/prompts/<name>.prompt.md`, one per skill |
| Codex (`codex`) | `AGENTS.md` | one section of `AGENTS.md` |
| Gemini CLI (`gemini`) | `GEMINI.md` | one section of `GEMINI.md` |
| Aider (`aider`) | `CONVENTIONS.md` | one section of `CONVENTIONS.md` |

When the project has none of these yet, or you want an agent it did not
detect, name it. You can name several, and `--dry-run` shows what would
change without writing anything:

```console
$ airframe skills install --agent codex --dry-run
would write AGENTS.md
1 written, 0 unchanged, 0 staged (dry run)
```

In a shared file such as `AGENTS.md`, Airframe owns only the section between
`<!-- airframe:skills:start -->` and `<!-- airframe:skills:end -->`; the rest
of the file is yours. Starboard and Gantry add their own sections to the same
file, so all three tools can share one `AGENTS.md`.

Commit the installed files and `.airframe/skills.lock.json`. The lock records
what Airframe wrote, so a later install can tell your edits from its own:
after you upgrade Airframe, run `airframe skills install` again; files you
have not edited are updated, and files you have edited are kept with the new
version staged under `.airframe/pending/` for you to compare.
[Working with coding agents](/guides/agents/#the-lock-file-and-files-you-have-edited)
explains the rules.

## Check every edit

The skills tell the agent to run `airframe fmt`, `airframe build` and
`airframe lint --json` after every edit. A hook makes it automatic.
`airframe skills hooks` prints the configuration and edits nothing.

**Claude Code** runs a command after each edit:

```console
$ airframe skills hooks claude-code
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Edit|Write|MultiEdit",
        "hooks": [
          {
            "type": "command",
            "command": "airframe hook claude-code"
          }
        ]
      }
    ]
  }
}
Merge this into .claude/settings.json (or .claude/settings.local.json); airframe never edits it.
```

**Cursor, Copilot, Codex, Gemini and Aider** have no edit hook, so the same
command prints a paragraph for the agent's instructions instead, and says
where it goes:

```console
$ airframe skills hooks codex
## Airframe checks

After editing `airframe.yaml`, a token file (`*.tokens.json`), `invariants.yaml`,
`retired.yaml`, a component file or app code that reads tokens, run
`airframe fmt`, `airframe build` and `airframe lint --json`, in that order, and fix
every finding before you finish. Never hand-edit a generated output;
`airframe build` rewrites them.
Add this to AGENTS.md, outside the airframe skills section.
```

**Git** can refuse a commit whose design system is unformatted, unbuilt or
failing lint, whoever made it:

```console
$ airframe skills hooks pre-commit
#!/bin/sh
# Airframe: refuse a commit whose design system is not formatted or not
# lint-clean. lint also reports generated outputs that are stale
# (emitted-stale): run "airframe fmt" and "airframe build", and commit what
# they change.
airframe fmt --check && airframe lint
Save this as .git/hooks/pre-commit and make it executable, or run its last line from your hook manager.
```

## Use each skill

These prompts work as written in any agent with the skills installed. Each
says what the agent does, so you know what to check.

### `airframe`: style with tokens

> Make the note title bold and use the accent colour for links in
> `web/src/Note.css`.

Before writing CSS, the agent finds the tokens for the roles (`text-strong`,
`accent-ink`), checks the file may read them, and writes `var(--text-strong)`
and `var(--accent-ink)` rather than `700` and a hex value. If no token fits,
it says so instead of inventing a value. Ask "which tokens did you use?" to
check.

### `airframe-add-token`: add or change a token

> Add a danger colour for destructive actions like Delete. It must be
> readable on the surface colour in light and dark.

The agent checks the role is not already taken (`airframe find danger`),
adds primitives and a semantic token that aliases them, gives the dark theme
its own value, declares a contrast invariant, and runs `fmt`, `build` and
`lint` until they are clean. The [walkthrough](/agents/walkthrough/) follows this
prompt step by step.

### `airframe-component`: declare a component

> Declare the destructive button as a component that owns its background,
> text and target-size tokens. It's implemented on web in
> `web/src/DangerButton.tsx`; iOS and Android don't have it yet.

The agent writes `components/<id>.yaml` with the tokens it owns, the files
allowed to read them, an implementation or `n/a: <reason>` per platform, and
the `@ruling:` it answers to when the project uses Gantry. `airframe show
--component <id>` shows the result, and lint then flags any other file that
reads the component's tokens.

### `airframe-adopt`: bring Airframe into an existing app

> Our web app's theme is in `src/styles/theme.css`. Bring it into Airframe
> without changing how anything looks.

The agent runs `airframe init`, imports the CSS theme with
`airframe import css`, which proves the imported tokens resolve to the same
values, then declares the platforms, the files that read tokens and the
components, and adds the checks to CI, keeping lint passing at every commit.
This is a long job; review it commit by commit. The
[importing guide](/guides/importing/) covers it in full.

## Next

- [Connect the MCP server](/agents/mcp/), so the agent finds tokens and previews
  edits through typed tools.
- [Walkthrough: add a token with an agent](/agents/walkthrough/), a whole session
  with every command's output.
