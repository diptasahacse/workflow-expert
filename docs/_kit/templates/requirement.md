---
id: R-NNN
title: <short title>
status: draft
approved:
traces: [<V-NNN>]
priority: <must | should | could>
actor: <who>
verification: <test | inspection | demonstration | analysis | external-audit>
slice: <1>
---

<!-- Copy to docs/requirements/R-NNN-<slug>.md. One behavior per requirement.
See skills/kit/requirement-writing/SKILL.md. Never invent numbers; ask the user. -->

# R-NNN <title>

## Source
<the vision statement this comes from, quoted, with its ID>

## Statement (EARS: <pattern name>)
When <trigger>, the <system> shall <response>.

## Why this priority
<required for "must">

## Acceptance criteria
- Given <context>
  When <action>
  Then <observable result with concrete values>
- Given <context>
  When <failure or edge action>
  Then <result>

## Notes
<dependencies on other requirements, glossary terms, data classification>

<!-- Quality target variant: replace the statement with
Measure: <...>  Target: <...>  Conditions: <load profile R-NNN>  Method: <...>
Window / error budget / overload behavior: <for service levels> -->

## Review rounds
<!-- Filled during validation (rules/08-size-validation-lanes.md 8.2). Keep as written at approval. -->
| Round | Reviewer | Blocker | Important | Minor | Note (for example: second reviewer, seeded check) |
|---|---|---|---|---|---|
