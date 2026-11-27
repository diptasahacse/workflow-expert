# Pilot log: blog app

Pilot project: `D:\Project\blog` (own git repo, kit 0.6.0 copied in, layout A single project). Fixes to the kit are made on the branch `pilot-blog` of the kit repository, then copied to the pilot when needed. Checklist: `docs/_kit/PILOT-CHECKLIST.md`.

Entry kinds: **gap** (kit says nothing), **conflict** (two files disagree), **friction** (too heavy, unclear), **skipped** (the agent ignored a rule), **bug** (a wrong path, name or instruction). Status: open, fixed (commit), accepted.

| # | Date | Stage | Kind | What happened / expected | Status |
|---|---|---|---|---|---|
| 1 | 2026-11-27 | Init | friction | Init asked approver and tie-breaker as separate micro-questions (Q3, Q3a), as a typed numbered menu. Expected: one confirmable settings bundle with defaults, interactive choice UI where the tool has one. | fixed: 9.3 settings bundle, AGENTS.md 2.2 |
| 2 | 2026-11-27 | Init | friction | A free-text answer (a name) was offered as a numbered menu with "help me decide". Free-text fields should be plain questions. | accepted: user keeps the full question format for every question |
| 3 | 2026-11-27 | Init | bug | The question example used a real personal name taken from context. Examples must be placeholders. | fixed: 9.1a placeholders rule |
| 4 | 2026-11-27 | all | gap | `rules/09-working-with-user.md` 9.1 prescribes a text menu and never mentions tool-native choice UIs (for example Claude Code's question tool). | fixed: new 9.1a |
