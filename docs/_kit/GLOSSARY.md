# Glossary

| Term | Meaning |
|---|---|
| Agent (role) | A role file in `agents/`. One AI tool can play many roles, one pass at a time. |
| Approval | An approver named in `docs/PROJECT.md` says "I approve <ID>" in the conversation. Recorded in the `approved` line and in `docs/INDEX.md`. |
| Bounce-back | Stopping work and raising an upstream issue (`UP-`) instead of guessing. |
| Change request (CR) | The only way to change an approved document. |
| Contract | The exact shape of a boundary: API, database schema, event, module interface, configuration, UI. |
| Decision (D) | A recorded choice the user made, with alternatives and reasons. Major decisions are asked one at a time; minor ones in bundles. |
| EARS | A sentence pattern for requirements ("When <trigger>, the <system> shall <response>"). See `skills/kit/requirement-writing/SKILL.md`. |
| Evidence pack (E) | Recorded results that prove a slice, a task or a readiness check. |
| Handoff note | `docs/HANDOFF.md`: where work stopped and what is next, for the next session or tool. |
| Light / full mode | Shorter or complete version of a stage. The gates stay the same. |
| Locked | An approved test, or a committed task's file, that may change only through a change request. |
| Oracle | The source of an expected test value: a requirement, example or rule, never the code's own output. |
| Progress | After approval, tracked in `docs/INDEX.md`: requirements `implemented` / `verified`; tasks `ready` / `in progress` / `done` / `blocked`. |
| Readiness gate | Stage 8: a read-only check that everything a slice needs is approved and available. |
| Slice | A releasable part of the scope. Slice 1 is the smallest set that proves the vision. |
| Status | `draft`, `proposed`, `approved`, `superseded`, `abandoned`. |
| Traceability | Every document and code unit names the IDs it comes from. |
| Upstream issue (UP) | A gap or conflict found downstream, routed back to the stage that owns it. |
| Waiver | A decision that accepts a failed readiness check, with reason, accepted risk and expiry date. |
| Walking skeleton | A thin end-to-end version through every layer, built first. |
| Work lane | A short route for a bug fix, hotfix, refactor, dependency upgrade or post-incident record. |
