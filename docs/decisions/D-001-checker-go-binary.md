---
schema: decision@1
id: D-001
title: Checker is a self-contained Go binary
status: proposed
tier: major
reversibility: reversible
depends_on: []
supersedes: []
drivers: []
assumptions: []
---

# D-001 Checker is a self-contained Go binary

## Need

Enforcement must not depend on any AI tool, must run on Windows, macOS and Linux, work offline and send no data anywhere (spec section 9).

## Decision

The checker (`wf`) is one self-contained binary built from one source for Windows/macOS/Linux, written in Go. The spec leaves the language to the builder (section 14); the builder may revisit this choice but must record the change as a new decision.

## Rejected options

- Rust: also produces a self-contained binary, but not chosen here.
- Scripts needing an interpreter or a Unix shell: break Windows first-class support and self-containment.

## Why

Go gives simple cross-compilation to a single static binary, a good standard library for text and JSON, and keeps the checker a small project. Section 9 requires one self-contained binary built from one source.
