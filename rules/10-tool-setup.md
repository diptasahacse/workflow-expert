# 10. Tool setup

The workflow is identical in every AI tool. Only the glue differs. The sources of truth are `AGENTS.md`, `agents/`, `skills/kit/` and `skills/project/`. Adapter files are **generated copies**: never edit them; regenerate them when a source changes or the kit is upgraded.

Tool behavior changes between versions. Everything below is marked **unverified** until you check it against the tool's current documentation; say so to the user.

## Procedure (run by the agent on the first session, see `AGENTS.md` 2.1)

1. Identify your tool. If unsure, ask the user.
2. Check `docs/PROJECT.md` row "Tool adapters". Listed with the current kit version: done, stop here.
3. Tell the user exactly which files you will create (from the table below) and wait for one "yes".
4. Create them. Write the tool name, kit version and file list in the "Tool adapters" row of `docs/PROJECT.md`.
5. Commit: `chore: set up <tool> adapter`.

## Adapters per tool

| Tool | Entry file (already in the kit) | Files the agent generates | Roles run as |
|---|---|---|---|
| Claude Code | `CLAUDE.md` (imports `AGENTS.md`) | `.claude/agents/<role>.md`, a copy of each `agents/<role>.md` (front matter `name` and `description` are already present); `.claude/skills/<name>/SKILL.md`, a copy of each skill in `skills/kit/` and `skills/project/` | separate sub-agents |
| Codex CLI and other tools that read `AGENTS.md` | `AGENTS.md` (the workflow itself) | none | separate fresh passes |
| Gemini CLI | `GEMINI.md` | none | separate fresh passes |
| Cursor | none | `.cursor/rules/workflow.mdc` containing: "Read AGENTS.md fully and follow it." (always-apply rule) | separate fresh passes |
| GitHub Copilot | none | `.github/copilot-instructions.md` containing: "Read AGENTS.md fully and follow it." | separate fresh passes |
| Any other tool | none | none | separate fresh passes; start each session with "Read AGENTS.md fully." |

## Rules

- Generating an adapter is a setup action, not a project decision, but still needs the user's "yes" once.
- Never add hooks, MCP servers or permissions during setup. Those need a decision (`rules/07-rules.md` 7.2, 7.3); hook examples are in `hooks/`.
- Multi-part projects: run the setup once in the workflow home and once in each part repository you work in; a part repository's adapters are generated from the workflow home's `agents/` and `skills/` (`rules/13-multi-part.md` 13.5).
- When a project skill is added at Stage 3 or a role changes, regenerate the copies and commit them with that change.
- If the tool cannot run separate agents, say so once: roles run as fresh passes, which is weaker isolation (`rules/12-known-limitations.md`).
