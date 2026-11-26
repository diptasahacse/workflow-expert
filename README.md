# Workflow kit

A plain-file development workflow that makes any AI coding agent work like a careful engineer: understand the idea fully, write testable requirements, plan with you, fix the contracts, write tests first, review risks, split the work into small tasks, then build and verify. The agent asks before every consequential choice, never approves its own work, and ties everything back to the documents it came from.

- **For:** anyone building with an AI agent, solo or in a team, on any kind of project (web, mobile, command-line, library, data, embedded, ML, game, desktop, infrastructure, documentation).
- **What it is:** markdown files only. No program to install. The agent reads `AGENT.md` and follows it.
- **Version:** see `docs/_kit/KIT-VERSION` and `docs/_kit/KIT-CHANGELOG.md`.

## Folder map

```
AGENT.md              the router: rules that always apply, stage/role/skill map, where everything is
CLAUDE.md GEMINI.md   entry files: import AGENT.md with @AGENT.md
AGENTS.md             entry file for tools that read AGENTS.md
stages/               one guide per stage (read only when working in that stage)
rules/                cross-stage rules: documents, approval and change, safety, lanes, user dialogue, tool setup
agents/               19 role files (interviewer, plan-author, implementer, reviewers, ...)
skills/kit/           9 how-to guides (interviewing, decisions, requirements, tests, ...)
skills/project/       stack skills generated at Stage 3 for your chosen technology
hooks/                optional example hooks (one tool, unverified)
mcps/                 optional MCP capability suggestions
docs/
  PROJECT.md          your project settings: edit first
  INDEX.md            route map + every document, its status, approval and progress
  HANDOFF.md          where work stopped (updated on pause)
  _kit/               kit material: templates/, project-types/, design-history/, QUICKSTART, GLOSSARY, FAQ, version
  visions/ requirements/ plans/ decisions/ contracts/ tests/ risks/
  tasks/ scenarios/ changes/ evidence/      your project's documents
```

## How it works

```
 you: idea --> 1 Vision --> 2 Requirements --> 3 Plan --> 4 Contracts --> 5 Test design
                                                                              |
     +------------------------------------------------------------------------+
     v
 6 Risk review --> 7 Tasks --> 8 Readiness gate --> 9 Implementation --> 10 Verify and sync
     ^                                                    |
     +-------- upstream issue / change request <----------+

 every stage: agent asks -> you decide -> agent writes -> reviewers check -> you approve -> commit
```

The documents in `docs/` are the state. Any agent in any tool can find where the project stands by reading `docs/INDEX.md` and the document statuses.

## Set up in a project

1. Copy into the project root: `AGENT.md`, `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `stages/`, `rules/`, `agents/`, `skills/`, `docs/` (all of it). Optional: `hooks/`, `mcps/`. You may delete `docs/_kit/design-history/` and `docs/scenarios/tiny-vision.md` (the worked example).
2. Edit `docs/PROJECT.md`: project name, new or existing project, interview language and document language (for example Bengali and English), approvers and tie-breaker, tech preferences, licence policy.
3. Keep `docs/INDEX.md` empty (delete the example row comment if you like).
4. Optional: install a hook from `hooks/` after checking it against your tool's current documentation.
5. Commit: `docs: add workflow kit <version>`.
6. Open your AI tool in the project and say:
   > Read AGENT.md fully. Run the "where are we?" procedure. My idea is: <your idea in your own words>.

For an existing codebase, add: "This is an existing project; start by recording the current stack and behavior as baseline decisions." Then read `docs/_kit/QUICKSTART.md`.

## Tool entry files

| Tool | Entry file | Status |
|---|---|---|
| Claude Code | `CLAUDE.md` (imports `AGENT.md` via `@AGENT.md`) | Import syntax used by the kit author; verify against your tool's current docs. |
| Gemini CLI | `GEMINI.md` (same import) | Verify against your tool's current docs. |
| Codex CLI and other tools that read `AGENTS.md` | `AGENTS.md` (asks the agent to read `AGENT.md`) | Verify against your tool's current docs. |
| Cursor, GitHub Copilot, others | Point the tool's project-instruction setting at `AGENT.md`, or start each session with "Read AGENT.md fully." | Verify against your tool's current docs. |

On the first session the agent proposes the tool-specific files it needs (for example `.claude/agents/` for Claude Code) and creates them after your one "yes": see `rules/10-tool-setup.md`. Whatever the tool, the first-session sentence above always works.

## Upgrading and extending

- Upgrade: `rules/11-kit-maintenance.md` 11.2 (replace kit files, keep your settings and documents).
- Add a project role or skill: `rules/11-kit-maintenance.md` 11.3.

## Limitations

- Rules are enforced by instructions, your reviews, the agent's self-check and the documentation audit; no program checks them.
- Approval is recorded from the conversation; it is not a signature.
- Hooks are unverified examples for one tool.
- The kit has not yet been run end to end on a real project. See `rules/12-known-limitations.md` and `docs/_kit/design-history/gap-audit-2026-11-27.md`.
