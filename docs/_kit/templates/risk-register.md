---
id: K-NNN
title: <risk register title>
status: draft
approved:
traces: [<P-NNN>, <C-NNN>]
scale: <where the impact and likelihood anchors are defined>
---

<!-- Copy to docs/risks/K-NNN-<slug>.md. See skills/kit/threat-modeling/SKILL.md.
Risk items use sub-IDs K-NNN.1, K-NNN.2. Every response is the user's decision. -->

# K-NNN <title>

## Frame
- Assets: <...>
- Threat actors: <...>
- Rating anchors: high impact means <...>; likely means <...>

## Flows and trust boundaries
| Flow | From | To | Boundary | Source (contract / inventory) |
|---|---|---|---|---|

## Threat walk
| Flow | S | T | R | I | D | E | Notes |
|---|---|---|---|---|---|---|---|

## Failure modes, privacy, supply chain, operations
<per component and dependency; personal-data flows; build and process; monitoring, rollout and rollback, runbooks, recurring checks>

## Register
| ID | Risk | Asset / component | Requirement | Impact | Likelihood | Rating | Response (user) | Mitigation IDs / owner and review date |
|---|---|---|---|---|---|---|---|---|
| K-NNN.1 | | | | | | | mitigate / accept / avoid / transfer | |

<!-- Money, personal data, security, data loss, irreversible: at least high. High and critical are major decisions. -->

## Review rounds
<!-- Filled during validation (rules/08-size-validation-lanes.md 8.2). Keep as written at approval. -->
| Round | Reviewer | Blocker | Important | Minor | Note (for example: second reviewer, seeded check) |
|---|---|---|---|---|---|
