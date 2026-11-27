# Project types and project situations

Reference for `AGENTS.md` sections 1 and 4. The stages never change; what changes is what each stage must ask about and record. At Stage 3 step P1 the project type is recorded as a decision; read the matching section below at Stages 2, 3, 5, 6 and 10. A project can be more than one type (a web service plus a mobile app): use every matching section.

Each section lists what changes in: **Requirements** (Stage 2), **Quality targets**, **Architecture** (Stage 3 pattern candidates), **Tests** (Stage 5), **Risks** (Stage 6), **Release and verify** (Stage 10). Patterns named here are candidates to rate with the user, never defaults.

## 1. Project types

### Web service or web app
- **Requirements:** actors and roles, UI inventory (screens, flows), API surfaces, sessions, browser support.
- **Quality targets:** response time at a percentile under the load profile, availability, accessibility level, page weight.
- **Architecture:** layered, hexagonal (ports and adapters), modular monolith, services; server-rendered vs client-rendered UI.
- **Tests:** API and contract tests, end-to-end flows, accessibility checks, load tests against the load profile.
- **Risks:** injection, broken access control, session theft, cross-site attacks, abuse and scraping, data exposure in logs.
- **Release and verify:** staged rollout or feature flags, smoke checks, monitors, database migration rehearsal, rollback.

### Mobile app
- **Requirements:** platforms and minimum OS versions, offline behavior, permissions (camera, location), push notifications, store policies.
- **Quality targets:** cold start time, battery and data use, crash-free sessions, app size.
- **Architecture:** native vs cross-platform, state management pattern, local storage and sync strategy, backend contract.
- **Tests:** device and OS matrix, offline and poor-network cases, permission denied cases, UI tests per screen.
- **Risks:** insecure local storage, store rejection, old app versions still calling the backend, privacy labels.
- **Release and verify:** store review time, phased rollout, forced-update policy, backward-compatible APIs for old versions.

### Command-line tool
- **Requirements:** commands, flags, input and output formats, exit codes, configuration files, supported shells and OS.
- **Quality targets:** start-up time, memory, behavior on large input, clear error messages.
- **Architecture:** command dispatcher, core library separated from the command layer, plugin points if any.
- **Tests:** golden-output tests per command, exit-code tests, cross-OS paths and line endings, piped and non-interactive use.
- **Risks:** destructive commands without confirmation, unsafe file paths, shell injection, credential files.
- **Release and verify:** versioning, packaging per OS, install and upgrade test, changelog.

### Library or SDK
- **Requirements:** public API surface, supported language and runtime versions, error behavior, thread safety.
- **Quality targets:** API stability, performance budgets, package size, dependency count.
- **Architecture:** small public surface, internal modules hidden, extension points; semantic versioning policy is a decision.
- **Tests:** public API contract tests, compatibility matrix, examples in the docs run as tests.
- **Risks:** breaking consumers, transitive dependency conflicts, license compatibility for users.
- **Release and verify:** semantic version bump, deprecation notices, migration guide, published docs.

### Data pipeline or analytics
- **Requirements:** sources, schedules, data contracts, freshness, retention, lineage, who consumes outputs.
- **Quality targets:** freshness, completeness, accuracy checks, run time, cost per run.
- **Architecture:** batch vs streaming, ELT vs ETL, idempotent stages, partitioning, reprocessing strategy.
- **Tests:** data quality checks (nulls, ranges, uniqueness, row counts), fixture datasets, schema-change tests, rerun tests.
- **Risks:** silent bad data, schema drift upstream, personal data in outputs, runaway cost.
- **Release and verify:** backfill plan, shadow run against the old pipeline, data diff, rollback of outputs.

### Embedded or hardware-adjacent
- **Requirements:** target hardware, timing limits, power, memory, safety functions, update method, environment (temperature, connectivity).
- **Quality targets:** worst-case timing, memory ceiling, power budget, mean time between failures.
- **Architecture:** bare metal vs real-time OS, hardware abstraction layer, state machines, watchdogs.
- **Tests:** unit tests on host, hardware-in-the-loop, fault injection, long-run soak tests.
- **Risks:** bricked devices on update, physical safety, field recall cost, regulatory certification. Safety claims need expert confirmation.
- **Release and verify:** signed firmware, staged field rollout, rollback image, certification evidence.

