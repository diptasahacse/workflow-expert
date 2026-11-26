---
name: task-spec-writing
description: Use when deriving or reviewing tasks - one reviewable atomic change per task with what, where, how, done, constraints, risk and rollback, and the latitude rule.
---

# Task spec writing

## When
Use it when deriving or reviewing tasks - one reviewable atomic change per task with what, where, how, done, constraints, risk and rollback, and the latitude rule.

## What a task is

One reviewable, atomic change that can be committed on its own, within the plan's size limit. If you cannot describe "done" in a few checks, or it touches unrelated files, split it. Every repository change belongs to a task.

Types: feature code, migration, config or infrastructure, dependency addition, scaffold, test-support code, documentation sync, risk mitigation, runbook, spike.

## Fields

| Field | Content |
|---|---|
| What | The requirement IDs (and criteria) this task delivers |
| Where | Exact files from the approved folder tree; mark each "create" or "modify" |
| How | Decision IDs, the golden example to copy, approved packages, contracts |
| Done | The locked tests that must pass, plus the task's checks |
| Constraints | Locked files not to touch, architecture rules, integration points and how they may change |
| Risk | Risk level, mitigations it carries, rollback (usually: revert the commit; for migrations, the rollback script) |
| Assignee | Agent or human |
| Depends on | Other task IDs |
| Context pack | Decision IDs the task needs plus the global decisions that always apply |

## Latitude rule

The implementer may decide only local, reversible details inside the specified pattern: private names, local variables, small internal helpers. These are recorded as implementation notes in the task. Anything structural (a new file, a dependency, a public interface, changed behavior) is not in the latitude: the implementer stops and raises an upstream issue. Write specs so that this never needs to happen.

## Checks for a good spec

- Another agent could do it without asking a question.
- Every file in "where" exists in the approved tree (or is created by an approved scaffold).
- Every ID resolves to an approved document.
- No two tasks in the same wave share a file.

## Worked example

```
---
id: TK-012
title: Add-item endpoint
status: proposed
approved:
traces: [R-004, D-007, C-003, T-001]
type: feature-code
depends_on: [TK-010]
where: [src/lists/add_item.ext (create), src/lists/routes.ext (modify: append one route in the marked region)]
risk: medium
---
What: R-004 criteria 1 and 2.
How: handler pattern from D-007; copy the golden example in skills/project/<stack-skill>/SKILL.md "handler";
     request and response shapes from C-003@1 operation addItem; no new packages.
Done: T-001 tests add_item_* all pass; architecture rule "handlers never call the database directly" holds.
Constraints: src/lists/model.ext is locked; routes.ext only in the marked region.
Risk: medium; rollback = revert commit.
Assignee: agent.   Context pack: D-007, D-003 (error model), D-001 (global conventions).
```
