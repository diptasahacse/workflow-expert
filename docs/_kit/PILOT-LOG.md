# Pilot log: blog app

Pilot project: `D:\Project\blog` (own git repo, kit 0.6.0 copied in, layout A single project). Fixes to the kit are made on the branch `pilot-blog` of the kit repository, then copied to the pilot when needed. Checklist: `docs/_kit/PILOT-CHECKLIST.md`.

Entry kinds: **gap** (kit says nothing), **conflict** (two files disagree), **friction** (too heavy, unclear), **skipped** (the agent ignored a rule), **bug** (a wrong path, name or instruction). Status: open, fixed (commit), accepted.

| # | Date | Stage | Kind | What happened / expected | Status |
|---|---|---|---|---|---|
| 1 | 2026-11-27 | Init | friction | Init asked approver and tie-breaker as separate micro-questions (Q3, Q3a), as a typed numbered menu. Expected: one confirmable settings bundle with defaults, interactive choice UI where the tool has one. | fixed: 9.3 settings bundle, AGENTS.md 2.2 |
| 2 | 2026-11-27 | Init | friction | A free-text answer (a name) was offered as a numbered menu with "help me decide". Free-text fields should be plain questions. | accepted: user keeps the full question format for every question |
| 3 | 2026-11-27 | Init | bug | The question example used a real personal name taken from context. Examples must be placeholders. | fixed: 9.1a placeholders rule |
| 4 | 2026-11-27 | all | gap | `rules/09-working-with-user.md` 9.1 prescribes a text menu and never mentions tool-native choice UIs (for example Claude Code's question tool). | fixed: new 9.1a |
| 5 | 2026-11-27 | Init | gap | Tool puku-cli is not in `rules/10-tool-setup.md`. The agent fell to "any other tool: none" and claimed puku "reads AGENTS.md directly" without a source; the user expected a puku-specific initialization. Expected: a discovery procedure for unlisted tools. | fixed: rule 10 "A tool that is not in the table" |
| 6 | 2026-11-27 | Init | friction | The agent asked "Generate any adapter files?" although the rule says none are needed. Expected: report in one line, no question. | fixed: rule 10 step 3 |
| 7 | 2026-11-27 | Init | bug | The "Tool adapters" row in `docs/PROJECT.md` was written with two cells (Notes column dropped). | fixed: rule 10 step 4 says keep the Notes column |
| 8 | 2026-11-27 | Init | gap | puku-cli's real conventions (instruction file, agent and skill folders) are unknown to the kit. | open: need facts from the user or the tool's docs |
