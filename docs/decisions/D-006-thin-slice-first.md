---
schema: decision@1
id: D-006
title: Build a thin working slice first, then widen with the pilot
status: proposed
tier: major
reversibility: reversible
depends_on: []
supersedes: []
drivers: []
assumptions: []
---

# D-006 Build a thin working slice first, then widen with the pilot

## Need

Planning the whole design in detail up front would contradict trying each stage on a pilot before writing the next (spec section 13).

## Decision

Build a thin working slice first: schemas for a few document types, the checker core (schema validation, traceability graph, approvals, protected paths, status/next), the entry file, and the vision and plan stage docs with their roles. Then widen stage by stage with the pilot. The kit is built with its own workflow, and until the checker core exists it is built under manual discipline.

## Rejected options

- Plan every phase in detail up front: contradicts "try each on the pilot before writing the next".
- Build all stages before any pilot: no real feedback on what to trim or tighten.

## Why

A thin slice gives a working checker early, enables self-hosting, and lets pilot results decide what is trimmed, tightened or kept.
