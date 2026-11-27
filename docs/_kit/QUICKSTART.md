# Quickstart

One page. The full rules are in `AGENTS.md`.

## How do I start?
1. Set up the kit (`README.md`, "Set up in a project").
2. Fill in `docs/PROJECT.md`: name, languages, approvers, tech preferences.
3. Open your AI tool in the project folder and say:
   > Read AGENTS.md fully. Then tell me where the project stands and what you propose next. My idea is: <your idea in your own words>.

## What stage am I in?
Ask **"Where are we?"** The agent runs the procedure in `AGENTS.md` section 3 and answers in three lines: current stage, what is blocked, what it proposes. To check yourself, open `docs/INDEX.md` and find the earliest document type that is not `approved`.

| You see in `docs/INDEX.md` | You are in |
|---|---|
| `docs/PROJECT.md` still has `<...>` placeholders | First-session init (`AGENTS.md` 2.2), then Stage 1 |
| no documents, new project | Stage 1 Vision |
| you opened a part repository whose `AGENTS.md` is a pointer file | Read the workflow home it names, then work on tasks for this part (`rules/13-multi-part.md`) |
| no documents, but your code already exists (or your change touches code no `adopted` document covers) | Stage 0 Adopt |
| vision approved, requirements not approved | Stage 2 Requirements |
| each type approved in order | the next stage (full table in `AGENTS.md` section 3.2) |
| tasks `ready` or `in progress` | Stage 9 Implementation |

## What do I do next?
Answer the agent's questions. Each has numbered options, a recommendation, a free-text option and "help me decide". Reply with a number, your own words, or "help me decide". "I don't know" is a fine answer: the agent teaches, narrows or parks the question.

## How do I approve?
Say it clearly about one document or a named bundle: **"I approve R-004"** or **"I approve D-004 to D-009"**. The agent records your name, the date and your words in the document and in `docs/INDEX.md`, then commits. "Looks fine" is not approval; the agent will ask again.

## How do I change something already approved?
Say what you want changed. The agent opens a change request (`docs/changes/CR-NNN-<slug>.md`), shows what else is affected, asks only about the change, writes new versions and marks the old ones `superseded`. Approved files are never edited in place.

## Pause and resume
Say **"pause"**. The agent updates `docs/HANDOFF.md` (where it stopped, what is next, open questions) and commits. Next session, in any tool, say **"resume"**.

## Check consistency
Say **"run the documentation audit"** at any time. The agent runs the checklist in `AGENTS.md` section 6.6 and reports differences. It fixes the index; it never edits approved documents.
