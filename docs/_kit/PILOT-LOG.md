# Pilot log: blog app

Pilot project: `D:\Project\blog` (own git repo, kit 0.6.0 copied in, layout A single project). Fixes to the kit are made on the branch `pilot-blog` of the kit repository, then copied to the pilot when needed. Checklist: `docs/_kit/PILOT-CHECKLIST.md`.

Entry kinds: **gap** (kit says nothing), **conflict** (two files disagree), **friction** (too heavy, unclear), **skipped** (the agent ignored a rule), **bug** (a wrong path, name or instruction). Status: open, fixed (commit), accepted.

| # | Date | Stage | Kind | What happened / expected | Status |
|---|---|---|---|---|---|
| 1 | 2026-11-27 | Init | friction | Init asked approver and tie-breaker as separate micro-questions (Q3, Q3a), as a typed numbered menu. Expected: one confirmable settings bundle with defaults, interactive choice UI where the tool has one. | fixed: 9.3 settings bundle, AGENTS.md 2.2 |
| 2 | 2026-11-27 | Init | friction | A free-text answer (a name) was offered as a numbered menu with "help me decide". Free-text fields should be plain questions. | accepted: user keeps the full question format for every question |
| 3 | 2026-11-27 | Init | bug | The question example used a real personal name taken from context. Examples must be placeholders. | fixed: 9.1a placeholders rule |
| 4 | 2026-11-27 | all | gap | `rules/09-working-with-user.md` 9.1 prescribes a text menu and never mentions tool-native choice UIs (for example Claude Code's question tool). | fixed: new 9.1a |
| 5 | 2026-11-27 | Init | gap | Tool puku-cli is not in `rules/10-tool-setup.md`. The agent fell to "any other tool: none" and claimed puku "reads AGENTS.md directly" without a source; the user expected a puku-specific initialization. Expected: a discovery procedure for unlisted tools. | fixed, then superseded by 0.6.3 |
| 6 | 2026-11-27 | Init | friction | The agent asked "Generate any adapter files?" although the rule says none are needed. Expected: report in one line, no question. | fixed: rule 10 step 3 |
| 7 | 2026-11-27 | Init | bug | The "Tool adapters" row in `docs/PROJECT.md` was written with two cells (Notes column dropped). | fixed: rule 10 step 4 says keep the Notes column |
| 8 | 2026-11-27 | Init | gap | puku-cli's conventions unknown to the kit. | fixed: the kit no longer lists tools; each agent adapts to its own tool (rule 10, 0.6.3) |
| 9 | 2026-11-27 | Stage 1 | skipped/gap | The agent listed sibling folders outside the project (`blog-app`, an old Node project) and asked Q4 "what exists today" from them. No rule forbade reading outside the project; Situation is already answered at init. | fixed: rule 14.5, AGENTS.md item 9 (0.6.4) |
| 10 | 2026-11-27 | Stage 1 | gap/friction | The agent started a product interview without researching the product, asked obvious standard-behavior questions (for example one account per email address) and showed no recommendation. Expected: ask the long-term goal, offer research (user decides), ask only real choices, recommend from the goal. | fixed: V2a, rule 9.7, 9.1, interviewer, interview-technique, research-note template (0.6.5) |
| 11 | 2026-11-27 | Stage 1 | gap/skipped | Four vision notes were all created as N-001 (the stage guide wrote N-NNN for each), then the agent asked the user whether to renumber. An ID rule is not a user decision. | fixed: 5.1 one ID per file, Stage 1 outputs line (0.6.6) |
