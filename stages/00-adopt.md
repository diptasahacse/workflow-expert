# Stage 0 Adopt (existing projects)

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Bring an area of an existing, already built project under the workflow, so later stages can build on documents instead of guesses. Adoption is **incremental**: adopt only the area the next change touches, never the whole system speculatively. Nothing is changed in the code.

**When.** Code exists and the workflow has not been used on it, or the next change touches files that no `adopted` area covers (see `docs/INDEX.md`). Run it once per area. Then continue at Stage 1 for the new work; Stages 2 to 4 reuse the baseline instead of rediscovering it.

**Inputs.** The repository (read-only); `docs/PROJECT.md` (situation: existing project); the user's description of the next change; the repository's own README and history.

**Principles.**
- Everything inferred from code is a **hypothesis** with a confidence (high, medium, low) until the user confirms it. Never present a guess as fact.
- Read only what the survey needs: manifests, folder tree, build, test and CI configuration, README, recent history, then the files of the chosen area. Do not read the whole codebase.
- Existing code is grandfathered: no retrofit of headers or tags, no required cleanup. Rule violations are recorded as known debt; only new or worse violations fail later.
- Existing instruction files for AI tools (the project's own `CLAUDE.md`, `AGENTS.md`, rule files): never overwrite. Show the user both and merge by hand: the workflow first, the project's own notes below it.
- Work in progress (open branches, pull requests, issues, half-finished features): list it in `docs/HANDOFF.md` and leave it alone. It enters the workflow when its area is adopted.
- Adopted documents follow the normal rules: once approved they are never edited. Adopting a second area adds new documents with new IDs.

**Steps.**
1. **A1 Survey (read-only).** Detect language, framework, package manager, folder layout, build, test and CI commands, hosting hints, size, test signals and conventions. Write what you saw, with the file each fact came from. Ask nothing yet.
2. **A2 Baseline decisions.** Each detected fact becomes a decision `D-NNN` (`baseline: yes`, `status: proposed`, evidence: file or command). Show them in one bundle; the user marks each right or wrong; wrong ones become questions. Approved ones are the project's baseline decisions.
3. **A3 Scope.** Propose the first area (usually where the next change lands) with its exact file list and what is explicitly outside it. The user picks the area, or accepts a larger scope knowing the cost.
4. **A4 Baseline documents for the area.**
   - Once per project, a short **baseline vision** `V-NNN` (`baseline: yes`): what the system is for and who uses it, written from the README and the user's own words. It gives requirements something to trace to.
   - Baseline **requirements** `R-NNN` and **contracts** `C-NNN` describing what the area does today (EARS statements, API shapes, schema). Each has `baseline: yes`, `confidence` and `covers` (the files).
   - A **gap list**: behavior you could not explain, dead code, surprising side effects. Raise each to the user; never fill a gap by guessing.
5. **A5 Test adoption.** Map every existing test of the area to the baseline requirements it verifies; list requirements with no test. Write **characterization tests** (tests that capture current behavior) for the gaps; each says in its comment that its expected value comes from observed behavior. The user approves which tests become **locked**; locked tests are listed in a baseline test plan `T-NNN` (`baseline: yes`).
6. **A6 Debt register.** List violations of the plan's conventions and architecture rules in the area as known debt. No obligation to fix; the user may promote items to tasks.
7. **A7 Validation and exit.** Reviewers (separate passes) check the hypotheses against the code and the gap list. The user confirms or corrects every hypothesis, then approves the baseline documents. Mark their rows `adopted` in `docs/INDEX.md` (Progress column) and write the covered area into `docs/HANDOFF.md`.

**Further areas.** Adopt another area only when a change touches it, in the order the changes need (across parts, in the change's producer-first order). The first adoption writes the baseline plan `P-NNN-baseline`; each later area adds a short **area addendum**, a new `P-NNN` that traces to the baseline plan, instead of editing the approved one. Baseline decisions from earlier areas are reused; a new fact that contradicts one goes through the change flow.

**Outputs.**
- `docs/decisions/D-NNN-<slug>.md` baseline decisions (template `decision.md`)
- `docs/visions/V-NNN-baseline-<slug>.md` (once); `docs/requirements/R-NNN-<slug>.md` and `docs/contracts/C-NNN-<slug>.md` for the area (usual templates plus `baseline`, `confidence`, `covers`)
- `docs/tests/T-NNN-baseline-<area>.md` and the characterization test code
- `docs/plans/P-NNN-baseline.md`: one page with the stack, conventions, architecture rules as found and known debt. Stage 3 extends it rather than replacing it.

**Done when.**
- [ ] The survey lists the source of every fact; every baseline decision is approved or corrected.
- [ ] The area and its file list are approved; what is outside it is written down.
- [ ] Every hypothesis is confirmed, corrected or rejected by the user; the gap list is resolved or accepted as known.
- [ ] Every requirement of the area has a mapped or new characterization test; locked tests are approved.
- [ ] Known debt is listed; no code was changed.
- [ ] Last validation round clean; user approved; rows marked `adopted`; INDEX and HANDOFF updated; committed.

**Light mode.** One small area (one module, no schema or public API inside it): the survey and decisions in one bundle, requirements and contracts only for the behavior the next change touches, characterization tests only for that behavior. Same confirmation and approval gates.

**Agents and skills.** `plan-author` (A1, A2, A3, A6), `requirements-drafter` and `contracts-author` (A4), `test-author` (A5). Reviewers: `requirements-reviewer`, `contracts-reviewer`, `test-reviewer`, `impact-analyst` (who calls the area, what data and deployments it touches). Skills: `decision-brief`, `interview-technique`, `test-design`, `bounce-back`.

**Bounce-back.** If the code contradicts what the user says it should do, record both: the baseline documents say what the code does; the user's intent becomes a vision or a change request. Do not "fix" either silently.

**Example.** A three-year-old web shop has no documents. The next change is "add discount codes". A1 finds a Node service, a Postgres schema and 40 tests. A3 scopes the first area to `src/checkout/` (12 files). A4 writes `R-001` "The system shall compute the order total as the sum of line prices plus shipping" (baseline, confidence high, covers `src/checkout/total.js`) and raises a gap: "shipping is free above 50, but no comment or test says where 50 comes from". The user answers. `T-001` maps 9 existing tests and adds 3 characterization tests. After approval the area is `adopted`, and "add discount codes" starts at Stage 1 with the baseline in hand.
