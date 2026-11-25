# AI-Tool-Independent Software Development Workflow ("the kit") — Design

Date: 2026-11-26
Status: approved by the owner on 2026-11-26 (open items in section 15 remain: the pilot project idea)
Authoring note: every decision below was made by the owner during brainstorming unless it is listed in section 16 ("Calls made by the author"). Section 17 lists claims that were not verified.

---

## 1. Intent and why

The owner builds software from scratch with AI coding agents and has had repeated bad experiences:

- Agents silently make decisions: which APIs exist and in which domain, database shape, package choices, folder placement, patterns.
- Agents pick very old, unsafe or unpopular packages; they ignore project patterns and folder architecture.
- Agents start implementing straight from a vague idea, with no clear understanding of what the user really wants.
- Plans kept inside one huge vision do not scale to large applications.
- Nothing ties code back to a plan, so code is hard to control, test, maintain and change safely.

The kit is a reusable, versioned workflow that any AI coding tool can follow (Claude Code, Codex CLI, Gemini CLI, Cursor, GitHub Copilot, others). It forces a proper software process (vision, requirements, plan, contracts, test design, risk review, tasks, readiness gate, implementation, verification) in which **no consequential decision is made silently**, every piece of code is **traceable** to the decision and requirement behind it, and **enforcement does not depend on any AI tool's goodwill or features**.

The owner works in a Bengali/English mix and wants the workflow to ask questions with options and recommendations, to understand the real vision "100%" before anything is planned, and to keep the user in control of every decision.

## 2. Goals, non-goals, anti-goals

### Goals
1. No silent or assumed decisions. Every consequential choice is asked, with options and a recommendation, and logged with its reasoning.
2. Deep understanding of intent before planning (structured interview, reverse test, assumption ledger).
3. Tool independence: one neutral source; thin generated adapters per tool; enforcement by a tool-independent checker.
4. Traceability and control of code: vision → requirement → decision → contract → test → task → code, with locks on approved code.
5. Scalability: large systems are split into domain/module visions and plans; agents load only the context they need.
6. Real enforcement: a checker that fails on skipped gates, unresolved decisions, unapproved packages/folders/patterns, forged approvals.
7. Better development experience: option-based questions, atomic commits, generated summaries, evidence of "done".

### Non-goals
- Not an AI tool or agent runtime; no orchestrator program that launches tools.
- Not tied to one language, framework or architecture.
- Not a project-management or ticketing system.
- Not guaranteed to be correct about semantics: the checker verifies structure and traceability, humans judge quality (every report lists what was not machine-verified).

### Anti-goals (failure even if it technically works)
- A process so heavy that small changes bypass it (guarded by size rule, light modes, work lanes).
- Rules that exist only as advice an agent can ignore.
- Decisions the user never saw but that appear in the project.
- Agents able to edit the checker, rules, approvals, locked tests or evidence to make themselves pass.
- A design that quietly favors one AI tool.

## 3. Constraints

