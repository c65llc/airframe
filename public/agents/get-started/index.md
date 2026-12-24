---
title: "Get started with your agent"
description: "Set up Claude Code, Codex, Cursor, Copilot, Gemini or Aider to style with your design tokens instead of hard-coded values, and to add tokens that pass every check, in ten minutes. Install the command, the skills and the MCP server, then ask for a first change."
---

# Get started with your agent

Airframe is built to be read and edited by coding agents as well as by
people. An agent that knows Airframe styles with the role token instead of a
hex value it guessed, checks a file is allowed to read a token before it uses
it, and adds new tokens in the right tier with a value for every mode.
`airframe lint` checks every change it makes, contrast included, before you
see it.

This page sets that up from nothing in about ten minutes. The pages after it
go deeper into each part:

| Page | What it covers |
| --- | --- |
| [The command line for agents](/agents/command-line/) | Installing `airframe`, and the commands, JSON output and exit codes an agent relies on. |
| [Install and use the skills](/agents/skills/) | The four skills, installing them for each agent, the hooks, and prompts that use each skill. |
| [Connect the MCP server](/agents/mcp/) | Typed tools for finding and editing tokens, set up for each agent, and the preview-then-write cycle. |
| [Walkthrough: add a token with an agent](/agents/walkthrough/) | A whole session: a new colour that fails contrast in dark mode, the fix, and the build. |

## Three ways an agent can use Airframe

- **The command and the skills.** The agent runs `airframe` in a terminal,
  as you would. The skills are short runbooks: how to find the token for a
  role, which tier a new token belongs in, and which commands to run after
  an edit. This works with every agent that can run commands.
- **The MCP server.** `airframe mcp` gives the agent typed tools
  (`airframe_find`, `airframe_can_read`, `airframe_token_set` and more), so it
  asks "which token is the danger colour?" instead of grepping token files,
  and previews each edit as a diff before it writes. Use it with the skills,
  which tell the agent when to call each tool.
- **The agent panel in the app.** The web and desktop apps have an Agent
  panel that edits the open project through the same tools. The
  [agent panel guide](/guides/agent-panel/) covers it; the rest of this
  section is about agents that work in your repository.

## 1. Install the command

The quickest way is the desktop app: [download it](https://airframe.uijig.com/#download),
open it, and choose **Install Command Line Tools…** from the **Airframe**
menu on macOS or the **Help** menu on Windows and Linux. With Go 1.27 or
later you can instead run:

```text
go install github.com/c65llc/airframe/cmd/airframe@latest
```

Open a new terminal and check that it runs:

```bash
airframe version
```

The agent runs the same `airframe` you do, so it must be on the `PATH` the
agent sees. If your agent runs inside an editor, restart the editor after
installing. [The command line for agents](/agents/command-line/) lists the other
ways to install it.

## 2. Open a project

Work in a repository that has an `airframe.yaml`. To try this on a new one,
make an empty folder and run:

```console
$ airframe init
airframe.yaml
design-system/invariants.yaml
design-system/themes/dark.tokens.json
design-system/tokens/component.tokens.json
design-system/tokens/primitive.tokens.json
design-system/tokens/semantic.tokens.json
wrote design-system/generated/css/tokens.css
wrote design-system/generated/json/tokens.json
```

`init` writes a starter design system (primitive, semantic and component
tokens, a dark theme, and the invariants lint holds them to) and builds it to
CSS and JSON.

## 3. Install the skills

```console
$ airframe skills install
agents: claude-code (detected)
wrote .claude/skills/airframe-add-token/SKILL.md
wrote .claude/skills/airframe-adopt/SKILL.md
wrote .claude/skills/airframe-component/SKILL.md
wrote .claude/skills/airframe/SKILL.md
4 written, 0 unchanged, 0 staged
```

Airframe looks at the project root to see which agents you use: a `.claude/`
folder means Claude Code, `AGENTS.md` means Codex, `.cursor/` means Cursor,
and so on. If nothing is detected, name the agent: `--agent claude-code`,
`codex`, `cursor`, `copilot`, `gemini` or `aider`. Commit the installed files
and `.airframe/skills.lock.json`, so everyone who clones the repository gets
the same skills.

## 4. Connect the MCP server

Print the configuration for your agent:

```console
$ airframe skills mcp claude-code
{
  "mcpServers": {
    "airframe": {
      "type": "stdio",
      "command": "airframe",
      "args": [
        "mcp"
      ]
    }
  }
}
Merge this into .mcp.json at the project root (shared) or add it with claude mcp add; airframe never edits it. CI and unattended agents must use --read-only.
```

Save the JSON as `.mcp.json` at the project root (merge it in if the file
already exists), then restart the agent. Claude Code asks once whether to
trust the project's server; say yes. For Cursor, Copilot, Gemini and Codex,
run the same command with their name: it prints their format and says which
file it goes in.

## 5. Add the check after every edit (Claude Code)

The skills already tell the agent to run `airframe fmt`, `airframe build`
and `airframe lint` after each edit. With Claude Code, a hook makes it
automatic:

```bash
airframe skills hooks claude-code
```

Merge what it prints into `.claude/settings.json`. After every edit to a
token file, Claude Code then runs `airframe hook claude-code`, and if lint
finds a problem the agent is told and fixes it before it carries on. The
[skills page](/agents/skills/#check-every-edit) shows the check for other agents
and for git.

## 6. Ask for a change

Start your agent in the project and ask in plain words. For example:

> Add a danger colour for destructive actions like Delete. It must be
> readable on the surface colour in light and dark.

With the skills installed, the agent picks up `airframe-add-token`: it
checks no token already plays the role (`airframe find danger`), adds
primitives and a semantic `danger` token with a dark value, declares a
contrast invariant, builds, and fixes what lint finds. Then try:

> Style the Delete button in `web/src/NoteMenu.css` with it.

The `airframe` skill makes the agent use `var(--danger)` rather than a hex
value, after checking the file may read a semantic token. The
[walkthrough](/agents/walkthrough/) follows the first request step by step,
including the dark-mode contrast failure the agent meets and how it fixes it.

## What to read next

- [Install and use the skills](/agents/skills/), for every agent and the prompts
  that use each skill.
- [Connect the MCP server](/agents/mcp/), for the typed tools and read-only mode
  for CI.
- [Working with coding agents](/guides/agents/), the full reference for
  skills, hooks, every MCP tool and upgrades.
- [UI Jig with agents](https://uijig.com/walkthroughs/agents-setup/), to set
  up Airframe, Starboard and Gantry together.
