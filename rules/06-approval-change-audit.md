# 6. Approval, change and the documentation audit

### 6.1 Approval

- A document becomes `approved` only when an approver named in `docs/PROJECT.md` says so in the conversation, clearly, about that document or a named bundle ("I approve R-004", "I approve D-004 to D-009").
- Several approvers: follow the approval rule in `docs/PROJECT.md` (default: all named approvers). Disagreement: the tie-breaker decides.
- On approval: set `status: approved`; fill `approved: <approver>, <date>, "<words>"` (one entry per approver); update the INDEX `Status` and `Approved` columns; commit (`docs: approve R-004`).
- Silence, "looks fine overall", or approval of another document is not approval. If unsure, ask: "Do you approve R-004 as it stands?"
- Agents never approve, and never mark findings as resolved on the user's behalf.
- **Presenting for approval:** a one-screen summary (what it says, the main decisions, open risks, what reviewers found, what is N/A), the path, and the exact question.

### 6.2 Protecting approved documents

Never edit an `approved` document. The only exceptions are marking it `superseded` (status and `superseded_by`) after the replacing change request is approved, and an editorial fix under the lane in `rules/08-size-validation-lanes.md` 8.3. Typos go through a light change request too. Without a program, protection has three layers:
1. this rule, checked in the self-check (3.4) and by `doc-sync`;
2. optional hooks that block edits to files with `status: approved` (`hooks/README.md`);
3. a pre-commit reminder: before each commit, list the staged files (`git diff --cached --name-only`) and confirm no `approved` document under `docs/` changed, unless the commit is the approval itself or an approved supersede.

### 6.3 Change flow

For any change to an approved document. Roles: `impact-analyst`, `interviewer`, reviewers of the stages touched. Skill: `change-request`. Template: `change-request.md`.

1. **C1 Intake.** The change in the user's words; open `docs/changes/CR-NNN-<slug>.md`.
2. **C2 Locate** the affected documents and their status.
3. **C3 Impact map:** follow the links downstream (5.4) and list everything affected, including code tags.
4. **C4 Focused interview:** only about the change.
5. **C5 Re-validation** of the changed documents.
6. **C6 Versioning:** new versions are new documents (new ID, or new contract version). After approval, mark the old ones `superseded`. Never delete.
7. **C7 Impact-based redo:** only affected downstream documents are redone.
8. **C8 Unlock:** locked code and tests change only after approval, and only the listed files.
9. **C9 Tests first,** then code, through tasks.
10. **C10 Verify** against the changed documents; record the commits in the CR; close it (`approved` when done as decided, or `abandoned`).

The CR records: trigger, reason, before and after, superseded decisions, impact map, alternatives with a recommendation and the pick, risk delta, irreversible sign-off when needed, migration notes, commits, approval. A **test-defect** CR (`kind: test-defect`) is the light path for a wrong locked test: what is wrong, evidence, and proof that the requirement and its criterion are unchanged.

### 6.4 Upstream issues

When a downstream stage finds a gap or conflict, write `docs/changes/UP-NNN-<slug>.md` (template `upstream-issue.md`, skill `bounce-back`), ask the user, route the answer (decision, change request or task) to the owning stage, then close the issue. Work that does not depend on it may continue.

### 6.5 Decisions

- Every decision is `docs/decisions/D-NNN-<slug>.md` (template `decision.md`, skill `decision-brief`).
- **Major** decisions are asked one at a time with the full brief. **Minor** decisions are asked in topic bundles; each is still logged.
- **Always major:** irreversible, security, data model, public API, cross-module, and overriding a global decision. The user may promote any decision to major.
- Declare dependencies. Reversing a decision marks its dependents "needs review" (raised as open items). Foundational decisions come first.
- When sources disagree: the user's approved decisions, then project principles, then approved project skills, then this workflow, then model memory (always flagged "unverified").

### 6.6 Documentation audit

Run it when the user asks ("run the documentation audit"), at the end of Stage 10, and when 3.1 finds the index out of date. Report findings; fix only INDEX rows; route everything else through upstream issues or change requests.

- [ ] Every file in `docs/` (except `_kit/`, `_archive/` (indexed in `INDEX-archive.md`), `design/`, folder `README.md` files, `changes/EDITORIAL-LOG.md`, and the helper files `PROJECT.md`, `INDEX.md`, `INDEX-*.md`, `HANDOFF.md`, `INBOX.md`) has an INDEX row, and every row has a file.
- [ ] INDEX status and approved columns equal the front matter.
- [ ] Every `approved` document has a filled `approved` line; nothing is built on a `draft` or `proposed` document.
- [ ] Every ID in `traces`, `depends_on`, `supersedes`, `superseded_by`, document text and code tags exists; no ID is used twice.
- [ ] No approved document traces to a superseded or abandoned one without a change request.
- [ ] `git log` shows no edit to an approved document after its approval commit, other than a supersede.
- [ ] Every public unit in changed code has an `@impl` tag pointing to an approved document.
- [ ] Overdue decision review-by dates and accepted-risk review dates listed.
- [ ] Open UP- and CR- documents listed with their age.
- [ ] Feature documents (`F-`) have status `active` or `retired`, a recent `verified` value and `covers` paths that exist; they are the only documents exempt from the approved-documents checks above.
- [ ] Baseline documents: every `adopted` row has `covers` paths that exist (in multi-part projects `part:path` with a part in `docs/PROJECT.md`).
- [ ] Every entry in `docs/changes/EDITORIAL-LOG.md` has a date, the document, old and new text and the user's words; no entry changes meaning.
- [ ] Archived rows point to files in `docs/_archive/`; no active document traces to an archived non-approved one.