- Must work with any tool that can read files, run commands, edit files and follow an `AGENTS.md`-style entry file.
- Windows is a first-class platform (the owner's environment); no dependence on a Unix shell.
- Free text may be in any language (including Bengali); schema fields are English.
- Offline operation except for commands that need the network (audits, registry lookups).
- No data sent anywhere by the kit's own programs.
- Tool conventions change quickly; nothing in the neutral source may depend on one vendor's format.

## 4. Approaches considered

| Approach | Summary | Trade-off |
|---|---|---|
| A. Docs only | Markdown instructions agents are trusted to follow | Simplest and fully tool independent; zero enforcement |
| **B. Docs + tool-independent checker (chosen)** | Instruction docs guide agents; a checker (binary) plus CI mechanically blocks skipped gates, open decisions, unapproved things | Real enforcement without tool lock-in; the checker is a real software project |
| C. Docs + checker + live tool hooks | B plus per-tool hooks that block actions live | Strongest; per-tool maintenance; kept as optional adapter extras only |
| D. External orchestrator program | A CLI launches each tool per stage/role | Tightest control; large project; loses interactive flow |
| E. Single-tool first | Build for one tool, port later | Fast; contradicts tool independence |

Chosen: **B**, with hooks (C) as optional per-tool extras, and the checker's `status`/`next` commands giving orchestration-like consistency without an orchestrator (D).

## 5. Core principles (apply to every stage)

1. **No silent decisions.** An agent may not introduce anything new — package, folder, pattern, config setting, environment variable, API endpoint, data field, external service, feature flag — without an approved decision. The checker compares what exists with the decision records.
2. **Ask with options and a recommendation.** Every question offers options, a recommendation grounded in the vision/prior decisions, examples, a free-text option and "help me decide". "Help me decide" = teach, narrow, recommend; park only with a named later stage and deadline; nothing is ever chosen for the user.
3. **Stop and raise, never guess.** If an agent finds something the spec does not cover, it stops and raises an upstream issue (bounce-back) rather than deciding. Applies at every stage.
4. **Everything is traceable.** Stable IDs link vision, requirements, decisions, contracts, tests, tasks, code tags.
5. **Approvals are unforgeable.** Approvals are recorded where agents cannot write (signed commits/tags verified against a roles file; git-host approvals accepted as an additional source). Agents never hold approver keys. Evidence is produced only by the trusted CI runner with provenance.
6. **The workflow protects itself.** Protected paths (checker, rules, roles file, approved decisions, locked tests, evidence, protected config) change only with approver signatures; CI runs a pinned, hash-verified copy of the checker.
7. **Research is data, never instructions.** Content from the web, package pages or repo text cannot instruct an agent. Secrets and personal data never enter docs, logs, decision records or evidence.
8. **Evidence over assertion.** Recommendations cite sources, state confidence, flag anything unverified; "verified" requires evidence from CI.
9. **Proportional process.** A signal-based size rule chooses light or full mode for every stage; work lanes handle non-feature work.
10. **Small, reviewable, atomic.** One finalized task = one atomic commit; one reviewable change.

Guidance precedence when sources disagree: user's approved decisions > project principles > approved stack skills > catalog entries > model memory (flagged unverified).

## 6. Kit and project structure

### Central kit (versioned master repo)
```
workflow-kit/
  VERSION
  AGENTS.md.template
  stages/        01-vision … 10-verify-sync, change-flow, lanes
  roles/         one file per agent role (fixed contract)
  skills/core/   tech-independent skills (SKILL.md format)
  catalogs/      patterns, area guides, quality checklist, API/DB guides,
                 security guides, test techniques, software-type profiles
  templates/     blank docs per type, code header, scaffolds
  schemas/       JSON Schema per document type
  checker/       source of the checker binary + rules/ (declarative) + tests
  adapters/      per-tool generators (claude, codex, gemini, cursor/copilot, …)
  install/       init and upgrade commands
```

### Inside a project
```
my-project/
  AGENTS.md                   entry file (+ generated per-tool entry files)
  workflow/                   snapshot of the kit at a recorded version
  workflow-state/state.yaml   GENERATED from documents (never hand-edited)
  docs/
    INDEX.md                  all visions with status, summary, tags
    decisions/                global decision log (single source of truth)
    <domain>/<module>/
      vision/ requirements/ plan/ contracts/ test-design/ risk/ tasks/
      changes/ features/ evidence/
  skills/                     generated stack skills (P1b)
  src/ tests/                 layout decided in the plan
```
Decisions live only in the global log; a vision's `decisions.md` is a generated index kept in sync by the checker.

## 7. Pipeline overview

```
1 Vision → 2 Requirements → 3 Plan → 4 Contracts → 5 Test design →
6 Risk review → 7 Tasks → 8 Readiness gate → 9 Implementation → 10 Verify + sync
```
Every stage ends with: checker pass + validation rounds + unforgeable approval + atomic commit.

**Size rule (all stages):** light only if all hold — touches one module, changes no schema, public API or security behavior, has no irreversible decision, expected small. Otherwise full. The agent proposes light/full from the signals; the user confirms or overrides. Light = same gates, shorter docs, fewer mechanisms (defined per stage).

**Validation rounds (all stages):** reviewer roles chosen by what is touched (user sees the list first); about 3 rounds then escalate; blockers one at a time, minor findings batched and logged; every fix is the user's decision; an independent tool may run reviewers through a review-packet / findings-file handoff.

**Work lanes** (shorter routes with their own gates; escalate to the full flow if they change behavior, schema, public API or security): bug fix (failing test linked to the violated requirement/decision first), hotfix (fast lane, mandatory follow-up record within a time limit; still needs protected paths, authentic approval, recorded test), refactor (no behavior change, tests stay green), dependency upgrade (impact check, vetting refresh, tests, approval), post-incident record (feeds risk register, tests, decisions).

**Doc status lifecycle:** draft → approved → implemented → verified; superseded/deprecated/abandoned never deleted. Agents may build only from approved docs.

## 8. Stage designs

### 8.1 Vision
- V1 Intake (no building). V2 Match: agent scans INDEX, proposes "extend X" or "new" with candidates and recommendation; user confirms before any edit.
- V3 Interview: agent builds a per-idea coverage checklist (users, goals, non-goals, anti-goals, edge cases, constraints, success measures, prior art, current state); option-based questions with recommendation and examples; progress shown; asked in small topic batches; pause/resume via state; ends with "anything to add?".
- V4 Understanding: mix of question types (why, scenario, contrast, failure/anti-goal, edge case, trade-off forcing, prior art); understanding checks per topic; assumption ledger; contradiction detection vs earlier answers and existing visions; case matrix.
- V5 Release note + FAQ ("what users will see"): required for full mode, skipped in light.
- V6 Reverse test: agent writes example scenarios from its understanding, including near-miss and negative ("should NOT") ones; user accepts/rejects each.
- Vision = what, why, who, constraints only; technology/API choices are "parked for plan" (list carried forward). A small, read-only, logged feasibility check is allowed; nothing is built.
- Interview log stores user answers verbatim with timestamps; every "not applicable" shows its reason and needs user confirmation; a final audit pass spot-checks log entries with the user.
- V7 Validation (reviewers: architecture, data, security, UX, existing-system impact); findings triaged by severity.
- V8 Exit gate: checklist complete, assumptions resolved, scenarios accepted, no open items, last round clean, approval recorded.
- Files: vision.md, interview-log.md, assumptions.md, scenarios.md, decisions.md (generated index), open-items.md, release-note-faq.md (full only).
- Changing an existing vision: change request (CR) with impact map (follows the traceability chain), focused interview, re-validation, versioning (old marked superseded), impact-based redo (only affected downstream docs marked stale), unlock of locked code only after changed docs are approved, decision record CR-NNN (trigger in user's words, reason, before/after, decisions superseded, impact map, alternatives with recommendation and pick, risks, irreversible sign-off, migration notes, commits, approval). Each CR carries a risk delta.
- Light vision: short file, smaller checklist, no release note, one validation round, same exit gate.

### 8.2 Requirements
- Agent drafts from the approved vision (each requirement linked to its source statement); user reviews in topic batches; gaps and missing numbers become decisions, never invented. Checker verifies every vision statement is covered and every requirement traces back.
- Format: one behavior per requirement, EARS pattern statement, ID, priority (must/should/could; each "must" justified), actor, verification method (test | inspection | demonstration | analysis | external audit), Given/When/Then acceptance criteria including at least one failure/edge case. Smell check (vague words, and/or, passive voice, missing actor) on all requirements.
- Quality targets: measure, target, conditions, method; SLO-style with window, error budget and overload behavior; stated load profile (users, peak rate, data volume, growth) referenced by every target; cost/complexity note shown when each target is decided; the kit's quality checklist (performance, scalability, availability/recovery, security, privacy/compliance, accessibility, usability, compatibility, maintainability, observability, data retention, localization) — each a target or a confirmed N/A. The quality-priority ranking is decided once here and reused by the plan.
- Actors and a role-permission matrix; glossary of defined terms; UI inventory (screens, flows, content) approved before design with text sketches/mockups for reaction (preview before locking, full mode only); integration inventory (external systems, data exchanged, frequency, behavior on failure); data classification (personal/financial/public); abuse cases ("what must not be possible"); legal/compliance requirements cite sources and are flagged "needs expert confirmation".
- Scope: release slices (first slice = minimum that proves the vision), explicit out-of-scope list with reasons, requirement dependencies, status lifecycle, capabilities grouping with stable IDs for large visions; "must" inflation controlled by justification and a first-slice size limit; transition requirements (data migration, rollout, onboarding) asked when relevant.
- Existing projects: as-is baseline requirements for the touched modules — hypotheses with confidence and a gap list, verified by characterization tests, confirmed/corrected by the user; the agent never fills gaps by guessing.
- Validation: testability, ambiguity, conflict, coverage, and whether targets are realistic together. Light: plain list, statement + one criterion + verification method, no load profile; same smell check and traceability.

### 8.3 Plan
Steps: P0 size check → P1 tech and conventions → P1b skill generation → P2 design areas → P3 validation → P4 exit gate.
- **P1** (first): new project — user decides stack and conventions; existing project — agent detects the stack, records baseline decisions, user marks what is wrong, only those are asked. Software-type profile chosen as a decision at the start (it changes guides and tests).
- **P1b**: agent researches current best practice, proposes a published base style guide as one major decision, user approves only additions/deviations (bundles); each rule cites its decision or source. Skills are checked by a reviewer plus a dry-run on a sample task; skills record the versions they were built from and are flagged when outdated; golden examples (one small correct example per pattern) are part of the skills. Light mode reuses existing skills and flags only gaps.
- **P2 architecture method:** (a) quality priorities (from Requirements); (b) per layer (backend, frontend, mobile, data…), the pattern question shows the full catalog rated fits / fits with limits / poor fit against the priorities, with a recommendation — any pick allowed (poor fit recorded with risk), or "other"; (c) scenario-based trade-off comparison (weighted scores only as support; each option shows worst case and sacrifice); (d) folder structure: 2–3 concrete trees matching the pattern, user picks and edits, agent shows where example files go, tree locked as a decision; (e) drill-down: context → major parts → components as layered Mermaid diagrams + design doc, every component backed by a decision; (f) baseline areas via the kit's area guides + approved research additions: architecture, data, security approach, error handling, testing strategy, performance, observability, deployment, cost and operations, compliance, licensing, accessibility, i18n, dependencies/supply chain, project structure and patterns, UI/UX (design system, component library, interaction patterns, state management), repo and workflow (repo layout, branching, review rules, CI/CD, environments), API style, license policy, external services; (g) project design principles, each a decision with rationale; (h) executable architecture rules derived from decisions (stack adapters), enforced by the checker.
- **Decision model:** tiers — major (asked one at a time with the full decision brief) and minor (topic bundles, each logged as the user's explicit decision). Mandatory major floor: irreversible, security, data model, public API, cross-module, anything overriding a global decision; the user can promote any decision. Full decision brief: ID, tier, reversibility, dependencies, need, ≥2 real alternatives compared on criteria tied to requirements, recommendation with cited sources/confidence/unverified flag, cost to reverse, what would make it wrong, drivers, assumptions (tracked in the ledger), consequences, rejected options and why, revisit conditions/triggers, review-by date for evidence-dependent decisions.
- Declared dependencies between decisions; reversing one marks dependents "needs review"; the plan cannot exit with any left; foundational decisions are asked first.
- Levels: project plan (global decisions, each with a revisit trigger checked when a new vision arrives) + module plans that inherit; overriding a global decision needs user approval and a recorded reason.
- Phasing: foundation slice before the first module (stack, architecture pattern, folder structure, conventions, global principles, dependency policy); other areas decided per module/release before the first task that needs them; nothing is ever parked into implementation.
- Boundaries: plan = approach and reasons; Requirements = targets; Contracts = exact shapes; Test design = cases; Risk review = threat analysis. Conceptual entities in the plan, full schema in Contracts; testing strategy in the plan, cases in Test design; security approach in the plan, threat model in Risk review.
- Spikes: labeled, throwaway, time-limited, approved, isolated; results recorded as evidence in the decision; never become product code.
- Dependencies policy: every new package is a decision with a vetting record checked against the live registry/vulnerability data (current stable version and version chosen, last release, maintainers, popularity, license, known vulnerabilities, size, transitive count, alternatives incl. standard library/"build it"); minor/common packages in bundles, security-related/large/little-used as major; pinned allowlist with lockfile; agents must look versions up live (never from memory) or mark "unverified", which blocks approval; external services get an equivalent vetting record (cost, lock-in, data location/privacy, uptime terms, exit plan, alternatives; major if user data or payments).
- API style per surface from a rated catalog (REST, GraphQL, gRPC, WebSocket/SSE, events, typed RPC, webhooks); mixed styles allowed.
- Generated one-page plan summary for approval (major decisions, open risks, reviewer findings, N/A areas). Walking skeleton (thin end-to-end slice) built first through normal stages (skipped in light mode).
- Reviewers: by what the plan touches plus an adversary and a consistency role (including cross-layer consistency); same rounds rules. Approval: per major decision, then once for the whole plan; later changes through CR.
- Plan is not final until re-checked against Requirements (done during design; this document reflects it).

### 8.4 Contracts
Covers every boundary where two parts meet; anything crossing a boundary without a contract is blocked.
- Inventories first (each item linked to a requirement): API operations per domain/surface, entities and access patterns (who reads what, how often, how fast), events, external integrations, modules, configuration, UI screens/components.
- Contracts: external APIs (machine-readable spec as source of truth: OpenAPI / GraphQL schema / protobuf / AsyncAPI), database schema (full, from approved entities), events/messages (schemas and delivery rules), integrations (what we send and expect), module public interfaces, configuration contract (every setting/env var: type, default, where read), UI contract (component interfaces, design tokens, screen data).
- Project-level API standard (each rule a decision): error model + project-wide error catalog (codes, messages, links to requirements/tests), naming, pagination, authentication, idempotency, rate limits, response shape, data conventions (time/time zones, money/decimal precision, identifier formats, enums, nullability, limits). Deviation per API is a recorded decision.
- Each operation/event/module interface states allowed roles (checked against the role-permission matrix) and resilience behavior (timeout, retry policy, idempotency, rate limit, expected latency, linked to quality targets, with derived tests). Schema/API fields carry data-classification tags enforced by the checker (logging redaction, encryption, retention).
- Versioning policy decided up front; automatic breaking-change detection (breaking = irreversible-tier decision with explicit approval, migration note, affected consumers from the impact map). Contracts are versioned (`API-orders-cancel@1`) and superseded versions stay.
- Database: versioned migrations (forward + rollback) created from approved schema changes; checker compares migration result with the approved schema and fails on drift; risk classes (additive/safe, risky, destructive); destructive/data-changing = major irreversible decisions with backup step, tested rollback, rehearsal on realistic data; risky changes use the expand-copy-switch-remove pattern; migration tool chosen in the plan.
- Interface skeletons: compiling stubs that throw "not implemented" in the approved folder structure from scaffolds, carrying headers/tags; architecture rules derived from the interfaces.
- Contract tests: provider and consumer tests generated from the contract's examples; mocks/fakes generated from the same contract; scheduled contract check against external systems; clients, types, docs and mock servers generated from contracts (never hand-written).
- Rolling wave: foundation and shared contracts first and complete; slice-level contracts detailed just before each slice and checked against earlier ones; the walking skeleton exercises shared contracts early.
- Existing projects: as-is contracts recovered (hypotheses with confidence, verified by tests) as the baseline for breaking-change detection.
- Validation: consistency with standards, completeness vs inventories, breaking-change impact, interface security. Exit gate: every inventory item has a contract linked to a requirement, nothing crosses a boundary without one, skeletons compile, contract tests run, unforgeable approval, atomic commit. Light: contracts for changed boundaries only.

### 8.5 Test design
- Executable tests that fail first, written in the stack's framework, tagged with requirement/scenario/contract/decision IDs, approved and locked before code. Changing/weakening/deleting a locked test needs a change request; a wrong test is fixed via a light "test-defect" record (what is wrong, evidence, proof the verified requirement is unchanged, approved by the test approver role; checker confirms the requirement link and criterion are unchanged).
- Pre-code feasibility: interface skeletons come from Contracts so tests fail for the right reason; boundary-level tests (API, flows, data, migrations, quality checks) are fully written and locked before code; unit tests for internals are written during implementation red-green, the failing run recorded, tracing to locked requirement-level tests.
- Mapping: every requirement, quality scenario, abuse case, contract and migration is mapped to the lowest level that can verify it, with a coverage matrix; verification methods include non-code ones. Technique guides: boundary values, equivalence classes, error paths, state transitions, permission checks from the role-permission matrix, locale/time zone, concurrency where shared state exists. Coverage percentages are checked against plan goals but never the goal itself.
- Risk rating per requirement (impact × likelihood, with a mandatory "high" floor for money, personal data, security, data loss, irreversible decisions; user approves ratings) drives test depth, technique and review level.
- Oracle rule: expected values must trace to a requirement, example or stated rule; copying output from code and snapshot/generated expectations need a recorded decision. Test author ≠ implementer (different agent/tool where available, otherwise a fresh-context pass via the handoff files).
- Environments and data: decided here; local/CI/staging each creatable by one command; synthetic or anonymized data only; approved fakes/mocks listed as decisions; separate integration checks against real services. Environment safety guards: tests refuse to run against anything but approved test environments; production credentials never available to test runs; destructive tests need an explicit environment check.
- Quality checks: every quality scenario has a named check (load/stress with overload behavior, security incl. abuse-case and authorization tests, accessibility, failure/recovery, migration rehearsal) with pass threshold and where it runs (every commit / nightly / before release); performance results tracked against a baseline with tolerance; testability design decided in the plan (injectable clock, IDs, dependencies, deterministic seeds); compatibility matrix (browsers/devices/OS) decided and covered; external audit (pen test, third-party review) as a recorded verification method for high-risk requirements.
- Test tiers (fast every commit, slower nightly, heavy before release) with time budgets decided in the plan; test lifecycle statuses linked to requirements, orphan/stale tests flagged; flaky tests quarantined only through a recorded decision with owner and fix date; no skipped/disabled/weakened tests without a decision.
- UI/flow tests from the UI inventory: component and end-to-end tests, visual regression, accessibility checks, a decided selector convention.
- Test-quality control: test-reviewer role, mutation checks where the stack supports them, rejection of tests that pass without implementation, test code follows the same structure rules and golden examples.
- Approval from a generated test-plan summary; user reads tests of high-risk requirements plus a random sample. Test tooling adapters per stack (tags, running suites, coverage, mutation) are selected/generated in P1b with a dry-run. Light: tests for the changed behavior only, one verification per requirement, same lock rule, no mutation checks.

### 8.6 Risk review
- Before the threat model: decide assets and threat actors; impact/likelihood scales get project-specific anchors (amounts of money, numbers of users, any personal-data exposure), decided once and reused by tests, risk review and the readiness gate.
- Structured threat model (STRIDE-style) over the approved diagrams walking every trust boundary and data flow; failure-mode analysis for each component and external dependency; abuse cases checked against the design; an adversary role. The flow/dependency list is derived from contracts, the integration inventory and the API inventory; the checker fails when something exists there but not in the diagrams. Security guides in the kit are keyed to recognized standards/weakness lists with cited sources. Privacy analysis of personal-data flows (collection, purpose, location, retention, deletion, access; legal claims flagged for expert confirmation). Dependency/supply-chain risk covered.
- Risk register: each risk has ID, rating, links to component and requirement; each is the user's decision — mitigate (design change, requirement, task, test), accept (reason, owner, review date), avoid, transfer. High/critical are major decisions; acceptance of a high risk needs the security owner and the product owner. Mitigations become IDs of work and tests. Overdue accepted risks flagged.
- Operational readiness: observability tied to quality targets and SLOs, rollout/rollback per release slice and risky task (feature flags with owner and removal date, staged rollout), runbooks for top risks, recovery rehearsals; gaps become requirements or tasks.
- Threat model of the development process itself: protected paths, least-privilege agent access (no production credentials, limited commands, sandboxed runs), checker integrity (CI runs a trusted copy).
- Recurring checks calendar (backup-restore rehearsals, secret rotation, access reviews, accepted-risk reviews) runs in the same scheduled job as the dependency audit.
- Boundary: this stage covers design risk; code-level checks live in Verify + sync. Every CR carries a risk delta (only touched risks re-examined). Post-incident records feed the register, tests and decisions.
- Exit gate: every data flow and dependency covered, every risk has a decision, no unaddressed high risk, approval. Light: one structured pass over the changed parts.

### 8.7 Tasks
- Agent derives tasks from approved requirements, plan, contracts, locked tests and the risk register — never from its own idea of what is needed. Coverage is checked both ways (everything covered by a task; every task traces back).
- A task is one reviewable atomic change with a size limit set in the plan; over the limit means split. All work is a task with typed templates: feature code, migration, config/infrastructure, dependency addition, scaffold, test-support code, documentation sync, risk mitigation, runbook, spike. Anything that changes the repository must belong to a task.
- Task spec (no room for guessing): what (requirement IDs), where (exact files from the approved tree and scaffolds; create vs modify), how (decision IDs, golden example, approved packages, contracts), done (locked tests + checks), constraints (locked files, architecture rules), risk (mitigations, rollback), assignee type (agent or human), commit/header references, and the task's context pack (decision IDs it needs + global decisions that always apply; checker verifies the list covers all decisions touching its files).
- Latitude rule: the agent may decide only local, reversible details inside the specified pattern (private names, local variables, small internal helpers) and records them as implementation notes; anything structural (new file, dependency, public interface, changed behavior) stops and is raised. Scope guard: the checker fails any change outside the task's "where" list; discoveries become recorded tasks or decisions.
- Order: dependency graph (no cycles) grouped into waves of parallel tasks that do not touch the same files; walking skeleton first, then release slice 1, then later slices; a verification point ends each wave; human/external tasks (accounts, keys, approvals) are nodes the graph waits on. One branch per task, defined merge order, checks re-run after each merge, merge conflicts raised to the task owner.
- Rolling-wave detail: full specs for the current and next slice, outlines for later slices, re-derived and re-checked at slice start; a repository preflight confirms files, packages and contracts match reality before each task starts. Failure cap: after a set number of failed attempts a task is blocked and escalated with evidence.
- Review depth by risk rating: high-risk tasks get independent review; low-risk tasks get automated checks plus sampling. Approval from a generated summary; user reads high-risk specs plus a random sample. Task IDs stable; stale tasks superseded and re-derived; task status (ready, in progress, done, blocked) is derived by the checker.

### 8.8 Readiness gate
- Runs before each release slice (walking skeleton and slice 1 first), automatically re-runs when an upstream document changes, plus the lightweight per-task preflight.
- Document checks: all upstream docs approved and not stale/superseded/"needs review"; every vision statement covered; every requirement has a verification; every task traces back and every decision, contract, locked test and mitigation is covered by a task; no parked items or unresolved decisions; every risk has a decision; locked tests exist and fail for the right reason; dependencies on the allowlist; skills approved; the slice's task specs complete; evidence-dependent decisions not past review date; external prerequisites (accounts, keys, domain, budget, contracts) available.
- Machinery checks: trusted checker in CI passing its own tests; protected paths and branch protection active; agents least-privileged with no production credentials; environments creatable with one command; scaffolds and golden examples exist; adapters pass dry-runs; scheduled audit job set up; approver roles filled in; approvals verifiably authentic.
- Output: a readiness report (what passed/failed, source document/decision, stage to return to) listing also what was not machine-verified. A check can be waived only by a recorded decision (approver, reason, risk accepted, expiry; high-risk waivers need security owner + product owner); expired waivers are flagged. A checker bug has its own "checker-defect" path (log, fix with test) and is never a waiver. The gate is read-only. Lane profiles define which checks apply to each work lane and which follow-ups are deferred with time limits.
- Existing code: ratchet baseline — current violations are recorded as known debt; the checker fails only on new or worse violations; debt reduction is tracked as tasks.
- Process metrics generated from state (time per stage, bounce-backs, waivers, failed gates, retries).

### 8.9 Implementation
- Per-task loop with evidence stored per step: (1) preflight; (2) load only the task's context pack; (3) create files from scaffolds; (4) red — write unit tests for internals, record a failing run; (5) green — implement within the latitude rule copying golden examples; (6) run the task's checks (locked tests, architecture and layout rules, smell/scope checks, dependency allowlist, secrets scan, operational hooks — logging/metrics/alerts that apply); (7) update headers, unit tags, feature doc and implementation notes; (8) self-review against the spec, then separate review by risk level; (9) one atomic commit. Anything the spec does not cover: stop and raise.
- Code headers and tags (language-neutral machine-readable syntax in comments; sidecar file where comments are impossible): file header with purpose, references (doc, requirement, decision, contract, task), lock status, and the instruction "do not edit directly; change and approve the reference docs first (change request), then update through a task"; one-line `@impl` tags on each public unit pointing to the doc section/requirement; private helpers need no tags. The checker (not the agent) verifies tags resolve to approved, non-superseded docs, every public unit and file has them, and tests tagged with a requirement execute the code tagged with it (coverage linkage).
- Locking: status in the header and a registry; the trusted checker fails any change to a locked file unless it comes from a task with an approved change request; only the listed files unlock and re-lock at commit; new files are locked at the first approved commit. Shared files (route registries, DI wiring, configuration, index files, menus) are designated integration points that tasks may change only in a defined way (e.g. append one entry in a marked region). Generated code is marked "generated", never hand-edited, regenerated from its source, checked for freshness.
- Commits: one finalized task per commit (code, tests, headers, docs sync, migrations for that task and nothing else); fixed message format (type, task ID, requirement and decision IDs, summary); pre-commit and CI block failing checks, out-of-scope files, missing task ID; no work in progress on the shared branch; rollback = revert one commit.
- Feature docs: skeleton generated from approved docs when tasks are derived, completed per task; a sync check confirms every tag resolves and every documented unit exists in code. Review standard: spec match and scope first; checks and evidence; decisions and patterns; code health and readability; meaningful tests (oracle rule); security basics; headers and docs updated. Fast local check mode during work; full set in CI; each with a time budget. Repeated review findings trigger a proposed update to a skill or golden example (approved as a decision). Each module has a named owner derived from the structure and approver roles.
- Scaffolds create new files and modules; golden examples are copied; the dependency allowlist is enforced.

### 8.10 Verify + sync
- Full run (not just the fast tier): all locked tests; quality checks against the load profile and thresholds; mutation checks where supported; code-level security (static analysis, dependency and license scan, secrets scan, authorization tests from the role-permission matrix); accessibility and compatibility matrix; migration rehearsal and rollback drill; architecture/layout rules; generated traceability matrix. Evidence pack per slice produced only by the trusted CI runner with provenance (commit, runner, timestamp, tool versions), stored where agents cannot write, redacted under the secrets/personal-data rule, never overwritten, linked to commit range, requirement IDs and environment; a requirement becomes "verified" only when its evidence exists; external audit findings attached.
- Human acceptance: checklist generated from requirements verified by demonstration/user acceptance; approver roles run and record pass/fail. Generated release risk statement (open and accepted risks, active waivers, known issues, rollback plan, unverified items). Go/no-go = unforgeable approval; no-go bounces each failure to its stage. A requirement that fails acceptance is fixed, deferred through a change request, or waived as a decision; none is silently dropped.
- Release engineering (decided in the plan): versioning scheme; build once and promote the same artifact; software bill of materials and build provenance; rollback proven in rehearsal before the first release. Rollout per the plan's rollout/rollback plan (staged/flagged) with post-deploy smoke checks and monitors tied to quality targets, rollback if they fail.
- Sync: statuses move to implemented/verified; feature docs, diagrams, API and schema docs checked against code and corrected through the normal flow (derivable docs are generated; hand-written prose limited to purpose and behavior); decision review-by dates and risk register updated; changelog and release notes generated from records; regulated projects can export an audit report. Retrospective captures changes to skills, golden examples and the kit as proposals for approval.
- Operate and learn: production reports compare real behavior with quality targets/SLOs; an outcome review after a set time compares results with the vision's success measures; misses open new visions, CRs or risk updates. Light: tests and checks for changed parts, short evidence pack, acceptance for changed behavior only.

## 9. The checker

- One self-contained binary built from one source for Windows/macOS/Linux. CI runs a pinned, hash-verified copy agents cannot modify; checker releases are signed with a published hash; works offline except audit commands; sends no data anywhere.
- Declarative rule files in the kit plus a small set of built-in checks (schema validation, graph traversal, signatures, diffs). Stack-specific rules call adapters that report in the same format. Proven tools (secrets, license, static analysis, dependency audit) are wrapped through adapters with normalized output; only workflow-specific rules are built. Every rule has test cases and a mutation-style test pass (deliberately broken documents prove each rule catches them); every rule names the document/decision it enforces. Core rules (approval authenticity, protected paths, locks, secrets scanning, evidence provenance) cannot be overridden or disabled by project settings; tunable rules (thresholds, sizes) change only through a recorded decision; new rules from a kit upgrade start in warn-only shadow mode with a report before enforcement.
- Modes: fast local (changed files only), pre-commit (staged change), full CI (everything; the only result that counts for merge, gates, evidence), scheduled (dependency audit, review-by dates, risk reviews, waiver expiry, recurring checks calendar). Same rules in every mode.
- Output: JSON report + short human summary; each finding has rule ID, severity, location, what is wrong, decision/requirement enforced, and next action (fix here / upstream issue / decision needed; never a waiver by default); exit codes distinguish pass, fail, checker error. Every gate/release report lists what was not machine-verified.
- Commands include `status` and `next`: computed from the documents, they say where each vision/module is, what is blocked, which roles must run, and the next allowed action — so every tool behaves the same. Also `approve` (signing helper, works on Windows), `init`, `upgrade`, `explain`.
- State: derived from the documents on every run with a content-hash-invalidated cache; no separate database; `state.yaml` is generated.
- Schema: JSON Schema per document type, versioned with the kit; each document records its schema version; the kit's upgrade step migrates old documents. Document types: vision, requirement, decision, contract, plan, task, risk, test-record, change-request, waiver, approval-record, evidence-pack, gate-report, glossary-entry, upstream-issue, spike, incident-record, retro. Example decision front matter: `schema, id, title, status, tier, reversibility, depends_on, supersedes, drivers, assumptions, review_by, approved_by[{role, ref}]`.
- Root of trust: approvals are signed commits/tags verified against a roles file mapping keys to roles; changing the roles file needs existing approvers' signatures; key rotation, revocation and lost-key recovery are defined; agents never hold approver keys; agent commits have distinct identities.
- Language-aware smell rules (configurable word lists, supports Bengali); Windows first-class (paths, line endings, hooks that do not depend on a Unix shell); performance benchmarked in the pilot.

## 10. Tool adapters

- Neutral source of truth in the kit: root `AGENTS.md`, roles as plain markdown, skills in the SKILL.md format. A thin adapter per tool generates native files (entry file, agent definitions, skills in the paths that tool reads); generated files are marked "generated, do not edit" and the checker verifies they match the source. Tool-specific extras (e.g. hooks) live only inside the adapter.
- Minimum for any tool: read files, run commands, edit files, follow `AGENTS.md`. Optional with fallbacks: no subagents → role prompts run as sequential fresh-context passes; no skills support → entry doc names the file to read; no hooks → pre-commit and CI block; no MCP → commands or the user supply the information. Enforcement never depends on a tool feature.
- Compatibility matrix per adapter with two levels: **verified** (adapter exists, conformance scenario passed, tool version recorded, re-tested when the version changes) and **baseline** (works through `AGENTS.md` and commands only, untested, stated as such). A conformance scenario is a scripted tiny vision that must reach a blocked gate using only the kit.
- First version targets four families — Claude Code, Codex CLI, Gemini CLI, Cursor/GitHub Copilot — written and tested during the pilot; other tools start at baseline. If time is short, fully verifying two beats half-verifying four.

## 11. Roles and skills catalog

- One markdown file per role with a fixed contract: purpose, stage, what it may read, what it produces, what it must never do (decide, approve, touch protected paths), checklist, skills used, report format, declared permissions (read-only / writable paths; enforced by adapters where possible, otherwise detected by the checker), and capability tier (deep reasoning / standard / fast; each adapter maps tiers to that tool's models; the neutral source never names vendor models). Roles propose and report; only the user approves.
- Doer roles: interviewer, impact-analyst, requirements-drafter, plan-author, contracts-author, test-author, task-deriver, implementer, dependency-vetter, doc-sync, release-coordinator. Reviewer roles: vision (architecture, data, security, UX, impact), requirements (testability, ambiguity, conflict, coverage), plan (adversary, consistency), contracts, test, risk, task, code. Lenses (reviewers that load generated stack skills): frontend, backend, system-design, security, test, ui-ux, pr-review. A reviewer is never the same pass as the author of what it reviews. A kit table maps stage, size and touched areas to the roles that must run.
- Each reviewer role has role evals: seeded-defect cases it must flag, run when the kit or a tool version changes, with a recorded detection rate; a role is untrusted until it passes.
- Core skills (tech-independent): interview-technique, assumption-ledger, reverse-test, release-note-faq, decision-brief, trade-off-comparison, threat-modeling, risk-rating, requirement-writing, test-design-techniques, task-spec-writing, review-standard, change-request, bounce-back, evidence-and-citation. Catalogs (markdown with structured front matter + prose, sources cited, owner, version, review date, change log): patterns per layer, area guides, quality checklist, API and database guides, security guides, test technique guides, software-type profiles (web service, mobile, CLI, library, data pipeline, embedded, AI features), work-lane definitions. Generated per project: stack skills, golden examples, layout rules, architecture-rule and test-tooling adapters.
- Upkeep: catalog changes follow the workflow itself (proposal, review incl. an independent tool, approval); retrospective lessons and repeated review findings feed proposals; entries past review date are flagged; a project records the catalog version it used. Role/skill files stay short with detail files loaded on demand (checker enforces a size limit). Project-specific roles/skills are allowed under the same contract and may not override a core role's "never" rules. Interaction language and document language are separate project settings (schema fields English; free text any language; glossary maps terms). Human "approver roles" and agent roles are named differently in the glossary. A `init` command, a human quick-start, and a light path for small solo projects ease adoption.
- First-version content: all roles, core skills, structural catalogs (area guides, quality checklist, formats) and one software-type profile written in depth (web service, matching the pilot); other profiles are stubs listing what they would cover. Entries are marked "drafted by the kit author, to be validated in the pilot" until a project has used them.

## 12. Kit upgrade

- Semantic versions (breaking, feature, fix). `upgrade` first does a dry run and writes an upgrade report: changes in rules, schemas, roles, skills, catalogs, adapters; documents needing migration; new rules that would fail today (shadow results); catalog changes that could affect past decisions.
- Applying an upgrade is itself a task through the normal flow: signed approval (it changes protected paths), tracked migrations, one atomic, revertible commit. A release slice in progress stays pinned to the kit version it started with and moves only at a slice boundary. Checker releases are verified by signature and hash before use.

## 13. Pilot and build order

- **Pilot:** a small real web service or web app with a database that the owner actually wants, built end to end through every stage, including a change to an approved vision, one bug-fix lane and a light-mode change.
- **Success criteria (defined before the pilot):** the project completes through verification with real evidence; a sample audit of code against the decision log finds no silent decisions; improvised packages/folders/patterns are caught; time and effort per stage is acceptable to the owner (threshold set up front); every light mode tried at least once; role evals and conformance scenarios pass on at least two tools; the retrospective yields a concrete list of kit changes. Results decide what is trimmed, tightened or kept.
- **Build order:** a thin working slice first — schemas for a few document types, the checker core (schema validation, traceability graph, approvals, protected paths, `status`/`next`), the entry file, and the vision and plan stage docs with their roles — then widen stage by stage with the pilot (requirements, contracts, tests, risk, tasks, implementation, verify), trying each on the pilot before writing the next. The kit is built with its own workflow: its decisions are logged and the checker has its own tests.
- **Scope of the implementation plan:** the thin working slice is planned in detail; every later phase (one per remaining stage, adapters, catalogs, upgrade path) is planned as an outline gated on pilot results. Planning the whole design in detail up front would contradict "try each on the pilot before writing the next".
- **Bootstrap:** until the checker core exists, the kit is built under manual discipline using the same templates, decision log and approvals, done by hand. The checker core is the first component built; from then on the kit is built under its own checker (self-hosting).
- **Acceptable-effort threshold:** the first plan task is to obtain the owner's threshold for "acceptable time and effort per stage" before the pilot starts; it is recorded as a tunable pilot criterion.

## 14. What is left to the builder

- Implementation language for the checker (a self-contained binary such as Go or Rust), repository layout of the kit, exact JSON Schema fields beyond the decision example, the rule-file format details, the exact tag/header comment syntax, the exact front-matter layout of every document type, the exact set of checker commands' flags, the review-packet/findings-file format, scaffold and golden-example content, and the content of the first catalogs.
- Choice of signing mechanism details (SSH vs GPG), roles-file format, and the approve-helper's UX.
- Which size limits, attempt caps and round caps to default (the doc says "a set number" / "about 3"; the builder picks defaults and records them as tunable rules).
- Per-tool adapter specifics, to be checked against each vendor's current documentation.

## 15. Open items

- Which kind of pilot project exactly (the owner has chosen "small web service or web app with a database"; the specific project is not named).
- Which specific project the pilot builds: the owner chose to name it themselves but has not yet given the idea. The implementation plan must not start the pilot until it is given.

## 15a. Decided by the owner after the builder check

- Approver setup for the first project: the owner alone holds all approver roles (product owner, tech lead, security owner, test approver) with one signing key kept out of reach of agents. Roles stay separate in the roles file so people can be added later by a change signed by the owner.
- Git host: GitHub with GitHub Actions for the pilot (chosen by the owner).
- Hosting: the pilot repository and CI live on a git host with CI (branch protection, signed-commit verification, hosted runner). The trusted, pinned checker runs on that CI; evidence is stored as CI artifacts or releases that agents cannot write; protected paths use the host's branch protection.
- Note on trust: "unforgeable approvals" protect against agents, not against the owner. A solo owner holding all roles is acceptable for that threat; the design does not claim to defend against the owner.

## 16. Calls made by the author (owner to check)

- Release notes and changelog are generated from task/requirement records, never hand-written; evidence packs are kept for the project's life, summaries in the repo and large artifacts in a referenced store.
- Light mode for each stage as described (vision: short file, no release note, one round; requirements: plain list, no load profile; plan: reuse skills; test: changed behavior only; risk: one pass; tasks: short list; gate: documents for the change + preflight; implementation: header + tags for new public units, no feature-doc update; verify: short evidence pack).
- Flaky tests quarantined only via a recorded decision with owner and fix date.
- The risk scale is shared by tests, risk review and the readiness gate; supply-chain risk is covered in risk review; non-technical risks (schedule, team, budget) are recorded only if raised.
- Task IDs are stable, stale tasks are superseded and re-derived, task status is derived by the checker; the gate is read-only; slice-2+ gates reuse machinery checks unless the checker/rules/access changed.
- Contracts are versioned in their own right; stacks without a mature spec format use a structured document in the same front-matter format.
- Tool-specific extras are allowed only inside adapters; adapters are generated by one command; unverified findings (hooks, MCP per tool, Claude Code's `AGENTS.md` handling) are recorded as "to verify per adapter".
- Hooks and MCP recommendations are optional adapter content, never requirements.
- Catalog entries drafted by the author are marked unvalidated until used; human approver roles and agent roles have separate names.
- The checker never calls an AI tool; its stack-adapter interface reports in one common format; performance benchmarked in the pilot.
- Dependency "bundle" classification (common low-risk vs major) uses the mandatory major floor plus agent proposal confirmed by the user.
- Checker language: Go, shipped as prebuilt, signed binaries for Windows/macOS/Linux, so users need no toolchain to use the kit (only the kit's own builders need Go). The builder may revisit this if a strong reason appears, and must record it as a decision.
- Question UX: plain-text numbered options with a recommendation, a free-text option and "help me decide" are the universal fallback in any tool; a tool's structured question UI is used where its adapter supports it. Pause/resume and progress come from the checker's state, not from the tool.
- First two verified adapters if time is short: Claude Code and Codex CLI, because their formats differ most (Markdown + YAML vs TOML, subagents automatic vs on request), which tests the neutrality of the design. The owner can change this.

## 17. Unverified claims

- Tool conventions (as of research on 2026-11-26, mostly secondary sources): `AGENTS.md` read by Codex, Cursor, Copilot; Gemini CLI needs a setting; sources conflict on Claude Code; SKILL.md is an open standard donated to the Agentic AI Foundation with differing discovery paths per tool; subagent file formats differ (Claude Code and Gemini CLI Markdown + YAML, Codex TOML, Codex spawns subagents only on request). Hooks and MCP support per tool were not verified. Each adapter must be checked against the vendor's current documentation.
- Requirements-engineering references (EARS, ISO 29148 qualities, SLO practice, characterization tests, spec-driven tools) were taken from secondary guides; the standards' exact wording was not checked. No source was found on how to write a load profile; that part is the author's design.
- The "one-way vs two-way door" idea attributed to Amazon rests on forum posts and was not used as a rule.