### ML or AI-feature product
- **Requirements:** task definition, acceptable error rates per case, human review points, refusal and fallback behavior, data sources and consent.
- **Quality targets:** evaluation metrics on a fixed evaluation set, latency, cost per request, drift limits.
- **Architecture:** model hosted vs called as a service, prompt and model versioning, retrieval design, guardrails, fallback path.
- **Tests:** evaluation set with expected outcomes (the oracle rule still applies), adversarial and prompt-injection cases, bias checks, regression on model change.
- **Risks:** wrong or harmful output, prompt injection, data leakage, vendor change or deprecation, cost spikes.
- **Release and verify:** evaluation report per model or prompt version, shadow or limited rollout, monitoring of quality and cost.

### Game
- **Requirements:** core loop, platforms, input methods, progression, monetization (if any), save data.
- **Quality targets:** frame rate on minimum hardware, load times, memory.
- **Architecture:** engine choice, entity-component or object model, asset pipeline, networking model for multiplayer.
- **Tests:** play-test sessions as human acceptance, automated tests for rules and save data, performance captures.
- **Risks:** cheating, save corruption, store policies, age ratings.
- **Release and verify:** platform certification, patches, save-data migration.

### Desktop app
- **Requirements:** operating systems, install and update, file associations, offline use, accessibility.
- **Quality targets:** start-up time, memory, installer size.
- **Architecture:** native vs cross-platform framework, local storage, update mechanism.
- **Tests:** OS matrix, install, upgrade and uninstall tests, UI tests.
- **Risks:** unsigned binaries, auto-update compromise, local data exposure.
- **Release and verify:** code signing, staged update channel, rollback to the previous version.

### Infrastructure or DevOps
- **Requirements:** environments, capacity, access model, recovery objectives (how much data may be lost, how long may it be down), compliance.
- **Quality targets:** recovery time and recovery point, provisioning time, cost ceiling.
- **Architecture:** infrastructure as code layout, environment promotion, network zones, secret management.
- **Tests:** plan or dry-run review, policy checks, disaster-recovery drill, restore test.
- **Risks:** destructive apply, leaked credentials, drift between code and reality, cost overrun. Every production change needs explicit user confirmation.
- **Release and verify:** change window, dry run first, apply to staging then production, rollback plan tested.

### Documentation, content or non-software project
- **Requirements:** audience, purpose of each piece, tone, formats, review owners, sources that must be cited.
- **Quality targets:** reading level, accuracy (every claim sourced), accessibility, word or page limits.
- **Architecture:** information structure (sections, navigation), style guide, publishing pipeline.
- **Tests:** review checklists, link checks, fact checks against sources, reader tests. Verification is often inspection or demonstration rather than automated tests.
- **Risks:** wrong facts, copyright, outdated content, sensitive information.
- **Release and verify:** final review, publish, owner sign-off. Stages 4 (contracts) and 9 (implementation) become "structure" and "writing".

## 2. Project situations

### New project (greenfield)
The user decides stack and conventions at Stage 3 P1. Plan a walking skeleton first.

### Existing project (brownfield)
Run **Stage 0 Adopt** (`stages/00-adopt.md`) for the area the next change touches, before Stage 1. In short: a read-only survey, baseline decisions you confirm, a scoped area, baseline requirements and contracts marked as hypotheses with confidence, existing tests mapped and characterization tests added, known debt listed, no code changed.

Rules that hold for the whole project: adoption is incremental (document only what you touch); add workflow headers and tags only to files a task touches; use `agents/impact-analyst.md` on the touched area (callers, data, tests, deployments); existing rule violations are known debt and only new or worse ones fail.
### Several parts or repositories
One workflow runs a single project, a monorepo of many parts, or a workflow home plus separate part repositories. Follow `rules/13-multi-part.md`: record the layout and a parts list in `docs/PROJECT.md`, give every task a `part`, give every contract a `provider` and `consumers`, and order tasks producer first. Separate part repositories get a short pointer `AGENTS.md` (`docs/_kit/templates/part-repo-pointer.md`).

### Solo or team
Approvers are listed in `docs/PROJECT.md`.
- **Solo:** the one approver approves everything.
- **Team:** each document type has one or more approvers. When several approvers are named, the rule in `docs/PROJECT.md` applies (default: all named approvers). On disagreement, the tie-breaker named there decides; the agent records every approver's words in the `approved` line.
- An agent never approves, and a person never approves their own review finding as resolved on another person's behalf.

### Small or large
- **Small:** light mode (defined per stage in `AGENTS.md` section 4). Same gates, shorter documents.
- **Large:** split the vision into parts with their own visions (`V-001` platform, `V-002` billing, ...), or one vision with modules. Write one project plan with global decisions and module plans that inherit it. Use subfolders per module (`docs/requirements/billing/`). Contracts and tasks follow rolling waves: full detail for the current and next slice only.
