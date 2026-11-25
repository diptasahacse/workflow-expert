---
name: interview-technique
description: Use when interviewing the user about an idea or a decision, to ask well-formed option-based questions, handle "help me decide", batch by topic and pause or resume safely.
---

# Interview technique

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

Every question has: numbered options, a recommendation with its reason, examples drawn from the user's idea and the current state, a free-text option, and "help me decide".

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

When the user picks "help me decide": teach (explain the options in plain words with one example each), narrow (ask one or two questions that remove options), recommend (state a pick and why). Park only with a named later stage and a deadline. Nothing is ever chosen for the user; the answer is theirs.

## Batching and checks

- Ask in small topic batches (a few questions on one topic), then run an understanding check: restate in your own words and ask if it is right.
- Show progress against the coverage checklist after each batch.
- Store every answer verbatim with a timestamp. Interpretation goes in a separate line, clearly marked.
- Every "not applicable" shows its reason and needs the user's confirmation.
- End with "anything to add?".

## Pause and resume

Progress is derived from the documents (interview log, checklist, open items) and from `wf status` and `wf next`, never from your memory. To resume, read those, show where things stand, and continue with the first unanswered item.

## Language

Ask in the user's preferred interaction language. Store the answers verbatim in the language the user gave them; do not translate the record. Schema fields stay in English.
