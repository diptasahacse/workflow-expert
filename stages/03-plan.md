# Stage 3 Plan

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Decide the approach and the reasons: project type, stack, conventions, architecture, folder structure and every baseline area. Exact shapes belong to Contracts, cases to Test design, threats to Risk review.

**Inputs.** Approved requirements (quality priorities, load profile, inventories); the vision's `parked_for_plan`; tech preferences in `docs/PROJECT.md`; the project-type section; for existing projects, the detected stack.

**Steps.**
1. **P1 Type, tech and conventions first.** Record the project type(s) as a decision. New project: the user decides stack and conventions. Existing project: detect the stack and record it as baseline decisions; the user marks what is wrong; ask only about those.
2. **P1b Project skills.** Research current practice for the stack (live, cited). Propose a published base style guide as one major decision; the user approves additions and deviations in bundles. Write the stack skills in `skills/project/<name>/SKILL.md` (section 11.3): each rule cites its decision or source, each pattern has one small correct "golden example", with the versions it was written for. A reviewer checks each skill; dry-run it on a sample task.
3. **P2 Architecture method** (foundational decisions first):
   - a. Quality priorities from Requirements.
   - b. Per layer or part (for example backend, frontend, mobile, data, firmware): candidate patterns rated "fits / fits with limits / poor fit" against the priorities, with a recommendation. Any pick is allowed; a poor fit is recorded with its risk.
   - c. Trade-off scenarios: each option's worst case and what it sacrifices. Scores only support the comparison.
   - d. Folder structure: show 2-3 concrete trees, the user picks and edits, show where example files go; record the tree as a decision.
   - e. Drill-down: context, parts, components as layered diagrams (Mermaid text is fine). Every component is backed by a decision.
4. **P2f Baseline areas.** Each gets an approved decision or a user-confirmed N/A: security approach; data (conceptual entities); error handling; testing strategy (levels, time budgets, testability such as injectable clock, IDs, seeds); performance; observability; deployment and environments; release engineering (versioning, rollout, rollback); cost and operations; compliance; licence policy; accessibility; internationalization; dependencies and supply chain; external services; project structure and patterns; UI/UX (design system, components, interaction, state) or its equivalent for the type; API style per surface; repository workflow (branching, review, CI/CD); task size limit.
5. **P2g Principles and architecture rules.** Project design principles, each a decision with a reason. Architecture rules as plain checkable statements ("UI code never imports the database layer") that reviewers check.
6. **Dependencies.** Every new package or external service is a decision with a vetting record (7.3).
7. **Spikes** only with the user's approval: labeled, throwaway, time-limited, isolated. Results become evidence in a decision; spike code never becomes product code.
8. **Levels.** Large system: one project plan (global decisions, each with a revisit trigger checked when a new vision arrives) and module plans that inherit it. Overriding a global decision needs approval and a reason.
9. **Phasing.** Foundation first (type, stack, architecture, folders, conventions, principles, dependency policy). Other areas are decided before the first task that needs them, never parked into implementation. Plan a walking skeleton first (except light mode), including the build, test and deploy-to-test pipeline.
10. **P3 Validation and P4 exit.** Reviewers by what the plan touches, the adversary and a separate consistency pass (cross-layer). Recheck against requirements. Write a one-page summary at the top of the plan (major decisions, open risks, findings, N/A areas). The user approves each major decision, then the plan.

**Multi-part projects.** If the system has several deployable parts (services, apps, libraries), the first decisions after the project type are the layout and the parts (`rules/13-multi-part.md`): one repository or several, the parts and their locations (recorded in `docs/PROJECT.md`), shared libraries (major), and where cross-part end-to-end checks live. Global decisions apply to every part; groups of parts get module plans that inherit them. The walking skeleton crosses every part it needs. The folder tree must not use the kit's reserved root names (13.10).

**Outputs.** `docs/plans/P-NNN-<slug>.md` (template `plan.md`); `docs/decisions/D-NNN-<slug>.md` per decision (`decision.md`); stack skills in `skills/project/<name>/SKILL.md`.

**Done when.**
- [ ] Project type recorded; every `parked_for_plan` item decided.
- [ ] Every baseline area has an approved decision or confirmed N/A; no decision "needs review"; dependencies between decisions approved.
- [ ] Every package and external service has a vetting record with live-checked facts.
- [ ] Rechecked against requirements; last round clean; user approved each major decision and the plan; INDEX updated; committed.

**Light mode.** Reuse the existing plan and skills; decide only what the change needs; list skill gaps; no walking skeleton.

**Agents and skills.** `plan-author`; `dependency-vetter` (every package and service); `plan-adversary` (reviewer, plus a separate consistency pass). Skills: `decision-brief`, `interview-technique`, `bounce-back`.

**Bounce-back.** A missing or unmeasurable quality target, actor or inventory item goes back to Stage 2; a vision-level conflict to Stage 1.

**Example.** `D-003` "Sync approach" compares polling, push and a sync service against the 5-second target in `R-004`; the user picks push with a polling fallback (major, reversible at cost).
