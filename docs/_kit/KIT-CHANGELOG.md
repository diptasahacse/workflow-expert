# Kit changelog

Changes to the workflow kit itself, not to your project. The current version is in `docs/_kit/KIT-VERSION`.
Versioning: **major** when a stage, status, ID prefix, front matter field or rule changes meaning; **minor** for new guidance or files; **patch** for wording.

## 0.5.0 (2026-11-27)
- New `rules/13-multi-part.md`: one workflow for a single project, a monorepo of several parts, or a workflow home plus separate part repositories. Parts list in `docs/PROJECT.md` (new `Layout` and `Parts` rows), `part` field on tasks, `provider` and `consumers` on contracts, `part:path` in baseline `covers`, producer-first task order, two-commit task bookkeeping across repositories, end-to-end checks in the workflow home, reserved root names, doc-sync checks.
- New template `docs/_kit/templates/part-repo-pointer.md` for part repositories; `AGENTS.md` 3.1 step 0 follows a pointer file to the workflow home.
- Multi-part notes added to Stages 3, 4, 7, 9 and 10, the `implementer` and `doc-sync` roles, tool setup, quickstart, project types and README.

## 0.4.0 (2026-11-27)
- New Stage 0 Adopt (`stages/00-adopt.md`): bring an existing project under the workflow incrementally, one area at a time (read-only survey, baseline decisions, scoped area, baseline vision/requirements/contracts as hypotheses with confidence, test mapping and characterization tests, known debt). Next-step table and stage map in `AGENTS.md` route to it.
- Front matter for baseline documents (`baseline`, `confidence`, `covers`) and the INDEX progress value `adopted`.
- The brownfield section of `docs/_kit/project-types/README.md` now points to Stage 0.

## 0.3.0 (2026-11-27)
- AGENTS.md is now a short router (rules that always apply, stage/role/skill map, where-are-we procedure, section index, folder map). Detail moved out, text unchanged: `stages/01-...10-*.md` (one guide per stage) and `rules/` (documents, approval and change, rules, size and lanes, working with the user, kit maintenance, known limitations). Section numbers are unchanged.
- New `rules/10-tool-setup.md`: automatic, confirmed tool adapter setup on the first session (Claude Code, Codex, Gemini, Cursor, Copilot); `docs/PROJECT.md` gains a "Tool adapters" row.
- Skills split: `skills/kit/` (fixed) and `skills/project/` (stack skills generated at Stage 3).
- Kit material moved to `docs/_kit/` (templates, project-types, design-history, QUICKSTART, GLOSSARY, FAQ, KIT-VERSION, KIT-CHANGELOG). `docs/` root keeps only PROJECT, INDEX, HANDOFF and the document folders.
- `docs/INDEX.md` gains a "where things live" route map above the document list.
- Removed `docs/_kit/design-history/` (old design spec and gap audit; kept in git history) and `mcps/` (generic suggestions; the dependency rule 7.3 already covers MCP servers).

## 0.2.0 (2026-11-27)
- Removed leftovers of the dropped program-based approach; design history moved to `docs/_kit/design-history/`.
- Added `docs/PROJECT.md` (project settings), `docs/_kit/project-types/`, `docs/_kit/QUICKSTART.md`, `docs/_kit/GLOSSARY.md`, `docs/_kit/FAQ.md`, `docs/HANDOFF.md`, `docs/_kit/templates/upstream-issue.md`.
- AGENTS.md: operating summary; one template for all ten stages (inputs, outputs, light mode, bounce-back, example); "where are we?" procedure; documentation audit; ID reservation; team approval; safety and collaboration rules; kit maintenance.
- Gap audit: `docs/_kit/design-history/gap-audit-2026-11-27.md`.

## 0.1.0 (2026-11-26)
- First plain file-based kit: AGENTS.md, 19 roles, 9 skills, templates, example hooks.
