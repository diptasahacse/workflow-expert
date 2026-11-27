# 10. Tool setup

The workflow is identical in every AI tool. The kit does not list tools or their conventions. **You, the agent, know the tool you run in**: set yourself up the way that tool expects. The sources of truth are `AGENTS.md`, `agents/`, `skills/kit/` and `skills/project/`. Anything you generate for your tool is a **copy** of those sources: never edit the copy; regenerate it when a source changes or the kit is upgraded.

## Procedure (run by the agent on the first session, see `AGENTS.md` 2.1)

1. Identify your tool. If unsure, ask the user.
2. Check `docs/PROJECT.md` row "Tool adapters". Your tool listed with the current kit version: done, stop here.
3. Work out, from your own tool's conventions, what it needs so that it behaves as the kit describes:
   - **Instruction entry:** does your tool already load `AGENTS.md`? If not, what entry file does it use? Create it with one line: read `AGENTS.md` fully and follow it (or an import, if your tool supports imports).
   - **Roles:** if your tool supports custom agents or sub-agents, convert each `agents/<role>.md` into your tool's agent format and location. If not, run roles as separate fresh passes.
   - **Skills:** if your tool supports skills, commands or prompts, convert each `skills/kit/*` and `skills/project/*` into your tool's format and location. If not, read the skill file when you need it.
4. If you need to create files, tell the user which, in one short list, and wait for one "yes". If you need none, say so in one line and do not ask.
5. Create them. Write the tool name, kit version and file list in the "Tool adapters" row of `docs/PROJECT.md` (keep its Notes column), and commit: `chore: set up <tool> adapter`.

If you are not sure of a convention (file name, folder, format), do not guess: check your tool's own documentation, or ask the user. A wrong adapter is worse than none. If you still cannot confirm it, generate nothing, run roles as fresh passes, and say why in the Notes column.

## Rules

- Generating files for your tool is a setup action, not a project decision, but it needs the user's "yes" once.
- Never add hooks, MCP servers or permissions during setup. Those need a decision (`rules/07-rules.md` 7.2, 7.3); hook examples are in `hooks/`.
- Do not create files the tool does not need. Never duplicate `AGENTS.md` content into another file; point to it.
- Multi-part projects: run the setup once in the workflow home and once in each part repository you work in; a part repository's files are generated from the workflow home's `agents/` and `skills/` (`rules/13-multi-part.md` 13.5).
- When a project skill is added at Stage 3 or a role changes, regenerate the copies and commit them with that change.
- If your tool cannot run separate agents, say so once: roles run as fresh passes, which is weaker isolation (`rules/12-known-limitations.md`).
