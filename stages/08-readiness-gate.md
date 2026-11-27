# Stage 8 Readiness gate

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Before each slice, confirm everything needed is approved, consistent and available. The gate only reads; it fixes nothing.

**Inputs.** All documents for the slice; the repository; the environments.

**Steps.**
1. **Documents:** all upstream documents for the slice `approved`, none superseded or under an open change request; every vision statement covered; every requirement has a verification; every task traces back; every decision, contract, locked test and mitigation covered by a task; no parked items, open items or unresolved decisions; locked tests exist and fail for the right reason; dependencies and project skills approved; task specs complete; no decision past its review-by date.
2. **Setup:** the build, test and deploy-to-test pipeline ran a trivial change end to end (or deploy is confirmed N/A); environments can be created as planned; agents have no production credentials; scaffolds and golden examples exist; chosen hooks or guards installed; external prerequisites (accounts, keys, domains, budget) available.
3. **Report:** each check, pass or fail, source document, stage to return to on failure, and what could not be checked.
4. A failing check is fixed in its own stage or **waived by a decision** (approver, reason, risk accepted, expiry). Waivers of high-risk checks are major decisions. There is no other kind of waiver.
5. Existing code: current rule violations are known debt; only new or worse violations fail. Debt reduction becomes tasks.
6. The user approves the report. Rerun the gate when an upstream document changes.

**Outputs.** `docs/evidence/E-NNN-readiness-<slice>.md` (template `evidence-pack.md`, kind `readiness`).

**Done when.**
- [ ] Every check is pass or waived by an approved decision; unchecked items listed.
- [ ] User approved; INDEX updated; committed.

**Light mode.** Document checks for the changed items only; setup checks only if the setup changed.

**Agents and skills.** `task-reviewer` in a gate pass (or any reviewer who did not write the documents). Skill: `review-standard`.

**Bounce-back.** Each failed check names its owning stage; the gate sends it there.

**Example.** `E-003` readiness for slice 1: 23 checks pass, 1 fails ("push service account not created", human task `TK-030`); the slice waits.
