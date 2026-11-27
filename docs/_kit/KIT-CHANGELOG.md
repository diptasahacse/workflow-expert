# Kit changelog

Changes to the workflow kit itself, not to your project. The current version is in `docs/_kit/KIT-VERSION`.
Versioning: **major** when a stage, status, ID prefix, front matter field or rule changes meaning; **minor** for new guidance or files; **patch** for wording.

## 0.6.6 (2026-11-27)
- Every file takes its own ID: `rules/05-documents.md` 5.1 and the Stage 1 outputs now say the vision notes are N-001, N-002, ... and never share one number (the pilot agent gave four notes N-001 and asked the user how to handle it). Pilot entry 11.

## 0.6.5 (2026-11-27)
- Stage 1 gets step V2a: ask the long-term goal first, offer research (user decides), write a research note (new template `research-note.md`, `N-NNN-research-<slug>.md`); standard behavior becomes sourced assumptions confirmed in one bundle instead of interview questions. New `rules/09-working-with-user.md` 9.7 (ask only real choices that matter to the goal); every recommendation must be tied to the long-term goal or research and appear in the question text. Vision template gains "Long-term goal". Interviewer role and interview-technique skill updated. Pilot entry 10.

## 0.6.4 (2026-11-27)
- New `rules/14-reading-budget.md` 14.5: stay inside the project folder; never browse sibling or parent folders to infer context; ask the user for any outside path first. Pilot entry 9.

## 0.6.3 (2026-11-27)
- `rules/10-tool-setup.md` no longer lists tools or their conventions. Every agent knows its own tool: it prepares itself (entry file, agents, skills) in that tool's way, asks one "yes" only if files are needed, never guesses an unsure convention. Replaces the table and the unlisted-tool discovery of 0.6.2.

## 0.6.2 (2026-11-27)
Pilot fixes (`docs/_kit/PILOT-LOG.md` 5-7): `rules/10-tool-setup.md` gains "A tool that is not in the table" (discover instruction file, agent and skill locations from the tool's documentation, cite sources, mark unverified, then propose); a tool that needs no files is reported in one line without a question; the Notes column of the "Tool adapters" row is kept. `AGENTS.md` 2.1 updated.

## 0.6.1 (2026-11-27)
Pilot fixes (`docs/_kit/PILOT-LOG.md`):
- `rules/09-working-with-user.md`: new 9.1a (use the tool's choice picker when it has one; examples are placeholders, never personal data from context) and a settings-bundle rule in 9.3; init in `AGENTS.md` 2.2 asks all settings as one bundle with recommended values.

## 0.6.0 (2026-11-27)
Gap-audit decisions:
- Living feature documents: `docs/features/` with `F-` IDs, template `feature.md`, status `active` or `retired`, updated by tasks, checked by `doc-sync`.
- `docs/design/` for design assets and an external-links index; `docs/INBOX.md` for ideas not yet ready for a vision.
- New lanes in `rules/08-size-validation-lanes.md`: editorial fix (with `docs/changes/EDITORIAL-LOG.md`), prototype, retirement.
- Roadmap light: optional slice `target_date` and S/M/L size, optional task `size`, set by the user only.
- User documentation is handled as requirements and tasks; Stage 1 asks what users must be taught.
- The walking skeleton includes the build, test and deploy-to-test pipeline (Stages 3, 7, 8).
- Index scaling and archiving (`rules/05-documents.md` 5.5, 5.6, `docs/_archive/`); new `rules/14-reading-budget.md`.
- First-session init procedure (`AGENTS.md` 2.2); waiting-on-user and context-filling rules (3.3); pointer-path check in setup (2.1).
- Reviewer logging: "Review rounds" table in document templates and a zero-finding check (rule 8.2).
- Stage 0 area addenda (new `P-` documents instead of editing the baseline plan); audit and `doc-sync` checks for baseline, feature, editorial and archive items.
- `docs/_kit/PILOT-CHECKLIST.md`.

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
