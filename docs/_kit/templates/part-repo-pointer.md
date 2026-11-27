<!-- Template for a part repository in layout C (rules/13-multi-part.md 13.5).
Copy to the root of the part repo as AGENTS.md. Also create CLAUDE.md and GEMINI.md containing:
  @AGENTS.md
Fill in the values in <angle brackets>, then delete this comment. -->
# Agent instructions (part repository)

This repository is one **part** of a larger product. The workflow, the design documents, the task list and the evidence live in the **workflow home**, not here.

- **Part name:** `<shop-api>`
- **Workflow home (relative path):** `<../shop-platform>`
- **Code location in this repo:** `<src/>` (tests: `<tests/>`), decided at Stage 3 in `<D-NNN>`
- **Stack skills to load** (in the workflow home): `<skills/project/node-service/SKILL.md>`

Do this at the start of every session:

1. Check that `<../shop-platform>/AGENTS.md` and `<../shop-platform>/docs/INDEX.md` exist. If not, stop and ask the user for the path. Never guess one.
2. Read `<../shop-platform>/AGENTS.md` fully, then its `docs/PROJECT.md`, `docs/HANDOFF.md` and `docs/INDEX.md`, and follow the workflow from there.
3. Work only on tasks in the workflow home whose `part` is `<shop-api>`.
4. Never create or edit design documents (visions, requirements, plans, decisions, contracts, tests, risks, tasks) in this repo. Raise upstream issues, change requests and decisions in the workflow home.
5. Commit messages here: `<type>(TK-NNN): <summary>`, with requirement and decision IDs in the body. One finished task is one commit. After it, record the commit hash in the workflow home (`rules/13-multi-part.md` 13.6).
6. Hard rules from the workflow apply here too: no silent decisions, only the user approves, locked tests are never weakened, no secrets or personal data in files, no destructive or production action without the user's explicit "yes".

<!-- Project-specific notes for this repo go below this line. -->
