---
name: requirement-writing
description: Use when drafting or reviewing requirements - EARS statements, one behavior each, Given/When/Then acceptance criteria, verification methods and the smell check.
---

# Requirement writing

## When
Use it when drafting or reviewing requirements - EARS statements, one behavior each, Given/When/Then acceptance criteria, verification methods and the smell check.

## One behavior per requirement

A requirement states one observable behavior of the system, for one actor, in one situation. If you need "and" to join two behaviors, write two requirements.

## EARS patterns

| Pattern | Shape |
|---|---|
| Ubiquitous | The `<system>` shall `<response>`. |
| Event-driven | When `<trigger>`, the `<system>` shall `<response>`. |
| State-driven | While `<state>`, the `<system>` shall `<response>`. |
| Unwanted behavior | If `<unwanted condition>`, then the `<system>` shall `<response>`. |
| Optional feature | Where `<feature is included>`, the `<system>` shall `<response>`. |
| Complex | Combinations, e.g. While `<state>`, when `<trigger>`, the `<system>` shall `<response>`. |

## Required parts

- ID and title; `traces` to the vision statement.
- Actor (who triggers or benefits).
- Priority: must, should or could. Every "must" says why it cannot wait.
- Verification method: test, inspection, demonstration, analysis or external audit.
- Acceptance criteria in Given/When/Then, with concrete values and at least one failure or edge case.
- Release slice.

## Smell check

Rewrite any requirement that has:

- **Vague words:** fast, quick, easy, simple, user-friendly, intuitive, flexible, robust, secure, efficient, appropriate, adequate, as needed, etc., some, many, often, normally, support, handle, best, state of the art. Replace with a number or a rule; if the number is unknown, ask the user. Never invent it.
- **"and/or"**, or two verbs joined by "and".
- **Passive voice without an actor** ("data is deleted": by whom, when?).
- **Missing actor or trigger.**
- **Undefined terms**: add them to the glossary.
- **Design in disguise**: a technology choice inside a requirement belongs in the plan.

## Quality targets

Each target has: measure, target value, conditions (referencing the load profile), and method. For service levels add the window, the error budget and what happens under overload.

## Worked example

Vision statement (V-001): "Family members can add things to a shared list from their phones."

Bad: "Users should be able to quickly add items and see them."

Good:

```
R-004 Add an item to a shared list
traces: [V-001]   actor: list member   priority: must (core of the vision)
verification: test   slice: 1
Statement (event-driven): When a list member submits an item name of 1-100
characters, the system shall add the item to the list and show it to all
members of that list within 5 seconds.
Acceptance criteria:
  Given a list with members A and B
  When A adds "milk"
  Then "milk" appears on A's list at once and on B's list within 5 seconds
  Given a list member
  When they submit an empty name or one over 100 characters
  Then nothing is added and the error "Item name must be 1-100 characters" is shown
```

The "5 seconds" came from the user's answer, logged in the interview log; the drafter did not invent it.
