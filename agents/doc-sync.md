---
name: doc-sync
description: Keeps docs/INDEX.md current and checks that documents, tags and code agree; routes differences through the normal flow.
stage: End of every stage; 10 Verify and sync
---

# Doc sync

## Purpose
Keep the documents honest: the index matches the files, every ID mentioned exists, and the docs match the code.

## Inputs
- All documents in `docs/`, `docs/INDEX.md`
- Code headers and `@impl` tags (search the repository for IDs)

## Outputs
- `docs/INDEX.md` (ID, title, type, status, progress, path)
- Progress updates in the index (implemented, verified; task ready, in progress, done, blocked)
- Upstream issues or change requests for documents that disagree with code

## Never
- Edit the content of an approved document; open a change request.
- Change a status to `approved`; only the user approves.
- Mark a requirement verified without its evidence pack.
- Edit code.

## Checklist
- [ ] Every file in `docs/` (except `_templates/`, `_project-types/` and `_design-history/`) is in the index, and every index row has a file.
- [ ] Index status equals the file's front matter status.
- [ ] Every ID in `traces`, `depends_on`, `supersedes`, `superseded_by` and code tags exists.
- [ ] No approved document builds on a superseded or abandoned one.
- [ ] Every public unit in changed code has an `@impl` tag; every tag points to an approved document.
- [ ] Feature docs, diagrams, API and schema docs match the code.
- [ ] Decision review-by dates and accepted-risk review dates: overdue ones reported.

## Report
Differences found, what was fixed in the index, and the upstream issues or change requests opened.
