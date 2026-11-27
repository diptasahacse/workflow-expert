# 8. Size, validation rounds and work lanes

### 8.1 Size rule
At the start of each stage, propose light or full. **Light only if all hold:** it touches one module; it changes no schema, public API or security behavior; it has no irreversible decision; it is expected to be small. Otherwise full. The user confirms or overrides. Light mode keeps every gate (approval, traceability, locked tests); each stage says what it drops. If the signals change midway, propose switching.

### 8.2 Validation rounds
- Reviewers are chosen by what the work touches; show the user the list before running them.
- A reviewer is never the same pass as the author.
- Findings follow `skills/kit/review-standard/SKILL.md`: severity (blocker, important, minor), location, evidence, the ID concerned, next action.
- Present blockers one at a time; batch minor findings. Every fix is the user's decision.
- About three rounds; if blockers remain, stop and escalate with a summary.
- The user may run a reviewer in another AI tool: give it the role file and the documents; paste its findings back.
- The last round must be clean (no blocker or important finding open) before approval.
- **Log every round.** At the end of each document, a "Review rounds" table: round number, reviewer, counts of blocker, important and minor findings (templates have it). Approved documents keep the table as written at approval.
- **Zero-finding check.** If the first round of a **full-mode** document finds nothing, do not accept it as clean. Either run a second reviewer with a different lens, or ask the user to name one thing that could be wrong and have the reviewer check it. Record which in the table.

### 8.3 Work lanes
Short routes for non-feature work. **Escalate to the full flow** if the work changes behavior, schema, public API or security.

| Lane | Route |
|---|---|
| Bug fix | Find the requirement or decision the bug violates. Write a failing test linked to it (user approves). Task, fix, review, commit. No requirement covers the behavior: raise an upstream issue. |
| Hotfix | Production emergency: minimal fix with a recorded test, user approval, one commit. Within the follow-up limit in `docs/PROJECT.md`, write the CR or bug-fix records, tests and a risk register entry. |
| Refactor | No behavior change. Locked tests stay green and unchanged. Task spec listing the files; review; commit. |
| Dependency upgrade | Impact check (what uses it, breaking changes), refresh the vetting record live, run tests, decision approved by the user, commit. |
| Post-incident | Record what happened, cause and impact (no personal data). It feeds the risk register, new tests and decisions through the normal stages. |
| Documentation only | A `docs:` commit; if it touches an approved document, a change request. |
| Editorial fix | A typo, wording, formatting or link fix in an **approved** document that changes no meaning. The agent shows the exact old and new text; the user says "ok"; the agent adds one row to `docs/changes/EDITORIAL-LOG.md` (date, document, old and new text, the user's words) and makes the edit in a `docs:` commit (a hook that blocks approved-document edits is paused by the user for this edit). Anything that changes meaning, numbers, scope or behavior is a change request. |
| Prototype | Try an idea before committing to a vision. The user sets a time box at the start. Code goes only in `prototypes/<slug>/` (or a branch `proto/<slug>`), every file marked "PROTOTYPE, throwaway", no workflow document is built on it, and it never becomes product code. Dependencies used are listed for later vetting. It ends with a decision `D-NNN` (findings, outcome): drop it, or start Stage 1 with what was learned (add the idea to `docs/INBOX.md` or the vision interview). Prototype folders are deleted or left untouched; they are never imported. |
| Retirement | Decommission a part, a feature or the whole project. A major decision (irreversible), an impact map (consumers through contracts, data, users, deployments), a data and user migration plan, a risk check, then tasks, evidence and a verified shutdown. The part is removed from the Parts list in `docs/PROJECT.md`; affected documents become `superseded` or `abandoned` through the change flow; then archive (`rules/05-documents.md` 5.6). Feature documents become `retired`. |
