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
