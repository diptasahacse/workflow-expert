# Stage 1 Vision

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Understand what the user wants, why, for whom and under which constraints, completely, before anything is planned. Nothing is built.

**Inputs.** The user's idea; `docs/INDEX.md`; existing visions; `docs/PROJECT.md`.

**Steps.**
1. **V1 Intake.** Write the idea in the user's own words in the interview log. Read `docs/INBOX.md`: pull in related items and mark them used.
2. **V2 Match.** Propose "extend an existing vision" or "new vision", with candidates and a recommendation. The user confirms before you edit anything. An approved vision changes only through the change flow. A large idea may be split into several visions (parts or modules); propose the split as a decision.
3. **V3 Interview.** Build a coverage checklist for this idea: users, goals, non-goals, anti-goals, edge cases, constraints (budget, time, platforms, regulations), success measures, what users must be taught or told (onboarding, help, guides), prior art, current state (existing system or process). Ask in small topic batches; show progress after each batch; end with "anything to add?".
4. **V4 Understanding.** Mix question types (why, scenario, contrast, failure, edge case, trade-off, prior art). After each topic restate your understanding and ask if it is right. Keep the assumption ledger. Check answers against earlier answers and existing visions; raise contradictions. Build a case matrix (who does what in which situation).
5. **V5 Release note and FAQ** (full mode). Write "what users will see": a short release note and the questions users would ask.
6. **V6 Reverse test.** Write example scenarios from your understanding, including near-miss and "must NOT happen" ones. The user accepts or rejects each. A rejection means your understanding is wrong: back to V3.
7. **V7 Validation.** Show the reviewer list, then run the reviewers (8.2). For data, security or UX concerns, run `vision-reviewer-architecture` again with that lens named.
8. **V8 Exit gate.** Spot-check a few interview-log entries with the user. Check "Done when". Ask for approval.

Rules: a vision states what, why, who and constraints only. Technology choices go in `parked_for_plan`. A small read-only feasibility check is allowed and logged. Every "not applicable" states its reason and is confirmed by the user.

**Outputs.**
- `docs/visions/V-NNN-<slug>.md` (template `vision.md`)
- `docs/visions/N-NNN-interview-log-<slug>.md` (`interview-log.md`), `N-NNN-assumptions-<slug>.md` (`assumptions.md`), `N-NNN-open-items-<slug>.md` (`open-items.md`)
- `docs/visions/N-NNN-release-note-<slug>.md` (full mode; outline from the vision template's "What users will see")
- `docs/scenarios/S-NNN-<slug>.md` (`scenario.md`); decisions in `docs/decisions/`

**Done when.**
- [ ] Coverage checklist complete; every "not applicable" confirmed.
- [ ] Every assumption confirmed, corrected or turned into a decision.
- [ ] Every scenario accepted; open items empty; `parked_for_plan` lists every deferred technology choice.
- [ ] Last validation round clean; user approved; INDEX updated; committed.

**Light mode.** Short vision, smaller checklist, no release note, one validation round.

**Agents and skills.** `interviewer` (author); `impact-analyst`, `vision-reviewer-architecture` (reviewers, full mode). Skills: `interview-technique`, `decision-brief`, `bounce-back`.

**Bounce-back.** None upstream. If the idea conflicts with an approved vision, use the change flow on that vision.

**Example.** "Shared family shopping list" becomes `V-001` with users (family members), a non-goal (no price comparison), a success measure ("the weekly shop needs no phone calls"), and scenario `S-002` "an item bought by one member disappears for all within 5 seconds".
