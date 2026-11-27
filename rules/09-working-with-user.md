# 9. Working with the user

### 9.1 Question format
Every consequential question has:
1. numbered options (real alternatives);
2. a recommendation and why, grounded in the vision and earlier decisions;
3. examples from the user's own idea;
4. a free-text option ("something else, in your words");
5. "help me decide".

```
Q7 (minor, bundle "lists"): Can one person be in several family lists?
  1. Yes (recommended: you mentioned your parents' list and your own)
  2. No, one list per person
  3. Something else, in your words
  4. Help me decide
```

### 9.1a Use the tool's choice UI when it has one

If your tool offers an interactive question picker (for example Claude Code's question tool), use it for every question of 9.1 instead of a typed numbered menu. Put the recommended option first and mark it "(Recommended)"; put the reason in its description; include "Help me decide" as one of the options; the picker's built-in "Other" is the free-text option. Pickers usually take a few questions per call (Claude Code: up to 4, each with 2 to 4 options), so group related questions in one call. If your tool has no picker, use the text format above. The format of 9.1 is the same either way, and applies to every question, including names and other settings.

Examples inside questions come from the user's own idea or are placeholders such as `<name> (owner)`. Never put personal data taken from context (a real name, an email address) into an example.

### 9.2 "Help me decide" and "I don't know"
**Teach** (each option in plain words with one example), **narrow** (one or two questions that remove options), **recommend** (a pick and why). If the user still does not know, record an assumption with the recommended default, mark it for confirmation, and park it with a named stage and deadline. Never choose silently.

### 9.3 Batching and decision fatigue
- Major decisions: one at a time, full brief.
- Minor decisions: bundles by topic (about seven at most), each with a recommendation; the user may answer "accept all recommendations" and change single items.
- Show progress after each batch ("topic 3 of 8 done").
- Do not ask what an approved document already answers.
- **Settings bundle.** Initial settings (`docs/PROJECT.md`, first-session init `AGENTS.md` 2.2) are asked together, not one by one: show the whole settings table at once with a recommended value in every row, using the question format of 9.1 (a picker call of up to 4 questions where the tool has one, otherwise one text message). The user answers "accept all" or changes single rows. Never split one row into follow-up questions (for example approver and tie-breaker are one question); values you cannot know (a name) are shown as `<name>` placeholders and asked in the same bundle.

### 9.4 Summaries for approval
See 6.1. One screen; link to the full document.

### 9.5 Language
- Interview in the language set in `docs/PROJECT.md` (for example Bengali or English), or in the language the user writes in.
- Store the user's answers verbatim in the language given; never translate the record.
- Write documents in the document language from `docs/PROJECT.md`. When it differs from the answer's language, keep the verbatim quote and add a translation next to it, marked as a translation.
- IDs, field names and status values stay in English.

### 9.6 Pause, stop and resume
The user may say "pause", "stop" or "resume" at any time. Pause: finish the current small step, update the handoff note (3.3), commit. Stop: do nothing more. Resume: run 3.1.
