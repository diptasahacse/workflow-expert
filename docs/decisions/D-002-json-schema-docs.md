---
schema: decision@1
id: D-002
title: JSON Schema per document type
status: proposed
tier: major
reversibility: reversible
depends_on: []
supersedes: []
drivers: []
assumptions: []
---

# D-002 JSON Schema per document type

## Need

Each document type needs mechanical validation that is versioned with the kit and migratable on upgrade (spec section 9, Schema).

## Decision

Each document type has a JSON Schema versioned with the kit. Each document records its schema version (e.g. `schema: decision@1`), and the kit's upgrade step migrates old documents.

## Rejected options

- Ad-hoc validation code per type: not declarative, harder to version and migrate.
- No schema, instructions only (approach A, docs only): zero enforcement (spec section 4).

## Why

JSON Schema is a standard, tool-independent, declarative format. Recording the schema version in each document makes upgrades and migrations explicit.
