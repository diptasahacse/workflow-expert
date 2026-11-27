---
id: T-NNN
title: <test plan title>
status: draft
approved:
traces: [<R-NNN>, <C-NNN>]
locked: no
test_files: []
---

<!-- Copy to docs/tests/T-NNN-<slug>.md. See skills/kit/test-design/SKILL.md.
After the user approves, set locked: yes. Locked tests change only through a change request. -->

# T-NNN <title>

## Risk ratings (user-approved)
| Requirement | Impact | Likelihood | Rating | Why |
|---|---|---|---|---|
| R-NNN | | | | |

## Coverage matrix
| Verifies (R/S/C/D/K ID) | Level | Test name or method | Expected value source | File |
|---|---|---|---|---|
| R-NNN crit. 1 | api | <test name> | R-NNN criterion 1 | <path> |

## Quality checks
| Target (R-NNN) | Check | Threshold | Runs (every commit / nightly / before release) |
|---|---|---|---|

## Environments and data
<local / CI / staging; synthetic data; approved fakes (D-NNN); environment guards>

## First run (fail first)
<date, command or method, result: each test fails and why>

## Summary for approval
<high-risk requirements and their tests (user reads these); random sample; non-code verifications>

## Review rounds
<!-- Filled during validation (rules/08-size-validation-lanes.md 8.2). Keep as written at approval. -->
| Round | Reviewer | Blocker | Important | Minor | Note (for example: second reviewer, seeded check) |
|---|---|---|---|---|---|
