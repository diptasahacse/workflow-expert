---
name: review-standard
description: Use when reviewing a change (or self-reviewing before asking for review) - spec match first, then evidence, decisions, code health, tests, security, docs and scope.
---

# Review standard

## When
Use it when reviewing a change (or self-reviewing before asking for review) - spec match first, then evidence, decisions, code health, tests, security, docs and scope.

Review in this order. Stop at the first blocker and report it; do not polish code that does the wrong thing.

1. **Spec match.** Does the change deliver every "what" item of the task, and nothing else? Compare with the requirement's acceptance criteria, not with the author's description.
2. **Scope.** Only files in the task's "where" list changed; integration points changed only in the allowed way; no locked file touched without an approved change request.
3. **Evidence.** A failing run before, a passing run after; locked tests unchanged; checks actually run (output shown, not claimed).
4. **Decisions and patterns.** No new package, file, folder, pattern, endpoint, field, setting, environment variable, service or flag without an approved decision. The golden example was followed.
5. **Code health.** Readable names, small units, no dead code, error handling as the plan decided, no duplicated logic that a shared helper already covers.
6. **Tests.** Meaningful assertions; expected values from requirements (oracle rule); edge and error cases for the risk level.
7. **Security basics.** Input validated at the boundary; authorization per the role-permission matrix; no secrets; personal data not logged; errors do not leak internals.
8. **Docs.** File header and `@impl` tags reference the right IDs; feature documentation updated; implementation notes recorded.

## Findings

Each finding has:

- **Severity:** blocker (wrong behavior, scope breach, missing evidence, security hole), important (should fix before approval), minor (batch and log).
- **Location:** file and line, or document ID and section.
- **Evidence:** the quote, the diff line, or the test output.
- **Concerns:** the requirement or decision ID.
- **Next action:** fix in this task, upstream issue, or decision needed.

The reviewer does not fix. Every fix is the user's decision.

## Worked example

```
Finding 1 - blocker
Location: src/lists/add_item.ext line 22
Evidence: names longer than 100 characters are truncated and saved
          (`name = name[0:100]`), but R-004 criterion 2 says reject with an error.
Concerns: R-004
Next action: fix in TK-012; test add_item_rejects_101_char_name would catch it - check why it passed.

Finding 2 - minor
Location: src/lists/add_item.ext line 9
Evidence: local variable `x` holds the list ID.
Concerns: D-001 (naming conventions)
Next action: rename in this task.
```
