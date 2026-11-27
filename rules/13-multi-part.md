# 13. Multi-part projects (several services, apps or repositories)

One workflow can run a single project, a product made of many parts in one repository, or a product whose parts live in separate repositories. The same ten stages, approvals and documents apply in all three. Only two things change: a **parts list**, and **how the agent reaches each part's code**.

## 13.1 Terms

- **Part:** one deployable or reusable piece of the product: a service, a web app, a mobile app, a shared library, an infrastructure module. A single-part project has exactly one part.
- **Workflow home:** the one repository (or folder) that holds the kit and every design document: `AGENTS.md`, `stages/`, `rules/`, `agents/`, `skills/`, `docs/`. There is exactly one workflow home per product.
- **Part location:** where a part's code lives: a folder inside the workflow home, or a separate repository.

## 13.2 The three layouts

| Layout | When | Workflow home | Part locations | Pointer files |
|---|---|---|---|---|
| **A. Single project** | One app or library | The project repo | The repo root (or `src/`) | none |
| **B. Monorepo** | Several parts, one repo | The monorepo | Folders such as `apps/<name>`, `services/<name>`, `packages/<name>` | none |
| **C. Workflow home plus part repos** | Several parts, each its own repo | A dedicated repo (for example `shop-platform`), holding documents and optionally `e2e/` | Sibling repos (`../shop-api`, `../shop-web`) | one per part repo (13.5) |

A single-part project is layout A with one part; nothing in this file applies to it beyond the one-row parts list. The user decides the layout at Stage 3 as a major decision (or at Stage 0 for an existing project); record it in `docs/PROJECT.md`.

How scale changes the work (not the rules):
- **Few parts (for example one backend, one web app, one mobile app):** one project plan is enough; contracts between the parts are the core of Stage 4.
- **Many parts (for example five services and three frontends):** several visions (one per business area), one project plan with global decisions plus module plans that inherit them, event contracts as well as request contracts, and strict slicing. Slice 1 is a thin flow across two or three parts, not every part.

## 13.3 The parts list

`docs/PROJECT.md` has a `Layout` row and a `Parts` row. The `Parts` row lists each part: name, type, location. Example:

```
shop-api     service   ../shop-api        (separate repo)
shop-web     web app   ../shop-web        (separate repo)
shop-mobile  mobile    ../shop-mobile     (separate repo)
```

or, in a monorepo: `orders service services/orders`, `admin web app apps/admin`.

Adding, renaming or moving a part is a decision; update the row in the same commit. Part names are lowercase words joined by hyphens and are unique.

## 13.4 Where the part shows up in documents

| Document | Field |
|---|---|
| Task | `part`: the part whose code the task changes. A task changes one part; a change across two parts is two tasks. Paths in `where` are relative to the part's root. |
| Contract | `provider`: the part that implements it; `consumers`: the parts that call it. A boundary between two parts is always a contract. |
| Baseline document (Stage 0) | `covers` entries are written `part:path`, for example `shop-api:src/checkout/`. |
| Decision, requirement, test plan | optional `parts` list when it applies to some parts only; no field means all parts. |

In a single-part project the field is `-` and may be left out.

## 13.5 Pointer file in a part repository (layout C)

Each separate part repo has a short `AGENTS.md` (and `CLAUDE.md`, `GEMINI.md` importing it) made from the template `docs/_kit/templates/part-repo-pointer.md`. It tells the agent:

1. Read the workflow home's `AGENTS.md` fully, then its `docs/PROJECT.md`, `docs/HANDOFF.md` and `docs/INDEX.md`. The relative path to the workflow home is written in the pointer file (default: sibling folder).
2. Work only on tasks whose `part` is this repo's part.
3. Never create or edit design documents here; raise upstream issues, change requests and decisions in the workflow home.
4. Commit messages use `<type>(TK-NNN): <summary>`, with the IDs in the body.
5. This repo's code location, test location and the stack skills to load (decided at Stage 3).

