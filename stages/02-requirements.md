# Stage 2 Requirements

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Turn the approved vision into testable requirements: one behavior each, measurable, traceable.

**Inputs.** Approved vision and its notes; accepted scenarios; the project-type section in `docs/_kit/project-types/README.md`; for existing projects, the current behavior.

**Steps.**
1. Draft requirements from the vision; each links to its vision statement.
2. Write each in an EARS pattern with actor, priority (must/should/could; every "must" justified), verification method (test, inspection, demonstration, analysis, external audit), and Given/When/Then acceptance criteria with at least one failure or edge case.
3. Run the smell check (vague words, "and/or", passive voice, missing actor).
4. **Quality targets.** For each item (performance, scalability, availability and recovery, security, privacy and compliance, accessibility, usability, compatibility, maintainability, observability, data retention, localization, cost) record measure, target number, conditions and method, or an N/A the user confirms. State a **load profile** (users, peak rate, data volume, growth) that targets reference. Note the cost or complexity of each target. Decide the quality-priority ranking once; the plan reuses it.
5. **Context.** Actors and a role-permission matrix; glossary of terms; UI inventory (screens, flows, content) or the type's equivalent (commands, public API, outputs); integration inventory (systems, data, frequency, behavior on failure); data classification (personal, financial, public); abuse cases ("what must not be possible"). Legal requirements cite sources and are marked "needs expert confirmation".
6. **Scope.** Release slices (slice 1 is the minimum that proves the vision; keep its "must" list small; each slice may carry a target date and a size S/M/L, both set by the user, never invented by you), out-of-scope list with reasons, requirement dependencies, transition requirements (data migration, rollout, onboarding). User documentation the vision calls for (guides, help text, onboarding) is written as ordinary requirements with verification by inspection, and becomes tasks and files stored with the product.
7. Missing numbers become questions or decisions. Never invent a number.
8. Existing projects: write as-is baseline requirements for touched modules as hypotheses with confidence; confirm with characterization tests and the user.
9. Review with the user in topic batches, then run the reviewers.

**Outputs.** `docs/requirements/R-NNN-<slug>.md` (template `requirement.md`): one per requirement, or one per capability with sub-IDs `R-NNN.1`. Overview documents with their own `R-` IDs: load profile, quality targets, role-permission matrix, glossary, inventories, slices and out-of-scope.

**Done when.**
- [ ] Every vision statement is covered; every requirement traces to the vision.
- [ ] Every requirement has EARS statement, actor, priority, verification method, acceptance criteria with a failure case.
- [ ] Smell check clean; no invented numbers; every quality item has a target or confirmed N/A.
- [ ] Slices and out-of-scope list approved; last round clean; user approved; INDEX updated; committed.

**Light mode.** Plain list: statement, one acceptance criterion, verification method; no load profile unless a quality target needs one. Same smell check and traceability.

**Agents and skills.** `requirements-drafter`; `requirements-reviewer` (testability, ambiguity, conflict and coverage lenses, each a separate pass). Skills: `requirement-writing`, `interview-technique`, `decision-brief`.

**Bounce-back.** A gap or contradiction in the vision becomes an upstream issue to Stage 1.

**Example.** `R-004` "When a member marks an item bought, the system shall show it as bought on all members' devices within 5 seconds." Failure case: a member is offline. Verification: test.
