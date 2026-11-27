# 11. Maintaining the kit

### 11.1 Version
The kit version is in `docs/_kit/KIT-VERSION`; changes are in `docs/_kit/KIT-CHANGELOG.md`. A project records the version it uses in `docs/PROJECT.md`.

### 11.2 Upgrading the kit in a project
1. Read the kit changelog from your version to the new one.
2. Replace `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `stages/`, `rules/`, `agents/` (kit roles), `skills/kit/`, `docs/_kit/` (templates, project types, quickstart, glossary, FAQ, kit version and changelog). Then regenerate tool adapters (`rules/10-tool-setup.md`). In a multi-part project upgrade the workflow home only; pointer files in part repositories stay unchanged unless the changelog says otherwise. Never replace `docs/PROJECT.md`, `docs/INDEX.md`, `docs/HANDOFF.md`, the project's documents, or the project's own roles and skills.
3. For a major version, run the documentation audit (6.6) and fix differences through change requests.
4. Record the new version in `docs/PROJECT.md`; commit as `docs: upgrade workflow kit to <version>`.

### 11.3 Adding a project role or skill
Adding one is a decision; the decision names the stage that uses it. A role file has front matter (`name`, `description`, `stage`) and the sections Purpose, Inputs, Outputs, Skills, Never, Checklist, Report. A skill has front matter (`name`, `description`) and the sections When, Steps (or the guide body) and Worked example. Project skills go in `skills/project/`; they may add rules but never override `AGENTS.md`.

### 11.4 Tool entry files
`AGENTS.md` is the single workflow file and the name most tools auto-read. `CLAUDE.md` and `GEMINI.md` are one-line files that import it with `@AGENTS.md`. Which file a tool reads, and whether it follows imports, depends on the tool and its version: see `README.md`. If unsure, start each session with "Read AGENTS.md fully."
