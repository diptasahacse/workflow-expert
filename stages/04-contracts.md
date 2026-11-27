# Stage 4 Contracts

> Stage guide. Read `AGENTS.md` first. Common to every stage: start with the size check (`rules/08-size-validation-lanes.md` 8.1); end with validation rounds (8.2), the self-check (`AGENTS.md` 3.4), approval (`rules/06-approval-change-audit.md` 6.1), an INDEX update and a commit. Roles are in `agents/`, kit skills in `skills/kit/`, templates in `docs/_kit/templates/`.

**Purpose.** Fix the exact shape of every boundary where two parts meet. Nothing crosses a boundary without a contract.

**Inputs.** Approved plan and decisions (API style, data entities, folder tree); requirements (inventories, role-permission matrix, data classification, quality targets).

**Steps.**
1. **Inventories first,** each item linked to a requirement: operations per surface, entities and access patterns, events, integrations, modules, configuration, UI screens and components (or the type's equivalent: commands, public library API, data outputs, hardware interfaces).
2. **Project API standard,** each rule a decision: error model and error catalog, naming, pagination, authentication, idempotency, rate limits, response shape, data conventions (time and time zones, money and precision, identifiers, enums, nullability, limits). A deviation for one API is a recorded decision.
3. **One contract per inventory item:** external APIs (a machine-readable spec in the chosen format, such as OpenAPI, GraphQL SDL, protobuf or AsyncAPI); the database schema from approved entities; events and delivery rules; integrations; module interfaces; the configuration contract (every setting and environment variable: type, default, where read, secret or not); the UI contract (component interfaces, design tokens, screen data).
4. Each operation states allowed roles (checked against the matrix) and resilience (timeout, retry, idempotency, rate limit, expected latency tied to quality targets). Fields carry classification tags that drive redaction, encryption and retention.
5. **Versioning policy** first. Contracts carry a version (`C-NNN@1`). A breaking change is a major decision with a migration note and the affected consumers; old versions stay, marked `superseded`.
6. **Migrations:** forward and rollback, from approved schema changes, classified additive, risky or destructive. Destructive or data-changing migrations are major irreversible decisions with a backup step and a tested rollback; risky ones use expand, copy, switch, remove.
7. **Mocks and skeletons:** approved fakes for external systems (each a decision); interface stubs that fail with "not implemented" and carry code headers. If no code exists yet, the contract lists them and Stage 7 creates them as tasks.
8. **Rolling wave:** foundation and shared contracts complete first; slice contracts just before each slice, checked against earlier ones.
9. Existing projects: recover as-is contracts as hypotheses with confidence, confirmed by tests, as the baseline for breaking-change checks.

**Multi-part projects.** Every contract names its `provider` part and its `consumers`. A boundary between two parts is always a contract; a breaking change names every consumer part and the order in which they migrate.

**Outputs.** `docs/contracts/C-NNN-<slug>.md` (template `contract.md`; kinds: api, schema, event, integration, module, config, ui, inventory, standard). A machine-readable spec sits next to it with the same ID (`C-NNN-<slug>.openapi.yaml`).

**Done when.**
- [ ] Every inventory item has a contract linked to a requirement.
- [ ] Every operation states roles and resilience; every field has a classification.
- [ ] Every breaking change and destructive migration has an approved major decision.
- [ ] Last round clean; user approved; INDEX updated; committed.

**Light mode.** Contracts for the changed boundaries only.

**Agents and skills.** `contracts-author`; `contracts-reviewer` (consistency with the standard, completeness against inventories, breaking-change impact, interface security). Skills: `decision-brief`, `bounce-back`.

**Bounce-back.** A missing entity, role or target goes to Stage 2; a missing pattern or API-style decision to Stage 3.

**Example.** `C-002` "Mark item bought": request, response, errors (`ITEM_NOT_FOUND`, `NOT_A_MEMBER`), allowed role "member", idempotent by item ID, timeout 2 s.
