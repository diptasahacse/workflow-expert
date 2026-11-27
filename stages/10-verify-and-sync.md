# Stage 10 Verify and sync

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Prove the slice works, bring documents in line with the code, release, and learn.

**Inputs.** All `done` tasks of the slice; locked tests; quality checks; the risk register; the plan's release decisions.

**Steps.**
1. **Full run:** locked tests; quality checks against the load profile and thresholds; mutation checks where supported; security checks (static analysis, dependency and licence scan, secrets scan, authorization tests from the matrix); accessibility and compatibility; migration rehearsal and rollback drill; architecture rules; type-specific checks (`docs/_kit/project-types/README.md`).
2. **Evidence pack:** commit range, environment, tool versions, date, results per requirement, traceability matrix (requirement to test to code). No secrets or personal data. Evidence is never overwritten; a rerun is a new pack. A requirement is "verified" only when its evidence exists.
3. **Human acceptance:** a checklist from requirements verified by demonstration or acceptance; the user runs it and records pass or fail.
4. **Release risk statement:** open and accepted risks, active waivers, known issues, rollback plan, what was not verified.
5. **Go or no-go** is the user's decision. No-go sends each failure to its stage. A failed requirement is fixed, deferred by change request, or waived by decision; never silently dropped.
6. **Release** per the plan: build once, promote the same artifact, staged or flagged rollout, smoke checks and monitors, rollback if they fail. Production steps need the user's explicit confirmation (7.5).
7. **Sync:** INDEX progress `verified`; feature documents (`F-`, `verified` up to date), diagrams and API and schema docs checked against the code (differences go through the normal flow); decision review-by dates and the risk register updated through change requests; changelog and release notes written from the records. Run the documentation audit (6.6), then archive closed documents if the user agrees (`rules/05-documents.md` 5.6) and propose an index split if the index is large (5.5).
8. **Retrospective:** propose changes to skills, golden examples or this workflow as decisions.
9. **Outcome review** (later, on a date agreed with the user): compare real behavior with targets and the vision's success measures; misses open new visions, change requests or risk updates.

**Multi-part projects.** The full run includes contract tests between parts and the cross-part end-to-end checks (`e2e/` in the workflow home by default), run against the versions that will ship together. The evidence pack lists the commit range per part. Release providers before consumers.

**Outputs.** `docs/evidence/E-NNN-<slice>.md` (template `evidence-pack.md`, kind `slice`); release notes; INDEX progress updates.

**Done when.**
- [ ] Every requirement in the slice verified by evidence, deferred by change request, or waived by decision.
- [ ] Evidence pack and release risk statement written; user said "go" (or no-go items routed).
- [ ] Documentation audit clean; INDEX right; retrospective proposals recorded; committed.

**Light mode.** Tests and checks for the changed parts, short evidence pack, acceptance for the changed behavior only.

**Agents and skills.** `release-coordinator`, `doc-sync`, `code-reviewer` (final pass). Skills: `review-standard`, `change-request`.

**Bounce-back.** Each failure goes to the stage that owns it: wrong behavior to Stage 9, wrong test to a test-defect change request, wrong requirement to a change request.

**Example.** `E-005` slice 1: 14 of 15 requirements verified, `R-009` deferred by `CR-002`; the user says "go".
