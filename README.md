# Workflow kit

A plain-file development workflow that makes any AI coding agent work like a careful engineer: understand the idea fully, write testable requirements, plan with you, fix the contracts, write tests first, review risks, split the work into small tasks, then build and verify. The agent asks before every consequential choice, never approves its own work, and ties everything back to the documents it came from.

- **For:** anyone building with an AI agent, solo or in a team, on any kind of project (web, mobile, command-line, library, data, embedded, ML, game, desktop, infrastructure, documentation).
- **What it is:** markdown files only. No program to install. The agent reads `AGENTS.md` and follows it.
- **Version:** see `docs/_kit/KIT-VERSION` and `docs/_kit/KIT-CHANGELOG.md`.
- **Check it on a real project:** `docs/_kit/PILOT-CHECKLIST.md`.

## Folder map

```
AGENTS.md             the router (auto-read by most tools): rules that always apply, stage/role/skill map, where everything is
CLAUDE.md GEMINI.md   entry files: import AGENTS.md with @AGENTS.md
stages/               one guide per stage (read only when working in that stage)
rules/                cross-stage rules: documents, approval and change, safety, lanes, user dialogue, tool setup, multi-part projects
agents/               19 role files (interviewer, plan-author, implementer, reviewers, ...)
skills/kit/           9 how-to guides (interviewing, decisions, requirements, tests, ...)
skills/project/       stack skills generated at Stage 3 for your chosen technology
hooks/                optional example hooks (one tool, unverified)
docs/
  PROJECT.md          your project settings: edit first
  INDEX.md            route map + every document, its status, approval and progress
  HANDOFF.md          where work stopped (updated on pause)
  INBOX.md            ideas not yet ready for a vision
  features/ design/ _archive/   living feature docs; design assets; closed documents
  _kit/               kit material: templates/, project-types/, QUICKSTART, GLOSSARY, FAQ, version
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

1. Copy into the project root: `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `stages/`, `rules/`, `agents/`, `skills/`, `docs/` (all of it). Optional: `hooks/`. You may delete `docs/scenarios/tiny-vision.md` (the worked example).
2. Edit `docs/PROJECT.md`: project name, new or existing project, interview language and document language (for example Bengali and English), approvers and tie-breaker, tech preferences, licence policy.
3. Keep `docs/INDEX.md` empty (delete the example row comment if you like). The agent also runs a first-session init (`AGENTS.md` 2.2) that asks for these settings and creates the missing folders, so steps 2 and 3 can be done in the conversation.
4. Optional: install a hook from `hooks/` after checking it against your tool's current documentation.
5. Commit: `docs: add workflow kit <version>`.
6. Open your AI tool in the project and say:
   > Read AGENTS.md fully. Run the "where are we?" procedure. My idea is: <your idea in your own words>.

For an existing codebase, set "Situation: existing project" in `docs/PROJECT.md` and say instead: "This is an existing project. Run Stage 0 Adopt for the area my next change touches: <describe the change>." The agent surveys the code read-only, records what it finds as hypotheses you confirm, and documents only that area; it never rewrites your code or your own agent instruction files. Then read `docs/_kit/QUICKSTART.md`.

## Tool entry files

| Tool | Entry file | Status |
|---|---|---|
| Claude Code | `CLAUDE.md` (imports `AGENTS.md` via `@AGENTS.md`) | Import syntax used by the kit author; verify against your tool's current docs. |
| Gemini CLI | `GEMINI.md` (same import) | Verify against your tool's current docs. |
| Codex CLI, Cursor, Copilot and other tools that read `AGENTS.md` | `AGENTS.md` (the workflow itself) | Verify against your tool's current docs. |
| Tools that do not read `AGENTS.md` | Point the tool's project-instruction setting at `AGENTS.md`, or start each session with "Read AGENTS.md fully." | Verify against your tool's current docs. |

On the first session the agent proposes the tool-specific files it needs (for example `.claude/agents/` for Claude Code) and creates them after your one "yes": see `rules/10-tool-setup.md`. Whatever the tool, the first-session sentence above always works.

## Many parts or repositories

One workflow runs a single project, a monorepo with several parts, or a product whose services and apps live in separate repositories. Record a **parts list** in `docs/PROJECT.md`; keep one **workflow home** that holds the kit and all design documents; give separate part repositories a short pointer `AGENTS.md` (template `docs/_kit/templates/part-repo-pointer.md`). Tasks carry a `part`, contracts a `provider` and `consumers`, and tasks are ordered producer first. Details, three layouts and the cross-repo commit routine: `rules/13-multi-part.md`.

## Upgrading and extending

- Upgrade: `rules/11-kit-maintenance.md` 11.2 (replace kit files, keep your settings and documents).
- Add a project role or skill: `rules/11-kit-maintenance.md` 11.3.

## Limitations

- Rules are enforced by instructions, your reviews, the agent's self-check and the documentation audit; no program checks them.
- Approval is recorded from the conversation; it is not a signature.
- Hooks are unverified examples for one tool.
- The kit has not yet been run end to end on a real project. See `rules/12-known-limitations.md`.
