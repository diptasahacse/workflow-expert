---
name: change-request
description: Use when an approved document must change - open a change request, build the impact map, supersede old versions and redo only what is affected.
---

# Change request

Approved documents are never edited. Every change to one goes through a change request (CR) in `docs/changes/CR-NNN-<slug>.md` (template `docs/_kit/templates/change-request.md`). The steps C1-C10 are in `AGENTS.md` section 6.

## When

- The user wants different behavior than an approved vision, requirement, decision or contract says.
- A review, test or incident shows an approved document is wrong.
- A locked test is wrong: use `kind: test-defect` (light path).
- A typo in an approved document: a light CR with a one-line impact map.

## Impact map

Start from the changed IDs and follow the links downstream. Search the repository for each ID: it appears in `traces`, `depends_on`, inline mentions, and code headers and `@impl` tags.

For each hit, record: ID or file, current status, affected (yes / no) and why. Also list unaffected neighbors explicitly, so they are not redone.

## Fields

Trigger (user's words), reason, before and after, decisions superseded, impact map, alternatives with a recommendation and the user's pick, risk delta (added, removed, changed), irreversible sign-off when needed, migration notes, commits, approval.

## Superseding

1. Write the new version as a new document (new ID, or a new contract version `C-NNN@2`) with `supersedes: [old ID]`.
2. After the user approves the CR and the new document, set the old one to `status: superseded` and `superseded_by: <new ID>`. This is the only edit allowed on an approved document.
3. Never delete the old document.
4. Redo only affected downstream documents. Locked code and tests are unlocked only for the files the CR lists, and change through tasks, tests first.

## Worked example

```
CR-002 Lists can be shared read-only
Trigger (user, 2026-12-03): "my kids should see the list but not change it"
Before: R-009 all members can add and remove items.
After:  members have role editor or viewer; viewers cannot change items.
Impact map:
  V-001 affected (new user type)        -> new vision V-002 supersedes V-001
  R-004, R-005 affected (actor changes) -> R-030, R-031 supersede them
  R-021 role-permission matrix affected -> new version
  D-007 handler pattern                  not affected
  C-003@1 addItem affected (403 for viewer) -> C-003@2 (additive, non-breaking)
  T-001 affected: new test add_item_rejected_for_viewer
  TK-012 code src/lists/add_item.ext locked -> unlock for TK-031 only
Risk delta: new risk K-001.7 "viewer escalates to editor" (high: personal data)
Alternatives: 1 roles per member (recommended), 2 separate read-only link.
User pick: 1.
```
