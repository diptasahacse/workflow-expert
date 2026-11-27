# 5. Documents: IDs, front matter, status, traceability, index

### 5.1 IDs, numbering and file names

File name: `<ID>-<slug>.md`, the slug in lowercase words joined by hyphens (`R-004-add-item.md`). Numbers have three digits (four after 999) and grow by one per prefix across the whole project, including subfolders. **One ID per file: every file takes its own next number, even when several files belong together (the four notes of one vision are N-001, N-002, N-003, N-004, not four times N-001).** IDs are never reused, even for abandoned documents.

| Prefix | Document | Folder |
|---|---|---|
| `V-` | Vision | `docs/visions/` |
| `N-` | Vision note: interview log, assumptions, open items, research note, release note | `docs/visions/` |
| `A-` | Assumption entry, inside an assumptions note | `docs/visions/` |
| `S-` | Scenario (reverse test) | `docs/scenarios/` |
| `R-` | Requirement (sub-IDs `R-004.1`) | `docs/requirements/` |
| `P-` | Plan | `docs/plans/` |
| `D-` | Decision (also waivers, quarantines, risk acceptances, baseline decisions) | `docs/decisions/` |
| `C-` | Contract (versioned `C-003@2`) | `docs/contracts/` |
| `T-` | Test plan | `docs/tests/` |
| `K-` | Risk register and threat model | `docs/risks/` |
| `TK-` | Task | `docs/tasks/` |
| `CR-` | Change request (also test-defect records) | `docs/changes/` |
| `UP-` | Upstream issue (bounce-back) | `docs/changes/` |
| `E-` | Evidence pack, readiness report | `docs/evidence/` |
| `F-` | Feature document (living: what a feature does now) | `docs/features/` |

**Taking a new ID.** Next number = the highest number with that prefix in `docs/INDEX.md` and in the folder, plus one. **Reserve it** by adding the INDEX row (status `draft`) in the same commit that creates the file. In a team working on parallel branches, the ID first merged to the main branch keeps its number; the other is renumbered before merge (file name, `id`, and every reference). A large project may give each module a subfolder (`docs/requirements/orders/R-012-cancel-order.md`); IDs stay unique project-wide.

### 5.2 Front matter

```yaml
---
id: R-004
title: Add an item to a list
status: draft          # draft | proposed | approved | superseded | abandoned
approved:              # filled only on approval: <approver>, <YYYY-MM-DD>, "<the approver's words>"
traces: [V-001]        # IDs this document comes from
---
```

| Document | Extra fields |
|---|---|
| Vision | `size` (light/full), `parked_for_plan` (list), `decisions` (list) |
| Plan | `size` (light/full) |
| Requirement | `priority` (must/should/could), `actor`, `verification` (test/inspection/demonstration/analysis/external-audit), `slice` |
| Decision | `tier` (major/minor), `reversibility` (reversible/costly/irreversible), `depends_on`, `supersedes`, `review_by` |
| Contract | `version`, `kind` (api/schema/event/integration/module/config/ui/inventory/standard), `provider` and `consumers` (parts; multi-part projects) |
| Test plan | `locked` (yes/no), `test_files` (list) |
| Risk register | `scale` (where the rating anchors are) |
| Task | `type`, `depends_on`, `where` (list of files, relative to the part root), `risk` (low/medium/high), `assignee`, `part` (multi-part projects: `rules/13-multi-part.md`), `size` (optional S/M/L, set by the user) |
| Change request | `affects` (list), `kind` (change/test-defect) |
| Evidence pack | `kind` (slice/task/readiness), `commits` |
| Feature document | `status` is `active` or `retired` (no approval), `part`, `covers`, `verified` (commit or date last checked against the code) |
| Slices (overview document in requirements) | per slice: `target_date` and `size` (S/M/L), both set by the user; the agent never invents them |
| Baseline document (Stage 0, any type) | `baseline: yes`, `confidence` (high/medium/low), `covers` (list of files or folders the document describes; `part:path` in multi-part projects) |
| Any replaced document | `superseded_by` |

Field names, IDs and status values stay in English; free text uses the document language (9.5).

### 5.3 Status lifecycle

```
draft -> proposed -> approved -> superseded
   \          \
    +----------+--> abandoned
```

| Status | Meaning |
|---|---|
| `draft` | Being written. |
| `proposed` | Finished by the author, reviewed, waiting for the user. |
| `approved` | Approved by the approver(s) in the conversation. Only this status may be built on. |
| `superseded` | Replaced by the document in `superseded_by`. Kept, never deleted. |
| `abandoned` | Dropped by the user's decision. Kept, never deleted. |

**Feature documents (`F-`) are the one living type.** They are not approved. Their status is `active` or `retired`, and the tasks that change a feature edit its document in the same commit. The rule that approved documents are never edited (`rules/06-approval-change-audit.md` 6.2) does not apply to them; every other document type follows the lifecycle above.

There is no separate "deprecated" status: a contract version still in use but scheduled for removal stays `approved` and gets a decision that sets the removal date; when removed, it becomes `superseded`.

Progress after approval is tracked only in the INDEX `Progress` column: requirements `implemented` / `verified`; tasks `ready` / `in progress` / `done` / `blocked`; baseline documents of an adopted area `adopted` (Stage 0); archived rows `archived` (5.6). A baseline document traces to the baseline vision, or to the files in `covers` where no vision exists yet; the files it covers define the "adopted area" that Stage 0 checks.

### 5.4 Traceability

Links run one way, from each document to its sources, through `traces` and inline IDs:

```
V (vision) -> R (requirement) -> D (decision) -> C (contract) -> T (test) -> TK (task) -> code (header and @impl tags)
     S and N trace to V;  K traces to R, D, C;  CR and UP trace to what they affect
```

To find everything affected by a change, search the repository for the ID. Keep it readable: one `traces` list per document, IDs only (no titles), and a full traceability matrix only in the test plan and the evidence pack.

### 5.5 docs/INDEX.md

One row per document: ID, title, type, status, approved (date and approver), progress, path. Whoever creates a document or changes its status updates the row in the same commit. `doc-sync` checks it at the end of every stage; the documentation audit (6.6) checks it on demand.

#### Scaling the index

`docs/INDEX.md` stays the route map, the open work and the active documents. When it passes about 150 rows, the agent proposes a split (a decision for the user): each document folder may hold an `INDEX-<area>.md` for its rows, and `docs/INDEX.md` links to them and keeps the rows of open work. The agent reads the main index and only the area indexes it needs (`rules/14-reading-budget.md`). A row lives in exactly one index.

### 5.6 Archiving

To keep a long project readable, closed documents may be moved to `docs/_archive/` (mirroring the original folder, same file name and ID) and their rows to `docs/_archive/INDEX-archive.md` with Progress `archived` and the new path. Archive only: documents with status `superseded` or `abandoned`, closed change requests and upstream issues, and the evidence packs of verified slices. Never archive an `approved` document that an active document still traces to. Archive at the end of Stage 10 or when the user asks, in a `docs:` commit; IDs are never reused, and a reference by ID still resolves through the archive index.
