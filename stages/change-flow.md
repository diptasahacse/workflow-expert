# Changing an existing vision (change flow)

Use this when an approved or implemented vision must change. Start with `wf status` and `wf next`. Ask every question with options, a recommendation, a free-text option and "help me decide". Stop and raise an upstream issue instead of guessing. Approvals are signed commits by approver roles; agents never approve.

## Steps

- **C1 Intake.** Capture the change in the user's words (the trigger). Open a change request (CR) record.
- **C2 Locate.** Find the affected vision and its status.
- **C3 Impact map.** Follow the traceability chain (vision, requirements, decisions, contracts, tests, tasks, code tags) and list everything affected. Role: `impact-analyst`.
- **C4 Focused interview.** Interview only about the change (role `interviewer`), with the same rules as the vision stage.
- **C5 Re-validation.** Validate the changed vision with the validation rounds (about 3, then escalate; blockers one at a time; minor findings batched and logged; every fix is the user's decision).
- **C6 Versioning.** The old version is marked `superseded`. Superseded documents are never deleted.
- **C7 Impact-based redo.** Only the affected downstream documents are marked stale and redone; unaffected ones stay.
- **C8 Unlock.** Locked code and tests are unlocked only after the changed documents are approved.
- **C9 Implement tests-first.** Update or add tests first, then change code.
- **C10 Verify.** Verify the result against the changed documents; record the commits.

## CR record: decision record `CR-NNN`

- Trigger, in the user's words
- Reason
- Before and after
- Decisions superseded
- Impact map
- Alternatives, with the recommendation and the user's pick
- Risks
- Irreversible sign-off (when anything irreversible is involved)
- Migration notes
- Commits
- Approval (reference to the signed approval)

## Risk delta

Each CR carries a risk delta: what risk is added, removed or changed by this change, recorded with the CR.
