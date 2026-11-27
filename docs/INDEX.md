# Document index

## Where things live (route map)

| What | Where |
|---|---|
| The workflow (read first) | `AGENTS.md` |
| Stage guides | `stages/01-vision.md` ... `stages/10-verify-and-sync.md` |
| Cross-stage rules | `rules/` (documents, approval and change, rules, size and lanes, working with the user, tool setup, kit maintenance) |
| Roles | `agents/<role>.md` (list in `AGENTS.md` section 2) |
| Kit skills / project skills | `skills/kit/<name>/SKILL.md` / `skills/project/<name>/SKILL.md` |
| Templates | `docs/_kit/templates/<template>.md` |
| Project type notes, quickstart, glossary, FAQ, kit version | `docs/_kit/` |
| Project settings, handoff, idea inbox | `docs/PROJECT.md`, `docs/HANDOFF.md`, `docs/INBOX.md` |
| Design assets, archive | `docs/design/`, `docs/_archive/` |

| ID prefix | Document | Folder | Written by |
|---|---|---|---|
| `V-` `N-` | Vision, vision notes | `docs/visions/` | interviewer |
| `S-` | Scenario | `docs/scenarios/` | interviewer |
| `R-` | Requirement | `docs/requirements/` | requirements-drafter |
| `P-` `D-` | Plan, decision | `docs/plans/`, `docs/decisions/` | plan-author, dependency-vetter |
| `C-` | Contract | `docs/contracts/` | contracts-author |
| `T-` | Test plan | `docs/tests/` | test-author |
| `K-` | Risk register | `docs/risks/` | risk-reviewer |
| `TK-` | Task | `docs/tasks/` | task-deriver |
| `CR-` `UP-` | Change request, upstream issue | `docs/changes/` | impact-analyst, any role |
| `E-` | Evidence, readiness report | `docs/evidence/` | release-coordinator |
| `F-` | Feature document (living) | `docs/features/` | tasks that change the feature |

## Document list

Every project document, one row each (`rules/05-documents.md` 5.5). Add the row when you create the file: that reserves the ID. Any agent that creates a document or changes its status updates this table in the same commit. The front matter in each file is the truth; if they differ, fix this table.

Status: `draft`, `proposed`, `approved`, `superseded`, `abandoned`.
Progress (after approval): requirements `implemented` / `verified`; tasks `ready` / `in progress` / `done` / `blocked`; baseline documents of an adopted area `adopted`; archived rows `archived`; otherwise `-`. Feature documents (`F-`) have status `active` or `retired`.

| ID | Title | Type | Status | Approved (date, by) | Progress | Path |
|---|---|---|---|---|---|---|

<!-- Example row (delete):
| V-001 | Shared shopping list | vision | approved | 2026-11-26, owner | - | docs/visions/V-001-shared-shopping-list.md |
-->
