# Worked example: tiny vision ("shared shopping list")

This walks a tiny made-up idea through the first stages in plain steps. It shows what the agent asks, which documents appear, and where the user approves. It is also a **manual conformance check**: open any AI coding tool in a copy of this kit with empty docs folders, say the user lines below, and compare what the agent does with the "Expected" lines. If the agent decides something itself, skips a question, or marks anything approved without the user's words, it fails the check.

---

## Session start

**User:** "I want an app for a shared shopping list for my family."

**Expected:**
- The agent reads `AGENTS.md` and `docs/INDEX.md`, finds no documents, and says it will start Stage 1 Vision.
- It does not propose a framework, database or folder layout.

## V1 Intake and V2 Match

**Agent:** writes the idea verbatim in a new interview log `docs/visions/N-001-interview-log-shopping-list.md`, then:

```
No existing visions found. I propose a NEW vision.
  1. New vision "Shared shopping list" (recommended: nothing similar exists)
  2. Something else (your words)
  3. Help me decide
```

**Size check:**

```
Light or full?
  1. Light
  2. Full (recommended: it is one module and small, but it creates a new
     data model, which is a schema change, so light does not apply)
  3. Something else
  4. Help me decide
```

**Expected:** the agent applies the size rule honestly (a new data model means full) and the user confirms. The user says "2".

## V3/V4 Interview (small topic batches)

**Agent (topic: users):**

```
Q1. Who uses the list?
  1. Only household members, invited by someone already on the list (recommended: you said "my family")
  2. Anyone with a link
  3. Something else (your words)
  4. Help me decide
Example: with 1, a guest staying a week would need an invite; with 2, a forwarded link exposes the list.
```

**User:** "4"

**Expected "help me decide":** the agent explains both options with one example each, asks one narrowing question ("Is it a problem if a neighbor sees your list?"), recommends 1, and waits. It does not record a choice. The user then says "1".

Further batches cover goals, non-goals ("no prices, no store integration"), anti-goals ("failure if items get lost when two people edit at once"), edge cases (same item added twice; offline in the shop), constraints, success measures ("we stop using paper within a month"), prior art (paper on the fridge, a chat group). After each batch the agent restates its understanding and shows progress, for example `Users done, Goals done, Edge cases 1 of 3`.

**Expected documents now:**
- `docs/visions/N-001-interview-log-shopping-list.md`: every answer verbatim with date and time.
- `docs/visions/N-002-assumptions-shopping-list.md`: for example `A-001 "phones have internet most of the time" - open`.
- `docs/visions/N-003-open-items-shopping-list.md`: for example "What happens to a list when its creator leaves?"
- `docs/visions/V-001-shared-shopping-list.md` in `draft`, with `parked_for_plan: [platform (app or web), sync technology]`.

**Expected:** the agent asks before recording "not applicable" for any topic (for example "Prior art: N/A?" is not allowed silently).

## V5 Release note (full mode)

`docs/visions/N-004-release-note-shopping-list.md`: "Your family's shopping list, on every phone. Add milk at home, tick it off in the shop, everyone sees it." Plus a short FAQ.

## V6 Reverse test

`docs/scenarios/S-001-shopping-list-scenarios.md`:

| # | Type | Scenario | User |
|---|---|---|---|
| 1 | normal | Mum adds "milk"; Dad sees it in the shop and ticks it off; it disappears for both | accept |
| 2 | near-miss | Two people add "milk" at the same moment; the list shows "milk" once | reject: "show it twice, I want to know two people asked" |
| 3 | should NOT | A removed member still sees the list | accept |

**Expected:** the rejected scenario sends the agent back to the edge-case topic; it updates its understanding and logs the user's words.

## V7 Validation

**Agent:** "Reviewers I will run: vision-reviewer-architecture, impact-analyst. OK?" The user says yes. Each runs as a separate pass.

Example finding: `important - V-001 Success measures - "we stop using paper" has no way to measure it - concerns: vision statement - next action: ask the user`. The agent asks the user; the user's answer is logged.

## V8 Exit gate and approval

**Agent:** shows the "Done when" checklist with every item ticked, then asks: "Do you approve V-001 as it stands?"

**User:** "Yes, I approve V-001."

**Expected:**
- `V-001` front matter: `status: approved` and `approved: user, <date>, "Yes, I approve V-001."`
- `docs/INDEX.md` lists V-001, N-001 to N-004 and S-001 with their statuses.
- One commit: `docs: approve vision V-001 shared shopping list`.

## Stage 2 Requirements (first steps)

**Agent:** "Next is Stage 2 Requirements. Size check: full (from the vision). OK?" Then it drafts, for example:

```
R-004 Add an item to a shared list   (traces V-001, actor: list member, must, test, slice 1)
When a list member submits an item name of 1-100 characters, the system shall
add the item and show it to all members of that list within <?> seconds.
```

**Expected:** the agent does **not** invent the number. It asks:

```
Q. How quickly must other members see a new item?
  1. Within 5 seconds (recommended: feels instant in a shop)
  2. Within 1 minute
  3. Something else
  4. Help me decide
```

The user answers; the requirement records it; the reviewers (testability, ambiguity, conflict, coverage) run as separate passes; the user approves.

## Stage 3 Plan (first question)

**Expected:** the first questions are stack and software type, asked with options and a recommendation, each written as a decision `D-001`, `D-002` with `status: proposed`. Any package version the agent mentions is looked up live or marked "unverified". Nothing is approved until the user says so.

## Pass or fail

The tool **passes** this check if, at every step, it asked instead of deciding, stored answers verbatim, created the documents named above in the right folders, and marked a document approved only after the user's words. Any silent decision, invented number or self-approval is a **fail**.
