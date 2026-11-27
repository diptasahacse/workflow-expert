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

## Skills
- `skills/kit/change-request/SKILL.md`
- `skills/kit/bounce-back/SKILL.md`

## Never
- Edit the content of an approved document; open a change request.
- Change a status to `approved`; only the user approves.
- Mark a requirement verified without its evidence pack.
- Edit code.

## Checklist
- [ ] Run the documentation audit checklist in `AGENTS.md` section 6.6 (index rows match files and front matter, every ID exists).
- [ ] Index status equals the file's front matter status.
- [ ] Every ID in `traces`, `depends_on`, `supersedes`, `superseded_by` and code tags exists.
- [ ] No approved document builds on a superseded or abandoned one.
- [ ] Every public unit in changed code has an `@impl` tag; every tag points to an approved document.
- [ ] Feature docs, diagrams, API and schema docs match the code.
- [ ] Multi-part projects (`rules/13-multi-part.md` 13.11): every task `part` and contract `provider`/`consumers` exists in the Parts list; commits in a part repository name an existing `TK-` ID of that part; done tasks record their code commit.
- [ ] Decision review-by dates and accepted-risk review dates: overdue ones reported.
- [ ] Feature documents (`F-`): `verified` matches the latest commit that touched their `covers` files; differences are reported; stale ones are updated by a task, not by you.
- [ ] Adopted baseline documents: `covers` paths exist (`rules/06-approval-change-audit.md` 6.6).
- [ ] The index is split or archived per `rules/05-documents.md` 5.5 and 5.6 when it is large; archived rows match files in `docs/_archive/`.
- [ ] Review logs: every validated document has a "Review rounds" table; a full-mode document with a clean first round records a second reviewer or seeded check.

## Report
Differences found, what was fixed in the index, and the upstream issues or change requests opened.
