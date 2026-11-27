# Stage 5 Test design

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Write the tests before the code, so they fail first and say exactly what "working" means.

**Inputs.** Approved requirements (acceptance criteria, quality targets, abuse cases), contracts, plan (testing strategy), scenarios.

**Steps.**
1. **Risk rating** of each requirement (impact x likelihood) on the project scale, decided once with the user with concrete anchors. Money, personal data, security, data loss and irreversible actions are at least "high". The user approves the ratings; risk drives test depth and review depth.
2. **Coverage matrix:** every requirement, quality target, abuse case, contract and migration mapped to the lowest test level that can verify it. Non-test methods (inspection, demonstration, analysis, audit) are listed too.
3. **Boundary-level tests in full now** (API, flows, data, migrations, quality checks, UI flows), using boundary values, equivalence classes, error paths, state transitions, permission checks from the matrix, locale and time zone, concurrency.
4. **Oracle rule:** every expected value comes from a requirement, example or stated rule; never from running the code. Snapshot or generated expectations need a decision.
5. Each test carries the IDs it verifies in its name or a comment.
6. **Environments and data:** synthetic or anonymized data only; fakes and mocks are decisions; tests refuse to run against anything but test environments; no production credentials.
7. **Quality checks:** each quality target gets a named check, a pass threshold, and where it runs (every commit, nightly, before release). UI: accessibility checks and key-flow tests.
8. Run the tests against the skeletons when they exist: they must fail for the right reason. A test that passes without the implementation is rejected.
9. The user reads the high-risk tests plus a random sample, then approves. From then on the tests are **locked** (7.9).

**Outputs.** `docs/tests/T-NNN-<slug>.md` (template `test-plan.md`): risk ratings, coverage matrix, environments, quality checks, list of locked test files. Test code goes where the folder decision says.

**Done when.**
- [ ] Every requirement has a verification at the right level; matrix complete.
- [ ] Every expected value traces to a requirement, example or rule.
- [ ] Boundary tests written and failing for the right reason.
- [ ] Ratings approved; high-risk tests read by the user; last round clean; user approved; tests locked; INDEX updated; committed.

**Light mode.** Tests for the changed behavior only, one verification per requirement, same lock rule.

**Agents and skills.** `test-author` (never the implementer); `test-reviewer`. Skill: `test-design`.

**Bounce-back.** An acceptance criterion with no clear expected value goes to Stage 2; a contract that cannot be tested to Stage 4.

**Example.** `T-001` lists `sync_marks_bought_within_5s` (R-004, C-002) and `non_member_cannot_mark` (abuse case), both rated high.
