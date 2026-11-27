# 9. Working with the user

### 9.1 Question format
Every consequential question has:
1. numbered options (real alternatives);
2. a recommendation and why, tied to the user's long-term goal (the vision's "Long-term goal") and, where it exists, the research note, then earlier decisions. A question without a recommendation is invalid; if you cannot recommend because the goal is unknown, ask for the goal first;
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

If your tool offers an interactive question picker (for example Claude Code's question tool), use it for every question of 9.1 instead of a typed numbered menu. Put the recommended option first and mark it "(Recommended)"; put the reason in its description and also in the last line of the question text ("Recommended: N, because <goal or research reason>"), since some pickers hide descriptions; include "Help me decide" as one of the options; the picker's built-in "Other" is the free-text option. Pickers usually take a few questions per call (Claude Code: up to 4, each with 2 to 4 options), so group related questions in one call. If your tool has no picker, use the text format above. The format of 9.1 is the same either way, and applies to every question, including names and other settings.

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

### 9.7 Ask only what is worth asking
Before asking a product question, run this filter. Ask only if all hold:
1. **A real choice:** there are at least two sensible answers and they lead to different outcomes for this user. If almost every product of this kind does it one way (for example one account per email address, passwords stored hashed, deleted items asked to confirm), it is **standard behavior**: record it as an assumption with its source and show it in the standard-behavior bundle for one confirmation. Do not interview about it.
2. **Not already answered:** by an approved document, the research note, or the user's earlier words.
3. **Not a technology or implementation matter:** those are parked for the plan (Stage 3), not asked in the vision interview.
4. **Matters to the goal:** you can name how the answer changes what is built for the user's long-term goal. If you cannot, it is not worth asking.

**Research before questions.** For a product of a known kind, offer research first (`stages/01-vision.md` V2a): ask the user whether to research (web, links they give, or skip), then base your questions on what you learned. Never start a product interview without having asked the long-term goal and offered research.

**Recommendation from the goal.** Every recommendation cites the long-term goal or a research finding, not general taste: "Recommended: 2, because you want this to grow into a public platform in three years and most blog platforms moderate comments before they appear". If the goal conflicts with the options, say so.
