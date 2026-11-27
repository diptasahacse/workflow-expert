---
name: interview-technique
description: Use when interviewing the user about an idea, a change or a decision - to ask well-formed option-based questions, handle "help me decide", batch by topic and pause or resume safely.
---

# Interview technique

## When
Use it when interviewing the user about an idea, a change or a decision - to ask well-formed option-based questions, handle "help me decide", batch by topic and pause or resume safely.

## Question types and when to use each

| Type | Use it to | Example shape |
|---|---|---|
| Why | Find the real need behind a stated want | "What happens today that makes this worth doing?" |
| Scenario | Ground an abstract goal in one concrete case | "Walk me through the last time this came up." |
| Contrast | Learn the boundary between two things | "How is this different from X, which you already have?" |
| Failure / anti-goal | Learn what must never happen | "What would make you call this a failure?" |
| Edge case | Probe limits and odd inputs | "What if there are zero items, or ten thousand?" |
| Trade-off forcing | Force a priority when two goods conflict | "If you could only have speed or simplicity, which?" |
| Prior art | Reuse what already exists or was tried | "Which existing tool or earlier attempt is closest?" |

Mix the types within a topic; do not run one type for a whole interview.

## Question format

Every question has: numbered options, a recommendation with its reason tied to the user's long-term goal (or a research finding), examples drawn from the user's idea, a free-text option, and "help me decide". If your tool has a structured question feature, you may use it, but keep all five parts.

Worked example (topic: who uses it):

```
Q4. Who will use the first version?
  1. Only me
  2. My small team (under 10 people)
  3. Anyone with the link
  4. Something else (write it in your own words)
  5. Help me decide
Recommendation: 2. You said the notes are shared with two colleagues today,
and a team-sized group keeps login and permissions simple for the first slice.
Example: with option 1 there is no sharing to design; with option 3 you
would need abuse protection.
```

## Help me decide

When the user picks "help me decide":

1. **Teach.** Explain each option in plain words with one example.
2. **Narrow.** Ask one or two questions that remove options.
3. **Recommend.** State a pick and why.

Park the question only with a named later stage and a deadline, and add it to open items. Nothing is ever chosen for the user; the answer is theirs.

## Batching and checks

- Ask in small topic batches (two to four questions on one topic), then run an understanding check: restate in your own words and ask if it is right.
- Show progress against the coverage checklist after each batch (for example "Users: done, Goals: done, Edge cases: 2 of 5").
- Store every answer verbatim with date and time in the interview log. Your interpretation goes on a separate, marked line.
- Every "not applicable" shows its reason and needs the user's confirmation.
- Compare each answer with earlier answers and existing visions; raise contradictions at once.
- End with "anything to add?".

## Pause and resume

Progress lives in the documents (interview log, checklist, open items, assumptions), never in your memory. To resume, read them, show where things stand, and continue with the first unanswered item.

## Language

Follow `rules/09-working-with-user.md` 9.5: interview in the language set in `docs/PROJECT.md`, store answers verbatim, never translate the record.

## Worked example

```
Topic 2 of 6: who uses the list (batch of 3)
Q4 Who adds items?
  1. Every family member (recommended: you said "everyone forgets to tell me")
  2. Only parents
  3. Something else, in your words
  4. Help me decide
User: 1
Log: 2026-11-26 10:42  Q4 -> "1" (verbatim)
Restate: "So any member can add items, and nobody approves additions. Right?"
```

## Before you ask: goal, research, filter

1. **Goal first.** Ask the long-term goal (one, three, five years) and record it. Without it no recommendation can be grounded.
2. **Offer research.** Ask whether to research comparable products (web, links the user gives, or skip). If yes, write the research note (`research-note.md`) and base questions on it.
3. **Filter every question** (`rules/09-working-with-user.md` 9.7): ask only real choices that matter to the goal and are not answered by research or approved documents. Standard behavior (for example one account per email address) is recorded as an assumption with a source and confirmed in one bundle, never interviewed.
4. **Recommendation always.** State it with the goal or research reason, and put it in the question text as well as the option description.

Bad: "Should one email be able to register twice?" (standard; assume no and show it in the bundle).
Good: "Should comments appear immediately or after your approval?" Recommended: after approval, because your three-year goal is a public platform and most blog platforms moderate first.
