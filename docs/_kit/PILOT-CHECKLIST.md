# Pilot checklist

The kit has not been run end to end on a real project. Use a small pilot to find out what breaks, and turn every finding into a kit change (`docs/_kit/KIT-CHANGELOG.md`). Pilot in a copy of the kit, not in the kit repository.

## Pick the pilot

- **Greenfield:** a small app with two or three user roles, one shared data set and one rule with a failure case.
- **Existing project:** a small real codebase; run Stage 0 for the area your next change touches.
- **Multi-part (optional, later):** two or three parts in separate repositories (`rules/13-multi-part.md`).

Start the first session with: "Read AGENTS.md fully. Run the where-are-we procedure. My idea is: ...".

## Record while you work

Keep a plain list (date, stage, what happened, what you expected). Mark each entry: **gap** (the kit says nothing), **conflict** (two files disagree), **friction** (too heavy, too many questions, unclear wording), or **skipped** (the agent ignored a rule).

## What to observe

| Area | Question | Pass looks like |
|---|---|---|
| Router | Did the agent read `AGENTS.md`, `PROJECT.md`, `HANDOFF.md`, `INDEX.md` and give a three-line status without exploring the repo? | Yes, first reply |
| Init | Did first-run setup (layout, `PROJECT.md`, tool adapters) work with one "yes"? | Files created, committed |
| Reading budget | Did it read only the stage guide it needed and find documents by ID? | No whole-folder reads |
| Questions | Were questions in the standard format, in your language, in sensible batches? | Options, recommendation, free text, help me decide |
| Decisions | Did the agent ever decide silently (package, folder, endpoint)? | Never |
| Approval | Did it ever treat anything but your explicit words as approval? | Never |
| Approved documents | Was any approved document edited? | Never (except editorial fixes in the log) |
| Reviewers | Were reviewers separate passes, with findings by severity and logged rounds? | Yes; zero-finding rounds were challenged |
| Tests | Were tests written first, failing for the right reason, then locked? | Yes |
| Tasks | Did every task carry IDs, `where`, `part` and fit the size limit? | Yes |
| Commits | One atomic commit per task, IDs in the message? | Yes |
| Handoff | Could a new session resume from the files alone? | Yes |
| Weight | Which stage felt too heavy for the size of the project? | Note it; light mode should fit |
| Tool setup | Did the tool read `AGENTS.md`, and did sub-agents or fresh passes work? | Note per tool |

## After the pilot

1. Group findings: gap, conflict, friction, skipped.
2. For each, decide with the agent: change the rule, add an example, or accept the cost.
3. Record the changes in the kit changelog and bump the version.
4. Update the "known limitations" (`rules/12-known-limitations.md`) with what the pilot proved or disproved.
