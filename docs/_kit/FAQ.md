# FAQ and troubleshooting

**The agent ignored a rule.** Say: "Stop. Re-read AGENTS.md section <n>, tell me which rule you broke and how you will put it right." Revert the change if it was committed (`git revert <commit>`). If it keeps happening, start a fresh session (long sessions lose instructions) and consider the hooks in `hooks/`.

**The agent decided something silently** (a package, folder, field, endpoint). Say: "That needs a decision. Write it as a D- document with options and ask me." The change is then kept or removed according to your answer. Nothing new may stay without an approved decision.

**A document says `approved` but I never approved it.** Set its status back to `proposed` in the file and in `docs/INDEX.md`, commit, and ask the agent to present it for approval. `git log -p <file>` shows when it changed.

**Docs are out of sync** (index differs from files, IDs that do not exist, code tags pointing nowhere). Say "run the documentation audit" (`AGENTS.md` section 6.6). The front matter of each file is the truth; the index is fixed to match it. Content problems in approved documents go through a change request.

**The agent lost context, or a session ended mid-stage.** Say "resume". The agent reads `docs/HANDOFF.md`, `docs/INDEX.md` and the open stage's notes (interview log, open items). Without a handoff note it rebuilds the position from statuses (`AGENTS.md` section 3).

**I switched AI tools.** The workflow lives in files, so any tool can continue. Make sure the new tool reads `AGENTS.md` (README, "Tool entry files"), then say "resume".

**The agent keeps failing a task.** After the failed-attempt cap in `docs/PROJECT.md` (default 3) it must stop, mark the task `blocked` and show you the evidence. Choose: split the task, change the spec through an upstream issue, or do it by hand.

**I don't know the answer to a question.** Say "help me decide". The agent explains each option with an example, narrows with one or two questions, and recommends. It may park the question only with a named later stage.

**Too many questions.** Say: "Ask the minor decisions as one bundle with your recommendations." Major decisions still come one at a time.

**I want to skip a stage.** Stages are not skipped. Choose light mode, use a work lane for small work (`AGENTS.md` section 8.3), or waive a readiness check by a recorded decision.

**Two approvers disagree.** The tie-breaker in `docs/PROJECT.md` decides; the agent records both approvers' words.

**Two people created the same ID on different branches.** The ID reserved first in `docs/INDEX.md` on the main branch keeps it; the other document is renumbered before merge (`AGENTS.md` section 5.1).
