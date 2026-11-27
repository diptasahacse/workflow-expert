---
id: P-NNN
title: <plan title>
status: draft
approved:
traces: [<V-NNN>, <R-NNN>]
size: <light | full>
decisions: []
---

<!-- Copy to docs/plans/P-NNN-<slug>.md. The plan is approach and reasons; every choice is a
decision in docs/decisions/. No exact shapes (contracts), test cases or threat models here. -->

# <Plan title>

## One-page summary
- Major decisions: <D-NNN: one line each>
- Open risks: <...>
- Reviewer findings and how they were resolved: <...>
- Areas marked N/A (user-confirmed): <...>

## Scope and level
<project plan or module plan; which global plan it inherits>

## Quality priorities
<ranking from R-NNN>

## Stack, conventions and software type
<D-NNN links>

## Architecture
<pattern per layer with D-NNN; diagrams: context, major parts, components (Mermaid text is fine)>

## Folder structure
<the approved tree, D-NNN>

## Baseline areas
| Area | Decision or N/A |
|---|---|
| Data (conceptual entities) | <D-NNN> |
| Security approach | <D-NNN> |
| Error handling | <D-NNN> |
| Testing strategy | <D-NNN> |
| <...see AGENTS.md Stage 3 list> | <...> |

## Design principles
- <principle> (D-NNN)

## Architecture rules
- <checkable statement> (D-NNN)

## Phasing
Foundation: <...> · Walking skeleton: <...> · Slices: <...>

## Parked items resolved
| From vision | Decision |
|---|---|
| <item> | <D-NNN> |

## Review rounds
<!-- Filled during validation (rules/08-size-validation-lanes.md 8.2). Keep as written at approval. -->
| Round | Reviewer | Blocker | Important | Minor | Note (for example: second reviewer, seeded check) |
|---|---|---|---|---|---|
