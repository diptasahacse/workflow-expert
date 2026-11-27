# Stage 6 Risk review

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Find what can go wrong (attacks, failures, privacy, supply chain, operations) and have the user decide each risk.

**Inputs.** Approved plan, diagrams, contracts and inventories, requirements (abuse cases, data classification), test plan.

**Steps.**
1. Agree with the user the assets, threat actors and impact and likelihood anchors (reuse the Stage 5 scale).
2. **Threat model:** walk every trust boundary and data flow, STRIDE-style. Derive flows from contracts and inventories; anything there but missing from the diagrams is raised.
3. **Failure modes** for each component and external dependency; check abuse cases against the design.
4. **Privacy:** personal-data collection, purpose, location, retention, deletion, access. Legal claims need expert confirmation.
5. **Supply chain:** dependencies, build, and the development process (agents hold no production credentials; approved documents are protected).
6. **Operations:** observability tied to targets, rollout and rollback per slice and risky task (feature flags with owner and removal date), backups and restore tests, runbooks for top risks, a recurring checks calendar (restore test, secret rotation, access review, accepted-risk review). Gaps become requirements or tasks.
7. **Register:** for each risk the user decides mitigate (design change, requirement, task, test), accept (reason, owner, review date), avoid or transfer. High and critical risks are major decisions. Mitigations get the IDs of their work and tests.

**Outputs.** `docs/risks/K-NNN-<slug>.md` (template `risk-register.md`): threat model and register; decisions in `docs/decisions/`.

**Done when.**
- [ ] Every data flow, trust boundary and dependency is covered.
- [ ] Every risk has a user decision; no high risk unaddressed; every mitigation points to an ID.
- [ ] Last round clean; user approved; INDEX updated; committed.

**Light mode.** One structured pass over the changed parts.

**Agents and skills.** `risk-reviewer` (author and adversary); a separate `plan-adversary` pass or a second `risk-reviewer` pass reviews it. Skills: `threat-modeling`, `decision-brief`.

**Bounce-back.** A mitigation that changes behavior becomes a change request on requirements, plan or contracts; new tests go back to Stage 5.

**Example.** `K-001` risk "a removed family member still sees the list" (information disclosure): mitigated by requirement `R-011` and test `non_member_cannot_read`.
