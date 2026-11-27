# Stage 7 Tasks

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Break approved work into small task specs that leave nothing to guess.

**Inputs.** Approved requirements, plan, decisions, contracts, locked tests, risk register.

**Steps.**
1. Derive tasks only from approved documents, never from your own idea of what is needed.
2. Check coverage both ways: everything approved is covered by a task; every task traces back.
3. Each task is one reviewable atomic change within the plan's size limit. Types: feature, migration, config or infrastructure, dependency addition, scaffold, test support, documentation sync, user documentation, risk mitigation, runbook, spike. A task may carry an optional size S/M/L set by the user. Anything that changes the repository belongs to a task.
4. **Full spec:** what (requirement IDs), where (exact files from the approved tree; create or modify), how (decision IDs, golden example, approved packages, contracts), done (locked tests and checks), constraints (locked files, architecture rules), risk (mitigations, rollback), assignee (agent or human), context pack (the IDs the task needs plus the global decisions).
5. **Order:** a dependency graph without cycles, grouped into waves of tasks that do not touch the same files. Walking skeleton first, then slice 1, then later slices. **The walking skeleton includes the pipeline:** tasks that build, test and deploy to a test environment, proven by pushing a trivial change through it end to end before any feature task (deploy may be marked N/A, with the user's confirmation, where the product has no deployment). Human or external tasks (accounts, keys, purchases, store listings) are nodes the graph waits on.
6. **Rolling wave:** full specs for the current and next slice, outlines for later ones.
7. High-risk tasks get an independent review. The user reads high-risk specs plus a sample, then approves.

**Multi-part projects.** Every task has a `part`; a change across two parts is two tasks. Order is producer first: a consumer task `depends_on` the producer task that implements the contract version it needs. Waves may span parts. Creating a repository or CI is a human or external task node like any other.

**Outputs.** `docs/tasks/TK-NNN-<slug>.md` (template `task.md`); the order and waves in a `TK-NNN-order-<slice>.md` overview.

**Done when.**
- [ ] Coverage both ways complete; every task has all spec fields and fits the size limit.
- [ ] Order has no cycles; waves do not share files; human tasks listed with owners.
- [ ] Last round clean; user approved; INDEX rows set to progress `ready`; committed.

**Light mode.** A short task list with the same spec fields.

**Agents and skills.** `task-deriver`; `task-reviewer`. Skill: `task-spec-writing`.

**Bounce-back.** A task that needs an undecided file, package or interface becomes an upstream issue to Stage 3 or 4.

**Example.** `TK-012` "Mark item bought endpoint": where `src/lists/mark_bought.<ext>` (create), how D-003 and C-002, done when `sync_marks_bought_within_5s` passes, risk medium.
