# Workflow kit

A set of plain markdown files that make any AI coding tool (Claude Code, Codex CLI, Gemini CLI, Cursor, GitHub Copilot and others) follow a careful software process: understand the idea fully, write requirements, plan, fix the contracts, design tests, review risks, break work into tasks, then build and verify. The agent asks you before every consequential choice and never approves its own work. Everything it writes points back to the documents it came from.

There is no program to install or run. The AI tool reads `AGENT.md` and follows it.

## What is in it

```
AGENT.md        the whole workflow: stages, documents, rules (the one main file)
CLAUDE.md       entry file for Claude Code; imports AGENT.md
GEMINI.md       entry file for Gemini CLI; imports AGENT.md
AGENTS.md       entry file for tools that read AGENTS.md; says "read AGENT.md"
agents/         one file per agent role (interviewer, plan-author, code-reviewer, ...)
skills/         how-to guides the roles use (interview technique, decision brief, ...)
hooks/          optional example hooks (one tool), e.g. block edits to approved docs
mcps/           optional suggestions for MCP servers by purpose
docs/           where your project's documents go; _templates/ to copy from; INDEX.md
```

## Set up in a project

1. Copy everything except `docs/superpowers/` into your project's root folder.
2. Keep the tool entry files you need (`CLAUDE.md`, `GEMINI.md`, `AGENTS.md`). They all point to `AGENT.md`.
3. Optional: adapt a hook from `hooks/` and pick MCP servers from `mcps/`.
4. Commit.

## Use it

Open your AI tool in the project and say your idea, for example "I want a shared shopping list for my family". The agent reads `AGENT.md`, checks `docs/INDEX.md` to see where the project is, and starts or continues the right stage. It asks questions with numbered options, a recommendation, a free-text option and "help me decide". Answer in any language.

To see a full example of what should happen, read `docs/scenarios/tiny-vision.md`. You can also use it to test a new tool: follow the script and see whether the agent behaves as expected.

## How approval works

A document is approved only when you say so in the conversation, for example "I approve V-001". The agent then sets `status: approved` and writes who approved, when, and your words. Approved documents are never edited; changes go through a change request in `docs/changes/`. Review what the agent shows you before you approve; your approval is the control.

## Honest limitations

- **Nothing enforces the rules automatically.** They are instructions. An agent can ignore them; you catch that by reviewing each stage and each commit.
- **Hooks are optional examples** for one tool and were not verified against that tool's current documentation. Test before relying on them.
- **Tool entry files:** `CLAUDE.md` and `GEMINI.md` use an `@AGENT.md` import line. Support for that import in tools other than Claude Code was not verified, so `AGENTS.md` uses a plain sentence instead. If your tool does not load `AGENT.md`, tell it at the start of the session: "Read AGENT.md and follow it."
- **Unproven content.** The stages, roles and skills come from the design spec in `docs/superpowers/` and have not yet been used on a real project.
