---
name: bounce-back
description: Use when you find something an upstream document does not cover, contradicts or gets wrong - stop, write an upstream issue and ask the user, instead of guessing or patching.
---

# Bounce-back (raise an upstream issue)

## When

- A spec does not say what to do in a situation you hit.
- Two approved documents contradict each other.
- An approved document is wrong given what you found (code, tests, live data).
- You need something new (file, package, field, endpoint, setting) that no decision covers.
- Your task's preflight fails (files, packages or contracts differ from the spec).

## What to do

1. **Stop** the current step. Do not guess and do not patch the upstream document.
2. **Write** `docs/changes/UP-NNN-<slug>.md` with front matter (`id`, `title`, `status: proposed`, `approved:`, `traces`) and:
   - where you were (stage, task, file);
   - what is missing or wrong, with evidence (quotes, IDs, output);
   - which upstream document and stage it belongs to;
   - options to resolve it, with a recommendation;
   - what is blocked until it is resolved.
3. **Ask the user** with options, a recommendation, a free-text option and "help me decide".
4. **Route** the answer: a new decision, a change request on the upstream document, or a new task. The upstream document's own stage handles the fix.
5. **Close** the issue: set its status to `approved` (resolved as the user decided) or `abandoned`, recording the outcome. Add it to `docs/INDEX.md`.

Work that does not depend on the issue may continue; blocked work may not.

## Worked example

```
UP-003 What happens to items when a list is deleted?
Where: Stage 9, TK-020 (delete list), src/lists/delete_list.ext
Found: R-012 says "a list owner can delete a list" but no requirement says what
       happens to its items or to members who have it open. C-003 has no
       response for "list deleted while open".
Belongs to: Stage 2 Requirements (R-012), then Stage 4 Contracts (C-003).
Options:
  1. Items are deleted with the list; open clients get "list no longer exists" (recommended:
     simplest, matches V-001 "no history needed")
  2. List is archived for 30 days, then deleted
  3. Something else
  4. Help me decide
Blocked: TK-020, TK-021. Not blocked: TK-018, TK-019.
```
