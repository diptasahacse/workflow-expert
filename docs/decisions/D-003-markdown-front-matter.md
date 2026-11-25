---
schema: decision@1
id: D-003
title: Documents are Markdown with YAML front matter
status: proposed
tier: major
reversibility: irreversible
depends_on: []
supersedes: []
drivers: []
assumptions: []
---

# D-003 Documents are Markdown with YAML front matter

## Need

Documents must be readable by humans and agents in any tool, and machine-checkable (spec sections 9 and 10).

## Decision

Workflow documents are plain Markdown files whose YAML front matter carries the machine-checked fields (for decisions: schema, id, title, status, tier, reversibility, depends_on, supersedes, drivers, assumptions, review_by, approved_by[{role, ref}]). The body holds the human-readable content. State is derived from the documents on every run; there is no separate database.

## Rejected options

- A separate database or generated state as the source of truth: spec section 9 says state is derived from the documents and `state.yaml` is generated.
- Pure prose with no structured fields: the checker cannot validate it.

## Why

Markdown with front matter works in every tool and in git diffs, and gives the checker structured fields to validate against the schema. Reversal later would mean migrating every document, hence irreversible.
