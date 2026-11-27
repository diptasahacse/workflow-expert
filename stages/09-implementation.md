# Stage 9 Implementation

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Write the code, one task at a time, exactly as specified.

**Inputs.** An approved readiness report; the task spec and its context pack; locked tests; project stack skills.

**Steps (per task).**
1. **Claim:** set the task's INDEX progress to `in progress` and commit. This is the lock: nobody else takes a task that is `in progress`.
2. **Preflight:** the files, packages and contracts named in the task match the repository. If not, stop and raise.
3. Load only the context pack: the task, its decisions, contracts, tests, the global decisions.
4. Create new files from the approved structure and golden examples.
5. **Red:** write unit tests for internals; run them; record the failing run.
6. **Green:** implement within the latitude rule (7.10).
7. **Checks:** locked tests, architecture rules, scope (only the task's "where" files changed), approved dependencies only, no secrets.
8. Update code headers and tags (7.7), the feature document `F-NNN` the task changes or creates (`docs/features/`, template `feature.md`; set `verified` to this commit), and implementation notes in the task.
9. Self-check (3.4), then a separate `code-reviewer` pass, deeper for high-risk tasks.
10. Show the user the result and evidence. When the user accepts: one atomic commit (7.8); INDEX progress `done`.
11. After the failed-attempt cap (7.11): stop, set progress `blocked`, report with evidence.

Anything the spec does not cover: stop and raise.

**Multi-part projects.** With separate part repositories the claim and the done status are small `docs:` commits in the workflow home; the code commit is made in the part's own repository and names `TK-NNN`; the done commit records it as `<part>@<short hash>` (`rules/13-multi-part.md` 13.6). Preflight also checks the part repository is on the expected branch with no uncommitted work.

**Outputs.** Code and tests; implementation notes in the task file (a task file may be edited until its task is `done`, then it is closed); red and green run evidence in the commit body or `docs/evidence/E-NNN-<task>.md`.

**Done when (per task).**
- [ ] Locked tests and the task's checks pass; the failing run was recorded first.
- [ ] Only the task's "where" files changed; headers and tags reference the right IDs; feature docs updated.
- [ ] Code review clean; user accepted; one commit; INDEX progress `done`.

**Light mode.** Same loop; the review may be a single pass for low-risk tasks.

**Agents and skills.** `implementer`; `code-reviewer`. Skills: `review-standard`, `bounce-back`, project stack skills.

**Bounce-back.** Spec gap: upstream issue to Stage 7 (or the stage that owns the gap). Wrong locked test: test-defect change request (6.3).

**Example.** Commit `feat(TK-012): mark item bought` with body `Refs: R-004, D-003, C-002`.