First-session check: confirm the relative path exists and contains `AGENTS.md` and `docs/INDEX.md`. If not, stop and ask the user for the path; never guess one. If the repo already has its own instruction files, merge by hand (the pointer first, the repo's own notes below).

Design documents, the approved-document hook (`hooks/`) and tool adapters for roles live in the workflow home; a part repo gets its own tool adapters generated from the home's sources (`rules/10-tool-setup.md`).

## 13.6 Task bookkeeping across repositories (layout C)

Code is committed in the part repo; status lives in the workflow home. Per task:

1. **Claim:** a `docs:` commit in the workflow home sets the task `in progress` (the lock).
2. **Work and code commit:** in the part repo, one atomic commit `<type>(TK-NNN): <summary>`.
3. **Done:** a `docs:` commit in the workflow home sets the task `done`, adds implementation notes and records the code commit as `<part>@<short hash>` in the task and in the evidence.

In layouts A and B the status change and the code commit are one commit, as before. If the agent is in a part repo and cannot reach the workflow home to write the status commits, it stops and asks.

## 13.7 Order across parts

- Producer before consumer: a consumer task `depends_on` the producer task that implements the contract version it needs (`C-004@1`).
- A contract version must be approved and its tests locked before any consumer task is derived against it.
- Contract tests are written on both sides: the provider verifies it honors the contract; each consumer verifies it uses it correctly.
- Waves may span parts. Two tasks in different parts never share files; tasks in the same part follow the usual wave rule.
- External or human tasks (create the repo, set up CI, provision environments) are nodes in the graph like any other task.

## 13.8 End-to-end checks, shared code, local run

- **Cross-part end-to-end checks and the "run everything locally" setup** live in the workflow home under `e2e/` by default (a decision at Stage 3 may place them elsewhere). They are part of the test plan and are locked like other tests.
- **Shared libraries** are their own part (their own repo in layout C). Creating one is a major decision, because every consumer is coupled to its versions.
- **Release order:** providers before consumers, by contract version.

## 13.9 Changes that cross parts

The change flow (`rules/06-approval-change-audit.md` 6.3) is unchanged and runs in the workflow home. The impact map follows a contract's `consumers`, so a change to `C-004` lists every affected part. The result is documents with new IDs or contract versions, then tasks per part in producer-first order. A breaking change names every consumer part and the order in which they migrate.

## 13.10 Reserved names in the workflow home

These names at the root of the workflow home belong to the kit: `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `stages/`, `rules/`, `agents/`, `skills/`, `hooks/`, `docs/`, and `prototypes/` (prototype lane, `rules/08-size-validation-lanes.md` 8.3). The folder tree decided at Stage 3 (and the area chosen in Stage 0) must not use them for application code. Nested folders are fine (`apps/web/docs/` is not a clash).

Suggested defaults for layout B, overridable by decision: `apps/`, `services/`, `packages/` for parts, and `tests/` or the part's own test folder for tests. Layout A: application code in `src/` unless the project already has a structure.

An existing project that already has a root `docs/` or its own `AGENTS.md` must resolve the clash at Stage 0 as a decision (for example move its docs under `docs/legacy/` or rename), never by overwriting.

## 13.11 Checks

`doc-sync` and the documentation audit also check:
- every task's `part` exists in the parts list;
- every contract's `provider` and `consumers` exist in the parts list;
- commits in a part repo name a `TK-` ID that exists in the workflow home and whose `part` is this repo's part;
- every task marked `done` records its code commit hash (layout C).

## 13.12 Limits

- Cross-repo atomicity is by convention: the two commits per task (13.6) are not enforced.
- The relative path in a pointer file assumes the repos are checked out side by side; the first-session check catches a wrong path but does not fix it.
- Tool behavior (whether a tool follows a pointer to another folder, whether it may read outside its project folder) varies and is unverified; if a tool cannot read the workflow home, give it the files or open it at a parent folder, and tell the user.
