---
name: test-design
description: Use when designing or reviewing tests - test levels, tests that fail first, the oracle rule, locked tests, and risk-based test depth.
---

# Test design

## When
Use it when designing or reviewing tests - test levels, tests that fail first, the oracle rule, locked tests, and risk-based test depth.

## Levels

Map each requirement, quality target, abuse case, contract and migration to the **lowest level that can verify it**:

| Level | Verifies |
|---|---|
| Unit | Logic inside one unit, no I/O |
| Component / module | One module through its public interface, fakes for the rest |
| Contract | A provider or consumer against its contract's examples |
| Integration | Real collaboration with a database, queue or service in a test environment |
| End-to-end / flow | A user flow through the UI or API |
| Quality check | Load, security, accessibility, recovery, migration rehearsal |
| Non-code | Inspection, demonstration, analysis, external audit |

## Tests fail first

Boundary-level tests (API, flows, data, migrations, quality checks) are written in full before code and run against the interface skeletons. Each must fail, and for the right reason (for example "not implemented", not a typo or missing import). A test that passes without the implementation is rejected. Unit tests for internals are written during implementation: red first, then green.

## Oracle rule

Every expected value comes from a requirement, an example, or a stated rule, and the test names that source. Never run the code and copy its output into the test. Snapshot or generated expectations need a recorded decision.

## Locked tests

Once the user approves the test plan, its tests are locked. A locked test is never changed, weakened, skipped, disabled or deleted without a change request. A wrong test is fixed through a test-defect change request that proves the requirement and its criterion are unchanged. Flaky tests are quarantined only through a decision with an owner and a fix date.

## Risk-based depth

Rate each requirement impact x likelihood on the project scale. Money, personal data, security, data loss and irreversible decisions are at least "high". The user approves the ratings.

| Risk | Depth |
|---|---|
| Low | Happy path plus one failure case |
| Medium | Add boundaries and equivalence classes, error paths |
| High | Add state transitions, permission checks per role, concurrency, locale and time zone where relevant, independent review, mutation checks where supported |

## Techniques

Boundary values; equivalence classes; error paths; state transitions; permission checks from the role-permission matrix; locale and time zone; concurrency where state is shared.

## Safety

Synthetic or anonymized data only. Tests refuse to run outside approved test environments. Production credentials are never available to tests.

## Worked example

R-004 (from `skills/kit/requirement-writing/SKILL.md`): item name 1-100 characters, visible to others within 5 seconds. Risk: medium.

```
T-001 tests for R-004 (level: API, locked)
- add_item_accepts_1_char_name        expects 201, item listed      (R-004 criterion 1, boundary)
- add_item_accepts_100_char_name      expects 201                   (boundary)
- add_item_rejects_empty_name         expects 400 "Item name must be 1-100 characters"  (criterion 2)
- add_item_rejects_101_char_name      expects 400, same message     (boundary)
- add_item_rejected_for_non_member    expects 403                   (role-permission matrix R-021)
- other_member_sees_item_within_5s    flow level, fake clock         (criterion 1)
First run against skeleton: all 6 fail with "not implemented" (recorded).
```

Each expected value is taken from R-004 or R-021, never from running the code.
